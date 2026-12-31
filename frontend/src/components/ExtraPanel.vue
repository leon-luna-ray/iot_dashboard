<template>
    <section class="plates grid grid-cols-[repeat(auto-fit,minmax(min(16rem,100%),1fr))] gap-[max(1px,var(--seam-width))]" aria-label="Other readings">
        <div v-for="{ device, info } in sensors.extras" :key="`${device.id}/${info.key}`" class="block-tile bg-fog">
            <div class="flex flex-wrap justify-between gap-x-[1rem]">
                <h2 class="label">{{ info.label }}</h2>
                <p>{{ device.name }}</p>
            </div>
            <p class="text-[3rem] leading-[0.9] font-extrabold tracking-tight">
                {{ value(device, info) }}<span class="ml-[0.375rem] text-[1rem] font-semibold tracking-normal">{{ info.unit }}</span>
            </p>
            <Sparkline v-if="sensors.histories[device.id]" v-bind="chart(device)" :metric="info.key" class="h-[3.5rem]" />
            <p>{{ sensors.isLive(device) ? spread(device, info) : 'Offline' }}</p>
        </div>
    </section>
</template>

<script setup>
import { computed } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { RANGES } from '@/utils/readings.js';
import Sparkline from '@/components/Sparkline.vue';

const sensors = useSensorStore();
const rangeLabel = computed(() => RANGES.find(({ key }) => key === sensors.range).label);

// These can be any size, so small numbers keep a decimal
const format = (number) => number == null ? '–' : number.toLocaleString([], { maximumFractionDigits: Math.abs(number) < 100 ? 1 : 0 });
const value = (device, { key }) => format(device.values?.[key]);
const chart = ({ id }) => {
    const { points, start, end, step } = sensors.histories[id];
    return { points, start, end, step };
};
const spread = ({ id }, { key }) => {
    const stat = sensors.histories[id]?.stats[key];
    return stat ? `${rangeLabel.value}: ${format(stat.min)} to ${format(stat.max)}` : 'No data yet';
};
</script>
