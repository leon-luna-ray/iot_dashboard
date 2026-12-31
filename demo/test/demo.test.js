import assert from 'node:assert/strict';
import { test } from 'node:test';

import { RANGES, dayParts, exportCsv, figures, history, listDevices, spikes, zoneOffset } from '../src/api.js';
import worker from '../src/index.js';
import { devices, findDevice, sample } from '../src/readings.js';

const DAY = 86400;
const NOW = Date.UTC(2026, 11, 30, 20, 7, 31) / 1000;
const OFFSET = zoneOffset('America/New_York', NOW);
const living = findDevice('air-1');
const thermostat = findDevice('thermostat');
const get = (path, init) => worker.fetch(new Request(`https://demo.test/api/v1/${path}`, init));

test('the same moment always gives the same reading', () => {
    for (const device of devices) assert.deepEqual(sample(device, NOW, OFFSET), sample(device, NOW, OFFSET));
});

test('readings stay believable for a whole year', () => {
    const limits = {
        temperature: [16, 28], humidity: [20, 70], co2: [400, 1500], pm25: [1, 150], pm10: [1, 180], battery: [25, 100],
        heat_to: [18, 22], cool_to: [22, 26], heating: [0, 1], cooling: [0, 1],
    };
    for (const device of devices) {
        for (let time = NOW; time < NOW + 365 * DAY; time += 1500) {
            for (const [key, value] of Object.entries(sample(device, time, OFFSET).values)) {
                const [low, high] = limits[key];
                assert.ok(value >= low && value <= high, `${device.id} ${key} is ${value} at ${time}`);
            }
        }
    }
});

test('devices have the fields of the Go server', () => {
    const list = listDevices(NOW, OFFSET);
    assert.deepEqual(list.map(({ id }) => id), ['air-1', 'air-2', 'thermostat']);
    for (const device of list) {
        assert.deepEqual(Object.keys(device), ['id', 'name', 'metrics', 'expireAfter', 'online', 'time', 'values', 'text']);
        assert.ok(device.online && NOW - device.time < 60);
        for (const metric of device.metrics) assert.deepEqual(Object.keys(metric), ['key', 'label', 'unit']);
    }
    assert.deepEqual(list[2].text, { mode: 'heat' });
});

test('every range is full', () => {
    for (const device of devices) {
        for (const [range, { length, step }] of Object.entries(RANGES)) {
            const result = history(device, range, NOW, OFFSET);
            assert.deepEqual(Object.keys(result), ['start', 'end', 'step', 'points', 'stats', 'runTime']);
            assert.ok(result.points.length >= length / step);
            result.points.forEach((point, i) => {
                if (i) assert.equal(point.time - result.points[i - 1].time, step);
            });
        }
    }
});

test('figures compare with the last day', () => {
    const { stats, yesterday } = figures(living, NOW, OFFSET);
    assert.deepEqual(Object.keys(stats.co2), ['min', 'max', 'avg', 'minAt', 'maxAt']);
    assert.ok(stats.co2.min < stats.co2.avg && stats.co2.avg < stats.co2.max);
    assert.equal(sample(living, stats.co2.maxAt, OFFSET).values.co2, stats.co2.max);
    assert.ok(yesterday.temperature);
});

test('every week of the year has spikes', () => {
    for (let now = NOW; now < NOW + 365 * DAY; now += 7 * DAY) {
        const list = spikes(living, '7d', now, OFFSET);
        assert.ok(list.length >= 3, `${list.length} spikes in the week before ${now}`);
        assert.deepEqual(Object.keys(list[0]), ['metric', 'start', 'end', 'peak', 'peakAt']);
        list.forEach((spike, i) => {
            assert.ok(spike.start <= spike.peakAt && spike.peakAt <= spike.end);
            if (i) assert.ok(spike.start <= list[i - 1].start);
        });
    }
});

test('the month chart shows the same peaks as the spike log', () => {
    const peak = Math.max(...spikes(living, '30d', NOW, OFFSET).filter(({ metric }) => metric === 'pm25').map((spike) => spike.peak));
    assert.ok(Math.abs(history(living, '30d', NOW, OFFSET).stats.pm25.max - peak) <= 1);
});

test('the thermostat heats in winter and cools in summer', () => {
    const january = history(thermostat, '24h', Date.UTC(2027, 0, 20, 12) / 1000, OFFSET).runTime;
    const july = history(thermostat, '24h', Date.UTC(2027, 6, 20, 12) / 1000, OFFSET).runTime;
    assert.ok(january.heating > 3 * 3600 && january.heating < 14 * 3600 && january.cooling === 0);
    assert.ok(july.cooling > 3 * 3600 && july.cooling < 14 * 3600 && july.heating === 0);
});

test('the month view has every part of 30 days', () => {
    const parts = dayParts(living, NOW, OFFSET, OFFSET);
    // 3 PM in New York, so the last evening is still to come
    assert.equal(parts.length, 30 * 4 - 1);
    assert.deepEqual([parts[0].day, parts[0].part], ['2026-12-01', 0]);
    assert.deepEqual([parts.at(-1).day, parts.at(-1).part], ['2026-12-30', 2]);
});

test('the export has 30 days', () => {
    const rows = exportCsv(living, NOW, OFFSET).trimEnd().split('\n');
    assert.equal(rows[0], 'time_utc,temperature,humidity,co2,pm25,pm10,battery');
    assert.equal(rows.length, 1 + 30 * 96 + 1);
    assert.match(rows[1], /^2026-11-30T20:15:00Z,/);
});

test('requests are answered like the Go server does', async () => {
    assert.equal((await get('devices')).status, 200);
    assert.equal((await get('now?device=air-1')).status, 200);
    assert.equal((await get('dayparts?device=air-1&tz=Asia/Kolkata')).status, 200);
    assert.equal((await get('now')).status, 404);
    assert.equal((await get('history?device=nope&range=24h')).status, 404);
    assert.equal((await get('history?device=air-1&range=1y')).status, 400);
    assert.equal((await get('spikes?device=air-1&range=toString')).status, 400);
    assert.equal((await get('dayparts?device=air-1&tz=Nowhere')).status, 400);
    assert.equal((await get('nothing')).status, 404);
    assert.equal((await get('devices', { method: 'POST' })).status, 405);
});
