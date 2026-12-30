export const METRICS = {
    temperature: { label: 'Temperature' },
    humidity: { label: 'Humidity', unit: '%' },
    co2: { label: 'CO₂', unit: 'ppm', limit: 1000, cuts: [800, 1000, 1400] },
    pm25: { label: 'PM2.5', unit: 'µg/m³', limit: 35, cuts: [9, 35, 55] },
    pm10: { label: 'PM10', unit: 'µg/m³', cuts: [15, 54, 154] },
};

export const AIR = Object.keys(METRICS);
export const CLIMATE = ['heat_to', 'cool_to', 'heating', 'cooling'];

export const RANGES = [
    { key: '24h', label: '24 hours' },
    { key: '7d', label: '7 days' },
    { key: '30d', label: '30 days' },
];

export const toFahrenheit = (celsius) => celsius * 9 / 5 + 32;

export const describe = (metric, value) => {
    if (value == null) return '';
    switch (metric) {
        case 'humidity': return value < 30 ? 'Dry' : value <= 60 ? 'Comfortable' : 'Humid';
        case 'co2': return value < 800 ? 'Fresh' : value < 1000 ? 'OK' : value < 1400 ? 'Stuffy' : 'Very stuffy';
        case 'pm25': return value <= 9 ? 'Good' : value <= 35 ? 'Moderate' : value <= 55 ? 'High' : 'Very high';
        case 'pm10': return value <= 54 ? 'Good' : value <= 154 ? 'Moderate' : 'High';
        default: return '';
    }
};

export const dewPoint = (celsius, humidity) => {
    if (celsius == null || !humidity) return null;
    const g = Math.log(humidity / 100) + (17.62 * celsius) / (243.12 + celsius);
    return (243.12 * g) / (17.62 - g);
};

const WEATHER = [
    [[0], 'Clear', 'sun'],
    [[1], 'Mostly clear', 'sun'],
    [[2], 'Partly cloudy', 'cloud'],
    [[3], 'Cloudy', 'cloud'],
    [[45, 48], 'Fog', 'fog'],
    [[51, 53, 55], 'Drizzle', 'rain'],
    [[56, 57, 66, 67], 'Freezing rain', 'rain'],
    [[61, 80], 'Light rain', 'rain'],
    [[63, 81], 'Rain', 'rain'],
    [[65, 82], 'Heavy rain', 'rain'],
    [[71, 73, 75, 77, 85, 86], 'Snow', 'snow'],
    [[95, 96, 99], 'Thunderstorm', 'storm'],
];

export const describeWeather = (code, isDay) => {
    const [, label, icon] = WEATHER.find(([codes]) => codes.includes(code)) ?? [[], 'Unknown', 'cloud'];
    return { label, icon: icon === 'sun' && !isDay ? 'moon' : icon };
};

export const formatTime = (seconds) =>
    new Date(seconds * 1000).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' });

export const formatDay = (seconds, now = new Date()) => {
    const date = new Date(seconds * 1000);
    const yesterday = new Date(now);
    yesterday.setDate(now.getDate() - 1);
    if (date.toDateString() === now.toDateString()) return 'today';
    if (date.toDateString() === yesterday.toDateString()) return 'yesterday';
    return date.toLocaleDateString([], { month: 'short', day: 'numeric' });
};

export const formatDuration = (seconds) => {
    const minutes = Math.max(1, Math.round(seconds / 60));
    if (minutes < 60) return `${minutes} min`;
    const rest = minutes % 60;
    return `${Math.floor(minutes / 60)} h${rest ? ` ${rest} min` : ''}`;
};
