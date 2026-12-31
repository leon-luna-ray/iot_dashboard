<template>
    <header class="container flex flex-wrap items-start justify-between gap-x-[3rem] gap-y-[1.5rem] py-[1.5rem]">
        <div>
            <h1 class="label">Home air</h1>
            <p class="display whitespace-nowrap">
                {{ time.value }}<span v-if="time.period" class="ml-[0.5rem] text-[2rem] font-semibold tracking-normal">{{ time.period }}</span>
            </p>
            <p class="body-text-1">{{ date }}</p>
        </div>

        <OutsideWeather />

        <div class="flex flex-col items-start gap-y-[0.75rem]">
            <div class="flex flex-wrap items-center gap-x-[1rem] gap-y-[0.75rem]">
                <div class="flex gap-x-seam" role="group" aria-label="Temperature unit">
                    <button class="tab" :aria-pressed="sensors.isImperial" @click="sensors.setUnits('imperial')">°F</button>
                    <button class="tab" :aria-pressed="!sensors.isImperial" @click="sensors.setUnits('metric')">°C</button>
                </div>
                <p role="status">{{ status }}</p>
            </div>
            <div class="flex flex-wrap gap-x-[1rem] gap-y-[0.75rem]">
                <div v-if="sensors.airDevices.length > 1">
                    <label for="device" class="block">Air readings from</label>
                    <select id="device" :value="sensors.mainId" class="field" @change="sensors.setDevice($event.target.value)">
                        <option v-for="device in sensors.airDevices" :key="device.id" :value="device.id">{{ device.name }}</option>
                    </select>
                </div>
                <div>
                    <label for="theme" class="block">Theme</label>
                    <select id="theme" v-model="look.theme" class="field">
                        <option v-for="item in THEMES" :key="item.key" :value="item.key">{{ item.label }}</option>
                    </select>
                </div>
                <div>
                    <label for="mode" class="block">Light or dark</label>
                    <select id="mode" v-model="look.mode" class="field">
                        <option v-for="item in MODES" :key="item.key" :value="item.key">{{ item.label }}</option>
                    </select>
                </div>
            </div>
        </div>
    </header>
</template>

<script setup>
import { computed } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { MODES, THEMES, useThemeStore } from '@/stores/theme';
import { formatDay, formatTime } from '@/utils/readings.js';
import OutsideWeather from '@/components/OutsideWeather.vue';

const sensors = useSensorStore();
const look = useThemeStore();

const time = computed(() => {
    const parts = new Intl.DateTimeFormat([], { hour: 'numeric', minute: '2-digit' }).formatToParts(sensors.clock);
    return {
        value: parts.filter(({ type }) => type !== 'dayPeriod').map(({ value }) => value).join('').trim(),
        period: parts.find(({ type }) => type === 'dayPeriod')?.value,
    };
});
const date = computed(() => sensors.clock.toLocaleDateString([], { weekday: 'long', month: 'long', day: 'numeric' }));

const status = computed(() => {
    if (!sensors.loaded) return 'Loading';
    if (sensors.failed) return 'Server not responding';
    if (!sensors.devices.length) return 'No sensors yet';
    if (!sensors.reading) return 'Sensor offline';
    const at = formatTime(sensors.reading.time);
    if (sensors.isOnline) return `Sensor live, ${at}`;
    return `Sensor offline since ${at} ${formatDay(sensors.reading.time, sensors.clock)}`;
});
</script>
