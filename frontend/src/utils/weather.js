import { language } from '@/utils/language.js';

// Outside weather from Open-Meteo, which needs no key. The browser asks it
// directly, so the location never reaches the server.
const get = async (url, params) => {
    const response = await fetch(`${url}?${new URLSearchParams(params)}`, { signal: AbortSignal.timeout(15000) });
    if (!response.ok) throw new Error(`${new URL(url).host} answered ${response.status}`);
    return response.json();
};

export const searchPlaces = async (name) => {
    const { results = [] } = await get('https://geocoding-api.open-meteo.com/v1/search', { name, count: 6, language: language.value });
    return results.map((r) => ({
        id: r.id,
        name: r.name,
        detail: [r.admin1, r.country].filter((part) => part && part !== r.name).join(', '),
        // About a kilometer, close enough for weather
        latitude: r.latitude.toFixed(2),
        longitude: r.longitude.toFixed(2),
    }));
};

export const getWeather = async ({ latitude, longitude }) => {
    const at = { latitude, longitude, timezone: 'auto' };
    const [forecast, air] = await Promise.all([
        get('https://api.open-meteo.com/v1/forecast', {
            ...at, current: 'temperature_2m,weather_code,is_day', daily: 'temperature_2m_max,temperature_2m_min', forecast_days: 1,
        }),
        // Weather is still useful without the air quality
        get('https://air-quality-api.open-meteo.com/v1/air-quality', { ...at, current: 'us_aqi,pm2_5' }).catch(() => null),
    ]);
    return {
        temperature: forecast.current.temperature_2m,
        code: forecast.current.weather_code,
        isDay: forecast.current.is_day === 1,
        high: forecast.daily.temperature_2m_max[0],
        low: forecast.daily.temperature_2m_min[0],
        aqi: air?.current.us_aqi ?? null,
        pm25: air?.current.pm2_5 ?? null,
        fetched: Date.now(),
    };
};
