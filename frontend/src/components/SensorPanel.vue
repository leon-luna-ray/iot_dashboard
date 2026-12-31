<template>
    <section class="plates grid" :class="{ 'lg:grid-cols-[4fr_5fr]': hasTemperature && tiles.length }" :aria-label="t.readings.name">
        <section v-if="hasTemperature" class="block-tile bg-lead text-on-lead lg:p-[2rem]">
            <div class="flex flex-wrap justify-between gap-x-[1rem] gap-y-[0.25rem]">
                <h2 class="label"><button class="tile-button" :aria-pressed="sensors.metric === 'temperature'" @click="select('temperature')">{{ t.metrics.temperature }}</button></h2>
                <p v-if="change" class="label">{{ change }}</p>
            </div>
            <p class="text-[clamp(8.5rem,17vw,13.5rem)] leading-[0.8] font-extrabold tracking-[-0.01em]">
                {{ value('temperature') }}<span class="text-[clamp(2.5rem,5vw,4rem)] leading-[1.1] font-semibold tracking-normal align-top">{{ sensors.unitFor('temperature') }}</span>
            </p>
            <Sparkline v-if="day" v-bind="day" metric="temperature" :width="4" class="h-[5.5rem]" />
            <p class="body-text-1">{{ summary }}</p>
        </section>

        <div v-if="tiles.length" class="grid grid-cols-2 gap-seam">
            <section v-for="(tile, i) in tiles" :key="tile.key" class="block-tile" :class="[tile.class, { 'col-span-2': tiles.length % 2 && i === tiles.length - 1 }]">
                <div class="flex flex-wrap justify-between gap-x-[1rem]">
                    <h2 class="label"><button class="tile-button" :aria-pressed="sensors.metric === tile.key" @click="select(tile.key)">{{ t.metrics[tile.key] }}</button></h2>
                    <p v-if="sensors.isOnline" class="label">{{ describe(tile.key, sensors.reading[tile.key]) }}</p>
                </div>
                <p class="text-[3rem] sm:text-[4rem] leading-[0.9] font-extrabold tracking-tight">
                    {{ value(tile.key) }}<span class="ml-[0.375rem] text-[1rem] sm:text-[1.25rem] font-semibold tracking-normal">{{ sensors.unitFor(tile.key) }}</span>
                </p>
                <Sparkline v-if="day" v-bind="day" :metric="tile.key" class="h-[3.5rem]" />
                <p>{{ spread(tile.key) }}</p>
            </section>
        </div>
    </section>
</template>

<script setup>
import { computed, shallowRef, watch } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { describe, dewPoint, formatMoment } from '@/utils/readings.js';
import { t } from '@/utils/language.js';
import Sparkline from '@/components/Sparkline.vue';

const sensors = useSensorStore();

const TILES = [
    { key: 'humidity', class: 'bg-steel text-on-steel' },
    { key: 'co2', class: 'bg-flame text-on-flame' },
    { key: 'pm25', class: 'bg-peach text-on-peach' },
    { key: 'pm10', class: 'bg-fog text-ink' },
];
const tiles = computed(() => TILES.filter(({ key }) => sensors.metrics.includes(key)));
const hasTemperature = computed(() => sensors.metrics.includes('temperature'));

// The small charts always show a day, whatever range the big chart is on
const day = shallowRef(null);
watch(() => [sensors.mainId, sensors.history], ([id, history], [oldId] = []) => {
    if (id !== oldId) day.value = null;
    if (!history || history.step !== 300) return;
    const { points, start, end, step } = history;
    day.value = { points, start, end, step };
}, { immediate: true });

const select = (key) => {
    sensors.metric = key;
    document.getElementById('history')?.scrollIntoView({ block: 'nearest', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' });
};
const value = (key) => sensors.show(key, sensors.reading?.[key]);
const at = (time) => formatMoment(time, sensors.clock);

const spread = (key) => {
    const stat = sensors.stats[key];
    return stat ? t.value.readings.spread(t.value.ranges['24h'].label, sensors.show(key, stat.min), sensors.show(key, stat.max)) : t.value.noData;
};
const change = computed(() => {
    const before = sensors.yesterday?.temperature;
    if (!sensors.isOnline || before == null || sensors.reading.temperature == null) return '';
    const gap = value('temperature') - sensors.show('temperature', before);
    if (gap === 0) return t.value.readings.sameAsYesterday;
    return gap < 0 ? t.value.readings.down(-gap) : t.value.readings.up(gap);
});
const summary = computed(() => {
    const stat = sensors.stats.temperature;
    if (!stat) return t.value.noData;
    const range = t.value.readings.lowHigh(sensors.show('temperature', stat.min), at(stat.minAt), sensors.show('temperature', stat.max), at(stat.maxAt));
    const dew = dewPoint(sensors.reading?.temperature, sensors.reading?.humidity);
    return sensors.isOnline && dew != null ? `${range} ${t.value.readings.dewPoint(sensors.show('temperature', dew))}` : range;
});
</script>
