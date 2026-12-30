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
            <div class="flex" role="group" aria-label="Temperature unit">
                <button class="tab" :aria-pressed="sensors.isImperial" @click="sensors.setUnits('imperial')">°F</button>
                <button class="tab" :aria-pressed="!sensors.isImperial" @click="sensors.setUnits('metric')">°C</button>
            </div>
            <p role="status">{{ status }}</p>
            <div v-if="sensors.airDevices.length > 1">
                <label for="device" class="block">Air readings from</label>
                <select id="device" :value="sensors.mainId" class="min-h-[2.75rem] px-[0.75rem] text-[1rem] bg-page border border-muted" @change="sensors.setDevice($event.target.value)">
                    <option v-for="device in sensors.airDevices" :key="device.id" :value="device.id">{{ device.name }}</option>
                </select>
            </div>
        </div>
    </header>
</template>

<script setup>
import { computed } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { formatDay, formatTime } from '@/utils/readings.js';
import OutsideWeather from '@/components/OutsideWeather.vue';

const sensors = useSensorStore();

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
