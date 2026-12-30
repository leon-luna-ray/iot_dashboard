import axios from 'axios';
import { ref, computed, watch, onMounted, onUnmounted } from 'vue';
import { defineStore } from 'pinia';
import { setLocalStorage } from '@/utils/localStorage.js';
import { getWeather } from '@/utils/weather.js';
import { METRICS, toFahrenheit } from '@/utils/readings.js';

// The sensor reports once a minute, so five minutes of silence means trouble
const LIVE_SECONDS = 5 * 60;
// Older weather than this is hidden instead of shown as current
const WEATHER_MAX_AGE = 2 * 60 * 60 * 1000;

const readLocalStorage = (key) => {
    try {
        return JSON.parse(localStorage.getItem(key));
    } catch {
        return null;
    }
};

export const useSensorStore = defineStore('sensors', () => {
    // State
    const reading = ref(null);
    const stats = ref({});
    const yesterday = ref(null);
    const place = ref(null);
    const lastWeather = ref(null);
    const weatherFailed = ref(false);
    const history = ref(null);
    const spikes = ref([]);
    const dayParts = ref([]);
    const thermostat = ref(null);
    const loaded = ref(false);
    const failed = ref(false);
    const units = ref('imperial');
    const metric = ref('pm25');
    const range = ref('24h');
    const clock = ref(new Date());

    const isOnline = computed(() =>
        reading.value !== null && clock.value.getTime() / 1000 - reading.value.time < LIVE_SECONDS);

    // The server clears the readings while the thermostat is offline. The time
    // covers a page that lost the server.
    const climate = computed(() => {
        const now = thermostat.value?.now;
        return now?.online && clock.value.getTime() / 1000 - now.time < LIVE_SECONDS ? now : null;
    });

    const weather = computed(() =>
        lastWeather.value && clock.value.getTime() - lastWeather.value.fetched < WEATHER_MAX_AGE ? lastWeather.value : null);

    // Methods
    const isImperial = computed(() => units.value === 'imperial');
    const unitFor = (key) => key === 'temperature' ? (isImperial.value ? '°F' : '°C') : METRICS[key].unit;
    const convert = (key, value) =>
        value != null && key === 'temperature' && isImperial.value ? toFahrenheit(value) : value;
    // Readings fall back to 0 when the sensor has no data
    const show = (key, value) => value == null ? 0 : Math.round(convert(key, value));

    const setUnits = (value) => {
        units.value = value;
        setLocalStorage('units', value);
    };

    const fetchNow = async () => {
        try {
            const { data } = await axios.get('/now');
            reading.value = data.reading;
            stats.value = data.stats;
            yesterday.value = data.yesterday;
            failed.value = false;
        } catch (error) {
            failed.value = true;
            console.warn('Readings unavailable:', error.message);
        }
        loaded.value = true;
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
            const params = { range: wanted };
            const [points, list] = await Promise.all([axios.get('/history', { params }), axios.get('/spikes', { params })]);
            // Ignore an answer for a range that is no longer selected
            if (wanted !== range.value) return;
            history.value = points.data;
            spikes.value = list.data;
        } catch (error) {
            console.warn('History unavailable:', error.message);
        }
    };

    const fetchThermostat = async () => {
        const wanted = range.value;
        try {
            const { data } = await axios.get('/thermostat', { params: { range: wanted } });
            if (wanted === range.value) thermostat.value = data;
        } catch (error) {
            console.warn('Thermostat unavailable:', error.message);
        }
    };

    const fetchDayParts = async () => {
        try {
            const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
            dayParts.value = (await axios.get('/dayparts', { params: { tz } })).data;
        } catch (error) {
            console.warn('Month view unavailable:', error.message);
        }
    };

    const refresh = () => {
        fetchNow();
        fetchHistory();
        fetchThermostat();
    };

    watch(range, () => {
        fetchHistory();
        fetchThermostat();
    });

    let stream;
    let timers = [];
    onMounted(() => {
        const savedUnits = readLocalStorage('units');
        if (savedUnits === 'imperial' || savedUnits === 'metric') units.value = savedUnits;
        const savedPlace = readLocalStorage('place');
        if (savedPlace?.name && savedPlace.latitude && savedPlace.longitude) place.value = savedPlace;
        fetchWeather();
        refresh();
        fetchDayParts();
        stream = new EventSource(`${axios.defaults.baseURL}/stream`);
        stream.addEventListener('reading', refresh);
        timers = [
            setInterval(() => { clock.value = new Date(); }, 1000),
            // Covers a dropped stream
            setInterval(fetchNow, 60 * 1000),
            setInterval(fetchThermostat, 60 * 1000),
            setInterval(fetchDayParts, 15 * 60 * 1000),
            setInterval(fetchWeather, 15 * 60 * 1000),
        ];
    });
    onUnmounted(() => {
        stream?.close();
        timers.forEach(clearInterval);
    });

    return {
        reading, stats, yesterday, place, weather, weatherFailed, history, spikes, dayParts, thermostat, climate, loaded, failed,
        units, metric, range, clock, isOnline, isImperial, unitFor, convert, show, setUnits, setPlace,
    };
});
