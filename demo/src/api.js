// The answers of the Go server, worked out from made-up readings. Keep the
// fields the same as in backend/internal/api and backend/internal/store.
import { devices, sample } from './readings.js';

const MINUTE = 60;
const DAY = 24 * 60 * MINUTE;

// The real sensors report every minute. This is enough for the charts, and
// keeps a request within the 10 ms that the free Workers plan allows.
const EVERY = 5 * MINUTE;
const EVERY_IN_MONTH = 15 * MINUTE;

export const RANGES = {
    '24h': { length: DAY, step: 5 * MINUTE, every: EVERY },
    '7d': { length: 7 * DAY, step: 30 * MINUTE, every: EVERY },
    '30d': { length: 30 * DAY, step: 2 * 60 * MINUTE, every: EVERY_IN_MONTH },
};

const latestTime = (now) => now - (now % MINUTE);

const samplesSince = (device, start, now, offset, every = EVERY) => {
    const list = [];
    for (let time = Math.ceil(start / every) * every; time <= now; time += every) list.push(sample(device, time, offset));
    const latest = latestTime(now);
    if (latest % every) list.push(sample(device, latest, offset));
    return list;
};

export const listDevices = (now, offset) => devices.map((device) => {
    const { time, values } = sample(device, latestTime(now), offset);
    const text = 'heat_to' in values ? { mode: 'heat' } : 'cool_to' in values ? { mode: 'cool' } : null;
    return { id: device.id, name: device.name, metrics: device.metrics, expireAfter: 300, online: true, time, values, text };
});

const statsOf = (samples) => {
    const stats = {};
    const counts = {};
    for (const { time, values } of samples) {
        for (const key in values) {
            const value = values[key];
            const stat = (stats[key] ??= { min: value, max: value, avg: 0, minAt: time, maxAt: time });
            // The newest of equal values counts
            if (value <= stat.min) { stat.min = value; stat.minAt = time; }
            if (value >= stat.max) { stat.max = value; stat.maxAt = time; }
            stat.avg += value;
            counts[key] = (counts[key] ?? 0) + 1;
        }
    }
    for (const key in stats) stats[key].avg /= counts[key];
    return stats;
};

// Averages each metric of a group of samples
const averages = () => {
    const sums = {};
    const counts = {};
    return {
        add: (values) => {
            for (const key in values) {
                sums[key] = (sums[key] ?? 0) + values[key];
                counts[key] = (counts[key] ?? 0) + 1;
            }
        },
        result: () => Object.fromEntries(Object.keys(sums).map((key) => [key, sums[key] / counts[key]])),
    };
};

// Particles use the highest value so short spikes stay visible; everything else uses the average
const PEAKS = ['pm25', 'pm10'];

const pointsOf = (samples, step) => {
    const points = [];
    let group;
    const close = () => {
        if (group) points.push({ time: group.time, ...group.average.result(), ...group.peaks });
    };
    for (const { time, values } of samples) {
        const start = time - (time % step);
        if (group?.time !== start) {
            close();
            group = { time: start, average: averages(), peaks: {} };
        }
        group.average.add(values);
        for (const key of PEAKS) {
            if (key in values) group.peaks[key] = Math.max(group.peaks[key] ?? 0, values[key]);
        }
    }
    close();
    return points;
};

const runTimeOf = (samples) => {
    const runTime = {};
    samples.forEach(({ time, values }, i) => {
        const next = samples[i + 1]?.time ?? time + MINUTE;
        for (const key of ['heating', 'cooling']) {
            if (key in values) runTime[key] = (runTime[key] ?? 0) + (values[key] === 1 ? next - time : 0);
        }
    });
    return runTime;
};

export const figures = (device, now, offset) => {
    const since = now - DAY;
    return {
        stats: statsOf(samplesSince(device, since, now, offset)),
        yesterday: sample(device, latestTime(since), offset).values,
    };
};

export const history = (device, range, now, offset) => {
    const { length, step, every } = RANGES[range];
    const start = now - length;
    const samples = samplesSince(device, start, now, offset, every);
    return { start, end: now, step, points: pointsOf(samples, step), stats: statsOf(samples), runTime: runTimeOf(samples) };
};

const LIMITS = { pm25: 35, co2: 1000 };
// Joins spikes that dip below the limit only briefly
const SPIKE_GAP = 15 * MINUTE;

export const spikes = (device, range, now, offset) => {
    const found = [];
    const last = {};
    for (const { time, values } of samplesSince(device, now - RANGES[range].length, now, offset)) {
        for (const metric in LIMITS) {
            const value = values[metric];
            if (!(value > LIMITS[metric])) continue;
            const spike = last[metric];
            if (!spike || time - spike.end > SPIKE_GAP) {
                last[metric] = { metric, start: time, end: time, peak: value, peakAt: time };
                found.push(last[metric]);
                continue;
            }
            spike.end = time;
            if (value > spike.peak) {
                spike.peak = value;
                spike.peakAt = time;
            }
        }
    }
    return found.sort((a, b) => b.start - a.start);
};

// Averages the last 30 days in four parts each. The page asks for days in its
// own time zone, which can differ from the one the readings follow.
export const dayParts = (device, now, offset, pageOffset) => {
    const today = Math.floor((now + pageOffset) / DAY);
    const parts = [];
    let group;
    const close = () => {
        if (group) parts.push({ day: group.day, part: group.part, values: group.average.result() });
    };
    for (const { time, values } of samplesSince(device, (today - 29) * DAY - pageOffset, now, offset, EVERY_IN_MONTH)) {
        const local = time + pageOffset;
        const number = Math.floor(local / (DAY / 4));
        if (group?.number !== number) {
            close();
            group = { number, day: new Date(local * 1000).toISOString().slice(0, 10), part: number % 4, average: averages() };
        }
        group.average.add(values);
    }
    close();
    return parts;
};

export const exportCsv = (device, now, offset) => {
    const samples = samplesSince(device, now - RANGES['30d'].length, now, offset, EVERY_IN_MONTH);
    const keys = device.metrics.map(({ key }) => key).filter((key) => samples.some(({ values }) => key in values));
    const rows = samples.map(({ time, values }) =>
        [new Date(time * 1000).toISOString().replace('.000', ''), ...keys.map((key) => values[key] ?? '')].join(','));
    return `${['time_utc', ...keys].join(',')}\n${rows.join('\n')}\n`;
};

// Seconds between UTC and a time zone at a time. The demo uses today's offset
// for the whole month, so days before a clock change are an hour off.
export const zoneOffset = (timeZone, now) => {
    const parts = new Intl.DateTimeFormat('en-US', {
        timeZone, hourCycle: 'h23', year: 'numeric', month: 'numeric', day: 'numeric', hour: 'numeric', minute: 'numeric', second: 'numeric',
    }).formatToParts(now * 1000);
    const { year, month, day, hour, minute, second } = Object.fromEntries(parts.map(({ type, value }) => [type, Number(value)]));
    return Date.UTC(year, month - 1, day, hour, minute, second) / 1000 - now;
};
