<template>
    <section id="history" class="container flex flex-col gap-y-[1.25rem] py-[2rem]">
        <p v-if="advice" class="body-text-1 font-semibold">{{ advice }}</p>
        <div class="flex flex-wrap items-center justify-between gap-[1rem]">
            <h2 class="h3">{{ info.label }}, last {{ rangeLabel }}</h2>
            <div class="flex gap-x-seam" role="group" aria-label="Time range">
                <button v-for="item in RANGES" :key="item.key" class="tab" :aria-pressed="sensors.range === item.key" @click="sensors.range = item.key">{{ item.label }}</button>
            </div>
        </div>

        <div v-if="chart.points.length">
            <p class="h-[1.75rem] body-text-1 tabular-nums">{{ readout }}</p>
            <div
                ref="area" class="relative h-[12.5rem] touch-pan-y" tabindex="0" role="slider"
                :aria-label="`${info.label} over the last ${rangeLabel}`" aria-valuemin="0" :aria-valuemax="chart.points.length - 1"
                :aria-valuenow="index" :aria-valuetext="readout"
                @pointermove="point" @pointerdown="point" @pointerleave="picked = null"
                @keydown.left.prevent="move(-1)" @keydown.right.prevent="move(1)" @keydown.home.prevent="picked = 0" @keydown.end.prevent="picked = chart.points.length - 1"
            >
                <svg viewBox="0 0 1000 200" preserveAspectRatio="none" class="block size-full overflow-visible" aria-hidden="true">
                    <path v-for="part in chart.segments" :key="part.area" :d="part.area" class="fill-chart" />
                    <path v-for="part in chart.segments" :key="part.line" :d="part.line" fill="none" class="stroke-line" stroke-width="3" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
                    <path v-if="limitY !== null" :d="`M0 ${limitY}H1000`" class="stroke-ink" stroke-width="1.5" stroke-dasharray="5 5" vector-effect="non-scaling-stroke" />
                    <path v-if="picked !== null" :d="`M${current.x} 0V200`" class="stroke-ink" stroke-width="1.5" vector-effect="non-scaling-stroke" />
                </svg>
            </div>
            <div class="relative h-[1.5rem] mt-[0.5rem] text-[0.875rem] text-muted" aria-hidden="true">
                <span v-for="(tick, i) in ticks" :key="tick.x" class="absolute whitespace-nowrap -translate-x-1/2" :class="{ 'max-sm:hidden': i % 2 }" :style="{ left: `${tick.x}%` }">{{ tick.label }}</span>
            </div>
        </div>
        <p v-else class="grid place-items-center h-[12.5rem] bg-fog rounded-plate body-text-1">No readings for this time yet</p>

        <div class="flex flex-wrap gap-x-[2.5rem] gap-y-[0.75rem] body-text-1">
            <template v-if="stat">
                <p><strong>High {{ format(stat.max) }}</strong> at {{ at(stat.maxAt) }}</p>
                <p><strong>Low {{ format(stat.min) }}</strong> at {{ at(stat.minAt) }}</p>
                <p><strong>Average {{ format(stat.avg) }}</strong></p>
            </template>
            <p v-if="limitY !== null">Dashed line: {{ info.limit }} {{ info.unit }}</p>
            <p v-if="sensors.reading?.battery != null"><strong>Battery {{ Math.round(sensors.reading.battery) }}%</strong></p>
            <a :href="exportUrl" download class="underline sm:ml-auto">Export CSV</a>
        </div>
    </section>
</template>

<script setup>
import axios from 'axios';
import { computed, ref, watch } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { METRICS, RANGES, formatDay, formatTime } from '@/utils/readings.js';
import { plot } from '@/utils/plot.js';

const sensors = useSensorStore();
const exportUrl = computed(() => `${axios.defaults.baseURL}/export.csv?device=${sensors.mainId}`);
const HEIGHT = 200;

const area = ref(null);
const picked = ref(null);

const info = computed(() => METRICS[sensors.metric]);
const rangeLabel = computed(() => RANGES.find(({ key }) => key === sensors.range).label);
const stat = computed(() => sensors.history?.stats[sensors.metric]);
const unit = computed(() => sensors.metric === 'temperature' ? '°' : ` ${info.value.unit}`);
const format = (value) => `${sensors.show(sensors.metric, value)}${unit.value}`;
const at = (time) => `${formatTime(time)} ${formatDay(time, sensors.clock)}`;

const chart = computed(() => plot({
    points: sensors.history?.points ?? [],
    start: sensors.history?.start ?? 0,
    end: sensors.history?.end ?? 1,
    step: sensors.history?.step ?? 1,
    metric: sensors.metric,
    height: HEIGHT,
    convert: (value) => sensors.convert(sensors.metric, value),
    fromZero: sensors.metric.startsWith('pm'),
}));
const limitY = computed(() => {
    const { low, high } = chart.value;
    const limit = info.value.limit;
    return limit && limit > low && limit < high ? HEIGHT - ((limit - low) / (high - low)) * HEIGHT : null;
});

watch(() => [sensors.metric, sensors.range], () => { picked.value = null; });

const index = computed(() => Math.min(picked.value ?? Infinity, chart.value.points.length - 1));
const current = computed(() => chart.value.points[index.value]);
const readout = computed(() => current.value ? `${at(current.value.time)}: ${Math.round(current.value.value)}${unit.value}` : '');
const move = (by) => {
    picked.value = Math.min(chart.value.points.length - 1, Math.max(0, index.value + by));
};
const point = (event) => {
    const box = area.value.getBoundingClientRect();
    const x = ((event.clientX - box.left) / box.width) * 1000;
    let best = 0;
    chart.value.points.forEach((p, i) => {
        if (Math.abs(p.x - x) < Math.abs(chart.value.points[best].x - x)) best = i;
    });
    picked.value = best;
};

const ticks = computed(() => {
    if (!sensors.history) return [];
    const { start, end } = sensors.history;
    const daily = sensors.range !== '24h';
    const jump = { '24h': 4, '7d': 1, '30d': 4 }[sensors.range];
    const date = new Date(start * 1000);
    if (daily) date.setHours(24, 0, 0, 0);
    else date.setHours(Math.ceil((date.getHours() + 1) / 4) * 4, 0, 0, 0);
    const list = [];
    while (date.getTime() / 1000 < end) {
        const x = ((date.getTime() / 1000 - start) / (end - start)) * 100;
        if (x > 3 && x < 97) {
            list.push({ x, label: daily ? date.toLocaleDateString([], { month: 'short', day: 'numeric' }) : date.toLocaleTimeString([], { hour: 'numeric' }) });
        }
        if (daily) date.setDate(date.getDate() + jump);
        else date.setHours(date.getHours() + jump);
    }
    return list;
});

const advice = computed(() => {
    if (!sensors.isOnline) return '';
    const { co2, pm25 } = sensors.reading;
    const outside = sensors.weather?.pm25;
    const stuffy = co2 >= 1000;
    const dusty = pm25 > 35;
    if (!stuffy && !dusty) return '';
    const problem = stuffy && dusty ? 'CO₂ and particles are high' : stuffy ? 'CO₂ is high' : 'Particles are high';
    if (outside == null) return `${problem}. Fresh air may help.`;
    if (outside > 35) return `${problem}, but the air outside is poor too. Keep the windows closed.`;
    return `${problem}, and the air outside is cleaner. Open a window.`;
});
</script>
