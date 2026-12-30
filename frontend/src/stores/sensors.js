import axios from 'axios';
import { ref, computed, onMounted } from 'vue';
import { defineStore } from 'pinia';
import { setLocalStorage } from '@/utils/localStorage.js';

export const useSensorStore = defineStore('sensors', () => {
    // State
    const data = ref(null);
    const deviceInfo = ref(null);
    const units = ref('imperial');

    // Readings fall back to 0 when the sensor has no data
    const reading = (key) => Math.round(data.value?.[key]?.value ?? 0);

    const isOnline = computed(() => data.value !== null);

    const temperature = computed(() => {
        const celsius = data.value?.temperature?.value;
        // Without a reading show a plain 0, not 0°C converted to 32°F
        if (celsius == null) return 0;
        return Math.round(units.value === 'imperial' ? celsius * 9 / 5 + 32 : celsius);
    });
    const temperatureUnit = computed(() => units.value === 'imperial' ? '°F' : '°C');

    const timestamp = computed(() => {
        const value = data.value?.timestamp?.value;
        if (!value) return null;
        // The API may send seconds, Date needs milliseconds
        return new Date(value < 1e12 ? value * 1000 : value).toLocaleTimeString();
    });

    // Methods
    const toggleUnits = () => {
        units.value = units.value === 'imperial' ? 'metric' : 'imperial';
        setLocalStorage('units', units.value);
    }
    const fetchData = async () => {
        try {
            const res = await axios.get('/sensors');
            // Filter data for single device setup
            const device = res.data?.devices?.[0];
            data.value = device?.data ?? null;
            deviceInfo.value = device?.info ?? null;
        } catch (error) {
            data.value = null;
            deviceInfo.value = null;
            console.warn('Sensor data unavailable:', error.message);
        }
    }

    const setUnitsFromLocalStorage = () => {
        const value = localStorage.getItem('units');
        if (value) {
            units.value = JSON.parse(value);
        }
    }

    onMounted(() => {
        setUnitsFromLocalStorage();
    });
    return { data, deviceInfo, units, isOnline, temperature, temperatureUnit, timestamp, reading, fetchData, toggleUnits };
});
