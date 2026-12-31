// Made-up readings, calculated from the time. The same moment always gives the
// same values, so nothing is stored and the demo never runs out of data.
// Times are Unix seconds and temperatures are Celsius, as in the real app.

const HOUR = 3600;
const DAY = 24 * HOUR;

const AIR = [
    { key: 'temperature', label: 'Temperature', unit: '°C' },
    { key: 'humidity', label: 'Humidity', unit: '%' },
    { key: 'co2', label: 'CO₂', unit: 'ppm' },
    { key: 'pm25', label: 'PM2.5', unit: 'µg/m³' },
    { key: 'pm10', label: 'PM10', unit: 'µg/m³' },
    { key: 'battery', label: 'Battery', unit: '%' },
];
const CLIMATE = [
    { key: 'temperature', label: 'Temperature', unit: '°C' },
    { key: 'humidity', label: 'Humidity', unit: '%' },
    { key: 'heat_to', label: 'Heat to', unit: '°C' },
    { key: 'cool_to', label: 'Cool to', unit: '°C' },
    { key: 'heating', label: 'Heating', unit: '' },
    { key: 'cooling', label: 'Cooling', unit: '' },
];

// A repeatable random number from 0 to 1
const random = (seed, n) => {
    let x = Math.imul(seed ^ 0x9e3779b9, 0x85ebca6b) ^ Math.imul(n, 0xc2b2ae35);
    x = Math.imul(x ^ (x >>> 15), 0x2c1b3c6d);
    x = Math.imul(x ^ (x >>> 12), 0x297a2d39);
    return ((x ^ (x >>> 15)) >>> 0) / 2 ** 32;
};

// Random values from -1 to 1 that change smoothly over the period
const drift = (seed, time, period) => {
    const n = Math.floor(time / period);
    const x = time / period - n;
    const from = random(seed, n);
    return (from + (random(seed, n + 1) - from) * x * x * (3 - 2 * x)) * 2 - 1;
};

// 1 in the middle of January, -1 in the middle of July
const winter = (local) => Math.cos(((local / DAY - 15) / 365.25) * 2 * Math.PI);

// Rises while people are in the room and falls after they leave, from 0 to 1.
// Hours are local, and the end may be on the next day.
const presence = (local, from, to) => {
    const since = (((local / HOUR - from) % 24) + 24) % 24;
    const length = (to - from + 24) % 24;
    const level = 1 - Math.exp(-Math.min(since, length) / 2);
    return since < length ? level : level * Math.exp(-(since - length) / 0.8);
};

// Smoke rises for 15 minutes and clears in about an hour. It starts on a quarter
// hour, so the highest value is in the 15 minute samples too.
const smoke = (hour, start) => {
    const since = hour - Math.round(start * 4) / 4;
    if (since < 0 || since > 6) return 0;
    return since < 0.25 ? since / 0.25 : Math.exp(-(since - 0.25) / 0.45);
};

// Every evening has either a smoky dinner or guests, so the spike log has something to show
const smokyDinner = (day) => random(11, day) < 0.6;

const cooking = (local) => {
    const today = Math.floor(local / DAY);
    let total = 0;
    // Dinner can still be in the air after midnight
    for (const day of [today - 1, today]) {
        const hour = (local - day * DAY) / HOUR;
        const dinner = smokyDinner(day) ? 48 + 50 * random(12, day) : 8 + 14 * random(12, day);
        total += dinner * smoke(hour, 18 + 1.2 * random(13, day));
        if (random(14, day) < 0.45) total += (12 + 30 * random(15, day)) * smoke(hour, 7.2 + random(16, day));
    }
    return total;
};

const air = ({ seed, warmth, cookingShare, co2 }) => (local) => {
    const summer = (1 - winter(local)) / 2;
    const fumes = cooking(local) * cookingShare;
    const afternoon = Math.cos(((local / HOUR - 16) / 24) * 2 * Math.PI);
    const pm25 = 4 + 2.5 * drift(seed + 1, local, 7 * HOUR) + 0.8 * drift(seed + 2, local, 600) + fumes;
    return {
        temperature: warmth + 2.5 * summer + 0.9 * afternoon + 0.5 * drift(seed + 3, local, 9 * HOUR) + 0.1 * drift(seed + 4, local, 900) + fumes * 0.006,
        humidity: 39 + 12 * summer - 2 * afternoon + 5 * drift(seed + 5, local, 20 * HOUR) + 0.4 * drift(seed + 6, local, 900) + fumes * 0.05,
        co2: 455 + co2(local) + 25 * drift(seed + 7, local, 3 * HOUR) + 8 * drift(seed + 8, local, 600),
        pm25: Math.max(1, pm25),
        pm10: Math.max(1, pm25 * 1.15 + 1.5 + drift(seed + 9, local, 1200)),
        battery: 100 - (Math.floor(local / DAY + seed) % 280) * 0.25,
    };
};

const livingRoomCo2 = (local) => {
    const evening = Math.floor((local - 17 * HOUR) / DAY);
    const people = smokyDinner(evening) ? 260 + 120 * random(21, evening) : 700 + 250 * random(21, evening);
    return people * presence(local, 17, 22.5) + 110 * presence(local, 7, 9);
};

const bedroomCo2 = (local) => {
    const night = Math.floor((local - 22.5 * HOUR) / DAY);
    // The door is closed on some nights
    const sleeping = random(22, night) < 0.4 ? 600 + 200 * random(23, night) : 280 + 150 * random(23, night);
    return sleeping * presence(local, 22.5, 7);
};

const CYCLE = 50 * 60;

const thermostat = (local) => {
    // The mode changes at midnight, in spring and autumn
    const cold = winter(Math.floor(local / DAY) * DAY);
    const hour = (local % DAY) / HOUR;
    const step = (local % CYCLE) / CYCLE;
    const humidity = 45 - 6 * cold + 4 * drift(31, local, 20 * HOUR);
    const swing = (share) => (step < share ? step / share : (1 - step) / (1 - share)) - 0.5;

    if (cold < 0) {
        const share = 0.25 + 0.3 * -cold * (hour > 11 && hour < 20 ? 1 : 0.4);
        return { temperature: 24 - 0.7 * swing(share), humidity, cool_to: 24, heating: 0, cooling: step < share ? 1 : 0 };
    }
    // Cooler at night: the house cools down slowly and warms up before breakfast
    const share = 0.2 + 0.3 * cold;
    const values = (temperature, target, on) => ({ temperature, humidity, heat_to: target, heating: on ? 1 : 0, cooling: 0 });
    const evening = (hour - 22.5 + 24) % 24;
    if (evening < 5) return values(21 - 0.5 * evening, 18.5, false);
    if (hour < 6.5) return values(18.5 + 0.7 * swing(share), 18.5, step < share);
    if (hour < 7.5) return values(18.5 + 2.5 * (hour - 6.5), 21, true);
    return values(21 + 0.7 * swing(share), 21, step < share);
};

const DEVICES = [
    { id: 'air-1', name: 'Living room', metrics: AIR, read: air({ seed: 100, warmth: 20.8, cookingShare: 1, co2: livingRoomCo2 }) },
    { id: 'air-2', name: 'Bedroom', metrics: AIR, read: air({ seed: 200, warmth: 19.2, cookingShare: 0.3, co2: bedroomCo2 }) },
    { id: 'thermostat', name: 'Thermostat', metrics: CLIMATE, read: thermostat },
];

export const devices = DEVICES;
export const findDevice = (id) => DEVICES.find((device) => device.id === id);

const DECIMALS = { co2: 1, pm25: 1, pm10: 1, battery: 1 };

// What a device measured at a time. The offset is the time zone's, in seconds,
// so that dinner is in the visitor's evening.
export const sample = (device, time, offset) => {
    const values = device.read(time + offset);
    for (const key in values) {
        const scale = DECIMALS[key] ?? 10;
        values[key] = Math.round(values[key] * scale) / scale;
    }
    return { time, values };
};
