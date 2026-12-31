<template>
    <header class="container relative flex flex-wrap items-center gap-x-[2.5rem] gap-y-[0.5rem] py-[0.875rem] text-[0.9375rem]">
        <h1 class="label flex-1 lg:flex-none">{{ t.header.title }}</h1>
        <SettingsMenu ref="menu" class="lg:order-last" />

        <div class="flex items-center gap-x-[0.75rem] max-lg:basis-full">
            <p class="figure">{{ time.value }}<span v-if="time.period" class="ml-[0.25rem] text-[1rem] font-semibold tracking-normal">{{ time.period }}</span></p>
            <div class="min-w-0 leading-snug">
                <p class="first-letter:uppercase">{{ date }}</p>
                <p role="status" class="text-muted">{{ status }}</p>
            </div>
        </div>

        <OutsideWeather class="max-lg:basis-full lg:flex-1" @add="menu.openPlace()" />
    </header>
</template>

<script setup>
import { computed, ref } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { locale, t } from '@/utils/language.js';
import { formatMoment, formatTime } from '@/utils/readings.js';
import OutsideWeather from '@/components/OutsideWeather.vue';
import SettingsMenu from '@/components/SettingsMenu.vue';

const sensors = useSensorStore();
const menu = ref(null);

const time = computed(() => {
    const parts = new Intl.DateTimeFormat(locale.value, { hour: 'numeric', minute: '2-digit' }).formatToParts(sensors.clock);
    return {
        value: parts.filter(({ type }) => type !== 'dayPeriod').map(({ value }) => value).join('').trim(),
        period: parts.find(({ type }) => type === 'dayPeriod')?.value,
    };
});
const date = computed(() => sensors.clock.toLocaleDateString(locale.value, { weekday: 'long', month: 'long', day: 'numeric' }));

const status = computed(() => {
    const { header, page } = t.value;
    if (!sensors.loaded) return header.loading;
    if (sensors.failed) return header.serverDown;
    if (!sensors.devices.length) return page.noSensors;
    if (!sensors.reading) return header.offline;
    if (sensors.isOnline) return header.live(formatTime(sensors.reading.time));
    return header.offlineSince(formatMoment(sensors.reading.time, sensors.clock));
});
</script>
