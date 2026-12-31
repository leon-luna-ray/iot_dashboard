<template>
    <section class="plates grid lg:grid-cols-[4fr_5fr]" :aria-labelledby="`climate-${device.id}`">
        <div class="block-tile lg:p-[2rem]" :class="look">
            <div class="flex flex-wrap justify-between gap-x-[1rem]">
                <h2 :id="`climate-${device.id}`" class="label">{{ device.name }}</h2>
                <p v-if="now" class="label">{{ activity }}</p>
            </div>
            <template v-if="now">
                <p class="display">{{ degrees(now.temperature) }}</p>
                <div class="body-text-1">
                    <p class="font-semibold">{{ target }}</p>
                    <p>{{ details }}</p>
                </div>
            </template>
            <p v-else class="h4">{{ t.climate.offline(device.name) }}</p>
        </div>

        <div class="flex flex-col gap-y-[1rem] min-w-0 p-[1rem] sm:p-[1.5rem] lg:p-[2rem] bg-page rounded-plate inset-ring inset-ring-edge">
            <h3 class="label">{{ t.climate.title(t.ranges[sensors.range].last) }}</h3>
            <template v-if="extent.length">
                <div class="flex gap-x-[0.75rem]">
                    <div class="flex flex-col justify-between text-[0.875rem] text-muted tabular-nums" aria-hidden="true">
                        <span>{{ Math.round(Math.max(...extent)) }}°</span>
                        <span>{{ Math.round(Math.min(...extent)) }}°</span>
                    </div>
                    <svg viewBox="0 0 1000 120" preserveAspectRatio="none" class="block flex-1 min-w-0 h-[8rem] overflow-visible" role="img" :aria-label="summary">
                        <path v-for="d in lines.target" :key="d" :d="d" fill="none" class="stroke-ink" stroke-width="2" stroke-dasharray="5 5" vector-effect="non-scaling-stroke" />
                        <path v-for="d in lines.temperature" :key="d" :d="d" fill="none" class="stroke-line" stroke-width="3" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
                    </svg>
                </div>
                <div class="flex flex-wrap gap-x-[2.5rem] gap-y-[0.5rem] body-text-1">
                    <p><strong>{{ ran }}</strong></p>
                    <p v-if="lines.target.length">{{ t.climate.dashed }}</p>
                </div>
            </template>
            <p v-else class="grid place-items-center h-[8rem] bg-fog rounded-plate body-text-1">{{ t.noReadings }}</p>
        </div>
    </section>
</template>

<script setup>
import { computed } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { formatDuration } from '@/utils/readings.js';
import { t } from '@/utils/language.js';
import { plot } from '@/utils/plot.js';

const LINES = ['temperature', 'heat_to', 'cool_to'];

const props = defineProps({ device: { type: Object, required: true } });

const sensors = useSensorStore();
const now = computed(() => sensors.isLive(props.device) ? props.device.values : null);
const history = computed(() => sensors.histories[props.device.id]);

const convert = (value) => sensors.convert('temperature', value);
const degrees = (value) => value == null ? t.value.climate.noReading : `${Math.round(convert(value))}°`;

const activity = computed(() => now.value.heating ? t.value.climate.heating : now.value.cooling ? t.value.climate.cooling : t.value.climate.idle);
const look = computed(() => {
    if (now.value?.heating) return 'bg-heating text-on-heating';
    return now.value?.cooling ? 'bg-steel text-on-steel' : 'bg-fog text-ink';
});

const target = computed(() => {
    const { heat_to: heatTo, cool_to: coolTo } = now.value;
    if (heatTo != null && coolTo != null && heatTo !== coolTo) return t.value.climate.both(degrees(heatTo), degrees(coolTo));
    const only = heatTo ?? coolTo;
    return only == null ? t.value.climate.noTarget : t.value.climate.set(degrees(only));
});
const details = computed(() => {
    const { mode } = props.device.text ?? {};
    const { humidity } = now.value;
    return [mode && t.value.climate.mode(t.value.climate.modes[mode] ?? mode), humidity != null && t.value.climate.humidity(Math.round(humidity))].filter(Boolean).join('. ');
});

const extent = computed(() => (history.value?.points ?? [])
    .flatMap((point) => LINES.map((key) => point[key]))
    .filter((value) => value != null)
    .map(convert));
const lines = computed(() => {
    const { points, start, end, step } = history.value;
    const draw = (metric) => plot({ points, start, end, step, metric, height: 120, convert, extent: extent.value }).segments.map(({ line }) => line);
    // In single target mode both targets are the same line
    return { temperature: draw('temperature'), target: [...new Set([...draw('heat_to'), ...draw('cool_to')])] };
});

const ran = computed(() => {
    const { heating, cooling } = history.value.runTime;
    const { climate } = t.value;
    if (heating && cooling) return climate.heatedAndCooled(formatDuration(heating), formatDuration(cooling));
    if (heating) return climate.heated(formatDuration(heating));
    return cooling ? climate.cooled(formatDuration(cooling)) : climate.noRun;
});
const summary = computed(() => {
    const temperatures = history.value.points.filter((p) => p.temperature != null).map((p) => convert(p.temperature));
    if (!temperatures.length) return t.value.climate.targetOnly;
    return t.value.climate.summary(Math.round(Math.min(...temperatures)), Math.round(Math.max(...temperatures)), t.value.ranges[sensors.range].during);
});
</script>
