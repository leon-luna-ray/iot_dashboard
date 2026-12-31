import { locale, t } from '@/utils/language.js';

// The names are in texts.js
export const METRICS = {
    temperature: {},
    humidity: { unit: '%' },
    co2: { unit: 'ppm', limit: 1000, cuts: [800, 1000, 1400] },
    pm25: { unit: 'µg/m³', limit: 35, cuts: [9, 35, 55] },
    pm10: { unit: 'µg/m³', cuts: [15, 54, 154] },
};

export const AIR = Object.keys(METRICS);
export const CLIMATE = ['heat_to', 'cool_to', 'heating', 'cooling'];

export const RANGES = ['24h', '7d', '30d'];

export const toFahrenheit = (celsius) => celsius * 9 / 5 + 32;

export const describe = (metric, value) => {
    if (value == null) return '';
    const { ratings } = t.value;
    switch (metric) {
        case 'humidity': return value < 30 ? ratings.dry : value <= 60 ? ratings.comfortable : ratings.humid;
        case 'co2': return value < 800 ? ratings.fresh : value < 1000 ? ratings.ok : value < 1400 ? ratings.stuffy : ratings.veryStuffy;
        case 'pm25': return value <= 9 ? ratings.good : value <= 35 ? ratings.moderate : value <= 55 ? ratings.high : ratings.veryHigh;
        case 'pm10': return value <= 54 ? ratings.good : value <= 154 ? ratings.moderate : ratings.high;
        default: return '';
    }
};

export const dewPoint = (celsius, humidity) => {
    if (celsius == null || !humidity) return null;
    const g = Math.log(humidity / 100) + (17.62 * celsius) / (243.12 + celsius);
    return (243.12 * g) / (17.62 - g);
};

const WEATHER = [
    [[0], 'clear', 'sun'],
    [[1], 'mostlyClear', 'sun'],
    [[2], 'partlyCloudy', 'cloud'],
    [[3], 'cloudy', 'cloud'],
    [[45, 48], 'fog', 'fog'],
    [[51, 53, 55], 'drizzle', 'rain'],
    [[56, 57, 66, 67], 'freezingRain', 'rain'],
    [[61, 80], 'lightRain', 'rain'],
    [[63, 81], 'rain', 'rain'],
    [[65, 82], 'heavyRain', 'rain'],
    [[71, 73, 75, 77, 85, 86], 'snow', 'snow'],
    [[95, 96, 99], 'storm', 'storm'],
];

export const describeWeather = (code, isDay) => {
    const [, sky, icon] = WEATHER.find(([codes]) => codes.includes(code)) ?? [[], 'unknown', 'cloud'];
    return { label: t.value.weather.sky[sky], icon: icon === 'sun' && !isDay ? 'moon' : icon };
};

export const formatTime = (seconds) =>
    new Date(seconds * 1000).toLocaleTimeString(locale.value, { hour: 'numeric', minute: '2-digit' });

const formatDay = (seconds, now = new Date()) => {
    const date = new Date(seconds * 1000);
    const yesterday = new Date(now);
    yesterday.setDate(now.getDate() - 1);
    if (date.toDateString() === now.toDateString()) return t.value.today;
    if (date.toDateString() === yesterday.toDateString()) return t.value.yesterday;
    return date.toLocaleDateString(locale.value, { month: 'short', day: 'numeric' });
};

// "8:44 PM today"
export const formatMoment = (seconds, now) => t.value.moment(formatTime(seconds), formatDay(seconds, now));

export const formatDuration = (seconds) => {
    const minutes = Math.max(1, Math.round(seconds / 60));
    if (minutes < 60) return `${minutes} min`;
    const rest = minutes % 60;
    return `${Math.floor(minutes / 60)} h${rest ? ` ${rest} min` : ''}`;
};
