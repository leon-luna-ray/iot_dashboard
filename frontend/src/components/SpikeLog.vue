<template>
    <section class="container flex flex-col gap-y-[1.25rem] pb-[2.5rem]">
        <div class="flex flex-wrap items-baseline justify-between gap-x-[1rem]">
            <h2 class="h3">Spikes</h2>
            <p class="text-muted">PM2.5 above 35 or CO₂ above 1,000</p>
        </div>
        <ul v-if="sensors.spikes.length" class="grid sm:grid-cols-2 lg:grid-cols-4 gap-[1rem]">
            <li v-for="spike in shown" :key="`${spike.metric}${spike.start}`" class="p-[1.25rem] bg-fog rounded-plate inset-ring inset-ring-edge">
                <p class="h4">{{ METRICS[spike.metric].label }} hit {{ Math.round(spike.peak) }}</p>
                <p>{{ formatTime(spike.start) }} {{ formatDay(spike.start, sensors.clock) }}, for {{ formatDuration(spike.end - spike.start) }}</p>
            </li>
        </ul>
        <p v-else class="body-text-1">None in the last {{ rangeLabel }}.</p>
        <button v-if="sensors.spikes.length > LIMIT" class="tab self-start" :aria-expanded="all" @click="all = !all">
            {{ all ? 'Show fewer' : `Show all ${sensors.spikes.length}` }}
        </button>
    </section>
</template>

<script setup>
import { computed, ref } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { METRICS, RANGES, formatDay, formatDuration, formatTime } from '@/utils/readings.js';

const LIMIT = 8;
const sensors = useSensorStore();
const all = ref(false);
const shown = computed(() => all.value ? sensors.spikes : sensors.spikes.slice(0, LIMIT));
const rangeLabel = computed(() => RANGES.find(({ key }) => key === sensors.range).label);
</script>
