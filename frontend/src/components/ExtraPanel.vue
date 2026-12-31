<template>
    <section class="plates grid grid-cols-[repeat(auto-fit,minmax(min(16rem,100%),1fr))] gap-[max(1px,var(--seam-width))]" :aria-label="t.readings.others">
        <div v-for="{ device, info } in sensors.extras" :key="`${device.id}/${info.key}`" class="block-tile bg-fog">
            <div class="flex flex-wrap justify-between gap-x-[1rem]">
                <h2 class="label">{{ info.label }}</h2>
                <p>{{ device.name }}</p>
            </div>
            <p class="text-[3rem] leading-[0.9] font-extrabold tracking-tight">
                {{ value(device, info) }}<span class="ml-[0.375rem] text-[1rem] font-semibold tracking-normal">{{ info.unit }}</span>
            </p>
            <Sparkline v-if="sensors.histories[device.id]" v-bind="chart(device)" :metric="info.key" class="h-[3.5rem]" />
            <p>{{ sensors.isLive(device) ? spread(device, info) : t.readings.offline }}</p>
        </div>
    </section>
</template>

<script setup>
import { useSensorStore } from '@/stores/sensors';
import { locale, t } from '@/utils/language.js';
import Sparkline from '@/components/Sparkline.vue';

const sensors = useSensorStore();

// These can be any size, so small numbers keep a decimal
const format = (number) => number == null ? '–' : number.toLocaleString(locale.value, { maximumFractionDigits: Math.abs(number) < 100 ? 1 : 0 });
const value = (device, { key }) => format(device.values?.[key]);
const chart = ({ id }) => {
    const { points, start, end, step } = sensors.histories[id];
    return { points, start, end, step };
};
const spread = ({ id }, { key }) => {
    const stat = sensors.histories[id]?.stats[key];
    return stat ? t.value.readings.spread(t.value.ranges[sensors.range].label, format(stat.min), format(stat.max)) : t.value.noData;
};
</script>
