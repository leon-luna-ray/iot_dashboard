<template>
    <section class="container flex flex-col gap-y-[1.25rem] pb-[2.5rem]">
        <div class="flex flex-wrap items-baseline justify-between gap-x-[1rem]">
            <h2 class="h3">{{ t.spikes.title }}</h2>
            <p class="text-muted">{{ t.spikes.limits }}</p>
        </div>
        <ul v-if="sensors.spikes.length" class="grid sm:grid-cols-2 lg:grid-cols-4 gap-[1rem]">
            <li v-for="spike in shown" :key="`${spike.metric}${spike.start}`" class="p-[1.25rem] bg-fog rounded-plate inset-ring inset-ring-edge">
                <p class="h4">{{ t.spikes.hit(t.metrics[spike.metric], Math.round(spike.peak)) }}</p>
                <p>{{ t.spikes.when(formatMoment(spike.start, sensors.clock), formatDuration(spike.end - spike.start)) }}</p>
            </li>
        </ul>
        <p v-else class="body-text-1">{{ t.spikes.none(t.ranges[sensors.range].during) }}</p>
        <button v-if="sensors.spikes.length > LIMIT" class="tab self-start" :aria-expanded="all" @click="all = !all">
            {{ all ? t.spikes.fewer : t.spikes.all(sensors.spikes.length) }}
        </button>
    </section>
</template>

<script setup>
import { computed, ref } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { formatDuration, formatMoment } from '@/utils/readings.js';
import { t } from '@/utils/language.js';

const LIMIT = 8;
const sensors = useSensorStore();
const all = ref(false);
const shown = computed(() => all.value ? sensors.spikes : sensors.spikes.slice(0, LIMIT));
</script>
