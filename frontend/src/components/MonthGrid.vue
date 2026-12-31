<template>
    <section class="bg-month text-on-month">
        <div class="container flex flex-col gap-y-[1.25rem] py-[2rem]">
            <div class="flex flex-wrap items-baseline justify-between gap-x-[1rem]">
                <h2 class="h3">{{ METRICS[sensors.metric].label }} by time of day</h2>
                <p class="body-text-1">{{ finding }} Last 30 days, darker means higher.</p>
            </div>
            <div class="relative overflow-x-auto" tabindex="0" role="region" aria-label="Last 30 days by time of day">
                <table class="w-full min-w-[40rem] table-fixed border-separate border-spacing-[0.25rem] -mx-[0.25rem]">
                    <caption class="sr-only">Average {{ METRICS[sensors.metric].label }} for each part of the day</caption>
                    <colgroup><col class="w-[5.5rem]" /><col v-for="day in days" :key="day.key" /></colgroup>
                    <thead class="sr-only">
                        <tr><th scope="col">Time of day</th><th v-for="day in days" :key="day.key" scope="col">{{ day.label }}</th></tr>
                    </thead>
                    <tbody>
                        <tr v-for="(part, i) in PARTS" :key="part">
                            <th scope="row" class="text-left text-[0.875rem] font-normal">{{ part }}</th>
                            <td v-for="day in days" :key="day.key" class="h-[1.875rem] p-0 rounded-cell" :class="shade(cells[`${day.key}/${i}`])" :title="describeCell(day, part, cells[`${day.key}/${i}`])">
                                <span class="sr-only">{{ cells[`${day.key}/${i}`] == null ? 'No data' : sensors.show(sensors.metric, cells[`${day.key}/${i}`]) }}</span>
                            </td>
                        </tr>
                    </tbody>
                </table>
                <div class="flex justify-between min-w-[40rem] pl-[5.5rem] text-[0.875rem]" aria-hidden="true">
                    <span>{{ days[0].label }}</span><span>{{ days[days.length - 1].label }}</span>
                </div>
            </div>
        </div>
    </section>
</template>

<script setup>
import { computed } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { METRICS } from '@/utils/readings.js';

const PARTS = ['Night', 'Morning', 'Afternoon', 'Evening'];
const SHADES = ['bg-heat-1', 'bg-heat-2', 'bg-heat-3', 'bg-heat-4'];
const sensors = useSensorStore();

const pad = (n) => String(n).padStart(2, '0');
const today = computed(() => sensors.clock.toDateString());
const days = computed(() => Array.from({ length: 30 }, (_, i) => {
    const date = new Date(today.value);
    date.setDate(date.getDate() - 29 + i);
    return {
        key: `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`,
        label: date.toLocaleDateString([], { month: 'short', day: 'numeric' }),
    };
}));

const cells = computed(() => Object.fromEntries(sensors.dayParts.map((p) => [`${p.day}/${p.part}`, p.values[sensors.metric]])));

// Air quality has fixed steps. Temperature and humidity are split across the month's own range.
const cuts = computed(() => {
    if (METRICS[sensors.metric].cuts) return METRICS[sensors.metric].cuts;
    const values = Object.values(cells.value).filter((v) => v != null);
    const low = Math.min(...values);
    const high = Math.max(...values);
    return [0.25, 0.5, 0.75].map((share) => low + (high - low) * share);
});
const shade = (value) => value == null ? 'outline outline-1 -outline-offset-1 outline-on-month/30' : SHADES[cuts.value.filter((cut) => value > cut).length];
const describeCell = (day, part, value) =>
    `${day.label}, ${part.toLowerCase()}: ${value == null ? 'no data' : `${sensors.show(sensors.metric, value)} ${sensors.unitFor(sensors.metric)}`}`;

const finding = computed(() => {
    const averages = PARTS.map((part, i) => {
        const values = days.value.map((day) => cells.value[`${day.key}/${i}`]).filter((v) => v != null);
        return { part, days: values.length, value: values.reduce((sum, v) => sum + v, 0) / values.length };
    });
    if (averages.some((a) => a.days < 7)) return '';
    const [top, next] = averages.sort((a, b) => b.value - a.value);
    return top.value > next.value * 1.1 ? `${top.part}s run highest.` : '';
});
</script>
