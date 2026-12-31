import axios from 'axios';
import { ref, computed, watch, onMounted, onUnmounted } from 'vue';
import { defineStore } from 'pinia';
import { readLocalStorage, setLocalStorage } from '@/utils/localStorage.js';
import { getWeather } from '@/utils/weather.js';
import { AIR, CLIMATE, METRICS, toFahrenheit } from '@/utils/readings.js';

// Older weather than this is hidden instead of shown as current
const WEATHER_MAX_AGE = 2 * 60 * 60 * 1000;

// The public demo starts with a location, so the weather isn't empty
const DEMO_PLACE = { name: 'New York', latitude: '40.71', longitude: '-74.01' };

export const useSensorStore = defineStore('sensors', () => {
    // State
    const devices = ref([]);
    const chosen = ref(null);
    const stats = ref({});
    const yesterday = ref({});
    const histories = ref({});
    const place = ref(null);
    const lastWeather = ref(null);
    const weatherFailed = ref(false);
    const spikes = ref([]);
    const dayParts = ref([]);
    const loaded = ref(false);
    const failed = ref(false);
    const units = ref('imperial');
    const wantedMetric = ref('pm25');
    const range = ref('24h');
    const clock = ref(new Date());

    // The time covers a page that lost the server
    const isLive = (device) => device.online && clock.value.getTime() / 1000 - device.time < device.expireAfter;
    const keysOf = (device, wanted) => wanted.filter((key) => device.metrics.some((metric) => metric.key === key));

    // The air tiles show one device: the chosen one, or the one that measures the most
    const airDevices = computed(() => devices.value.filter((device) => keysOf(device, AIR).length));
    const main = computed(() => airDevices.value.find(({ id }) => id === chosen.value)
        ?? [...airDevices.value].sort((a, b) => keysOf(b, AIR).length - keysOf(a, AIR).length)[0] ?? null);
    const mainId = computed(() => main.value?.id);
    const metrics = computed(() => main.value ? keysOf(main.value, AIR) : []);
    const metric = computed({
        get: () => metrics.value.includes(wantedMetric.value) ? wantedMetric.value : metrics.value[0],
        set: (key) => { wantedMetric.value = key; },
    });
    const climateDevices = computed(() => devices.value.filter((device) => keysOf(device, CLIMATE).length));
    // Metrics that no other block shows
    const extras = computed(() => devices.value.flatMap((device) =>
        device.metrics.filter(({ key }) => !METRICS[key] && !CLIMATE.includes(key) && key !== 'battery').map((info) => ({ device, info }))));

    const reading = computed(() => main.value?.time ? { time: main.value.time, ...main.value.values } : null);
    const isOnline = computed(() => main.value !== null && isLive(main.value));
    const history = computed(() => histories.value[mainId.value] ?? null);

    const weather = computed(() =>
        lastWeather.value && clock.value.getTime() - lastWeather.value.fetched < WEATHER_MAX_AGE ? lastWeather.value : null);

    // Methods
    const isImperial = computed(() => units.value === 'imperial');
    const unitFor = (key) => key === 'temperature' ? (isImperial.value ? '°F' : '°C') : METRICS[key].unit;
    const convert = (key, value) =>
        value != null && key === 'temperature' && isImperial.value ? toFahrenheit(value) : value;
    const show = (key, value) => value == null ? '–' : Math.round(convert(key, value));

    const setUnits = (value) => {
        units.value = value;
        setLocalStorage('units', value);
    };

    const setDevice = (id) => {
        chosen.value = id;
        setLocalStorage('device', id);
    };

    const fetchDevices = async () => {
        try {
            devices.value = (await axios.get('/devices')).data;
            failed.value = false;
        } catch (error) {
            failed.value = true;
            console.warn('Devices unavailable:', error.message);
        }
        loaded.value = true;
    };

    const fetchNow = async () => {
        const device = mainId.value;
        if (!device) return;
        try {
            const { data } = await axios.get('/now', { params: { device } });
            if (device !== mainId.value) return;
            stats.value = data.stats;
            yesterday.value = data.yesterday;
        } catch (error) {
            console.warn('Figures unavailable:', error.message);
        }
    };

    const fetchWeather = async () => {
        const wanted = place.value;
        if (!wanted) return;
        try {
            const report = await getWeather(wanted);
            // Ignore an answer for a place that is no longer selected
            if (wanted !== place.value) return;
            lastWeather.value = report;
            weatherFailed.value = false;
        } catch (error) {
            weatherFailed.value = true;
            console.warn('Weather unavailable:', error.message);
        }
    };

    const setPlace = (value) => {
        place.value = value;
        lastWeather.value = null;
        weatherFailed.value = false;
        if (value) setLocalStorage('place', value);
        else localStorage.removeItem('place');
        fetchWeather();
    };

    const fetchHistory = async () => {
        const wanted = range.value;
        try {
            const list = await Promise.all(devices.value.map(async ({ id }) =>
                [id, (await axios.get('/history', { params: { device: id, range: wanted } })).data]));
            // Ignore an answer for a range that is no longer selected
            if (wanted === range.value) histories.value = Object.fromEntries(list);
        } catch (error) {
            console.warn('History unavailable:', error.message);
        }
    };

    const fetchSpikes = async () => {
        const device = mainId.value;
        const wanted = range.value;
        if (!device) return;
        try {
            const { data } = await axios.get('/spikes', { params: { device, range: wanted } });
            if (device === mainId.value && wanted === range.value) spikes.value = data;
        } catch (error) {
            console.warn('Spikes unavailable:', error.message);
        }
    };

    const fetchDayParts = async () => {
        const device = mainId.value;
        if (!device) return;
        try {
            const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
            const { data } = await axios.get('/dayparts', { params: { device, tz } });
            if (device === mainId.value) dayParts.value = data;
        } catch (error) {
            console.warn('Month view unavailable:', error.message);
        }
    };

    const refresh = async () => {
        await fetchDevices();
        fetchNow();
        fetchHistory();
        fetchSpikes();
    };

    watch(range, () => {
        fetchHistory();
        fetchSpikes();
    });
    watch(mainId, () => {
        stats.value = {};
        yesterday.value = {};
        spikes.value = [];
        dayParts.value = [];
        fetchNow();
        fetchSpikes();
        fetchDayParts();
    });

    let stream;
    let timers = [];
    onMounted(() => {
        const savedUnits = readLocalStorage('units');
        if (savedUnits === 'imperial' || savedUnits === 'metric') units.value = savedUnits;
        const savedPlace = readLocalStorage('place');
        if (savedPlace?.name && savedPlace.latitude && savedPlace.longitude) place.value = savedPlace;
        else if (import.meta.env.VITE_DEMO) place.value = DEMO_PLACE;
        fetchWeather();
        chosen.value = readLocalStorage('device');
        refresh();
        stream = new EventSource(`${axios.defaults.baseURL}/stream`);
        stream.addEventListener('update', refresh);
        timers = [
            setInterval(() => { clock.value = new Date(); }, 1000),
            // Covers a dropped stream
            setInterval(fetchDevices, 60 * 1000),
            setInterval(fetchDayParts, 15 * 60 * 1000),
            setInterval(fetchWeather, 15 * 60 * 1000),
        ];
    });
    onUnmounted(() => {
        stream?.close();
        timers.forEach(clearInterval);
    });

    return {
        loaded, failed, clock, devices, airDevices, climateDevices, extras, mainId, metrics, metric,
        reading, isOnline, isLive, stats, yesterday, histories, history, spikes, dayParts, range,
        place, weather, weatherFailed, units, isImperial, unitFor, convert, show, setUnits, setPlace, setDevice,
    };
});
