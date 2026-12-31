<template>
    <section class="flex items-center gap-x-[0.75rem] min-w-0" :aria-label="t.weather.outside">
        <button v-if="!sensors.place" type="button" class="underline cursor-pointer min-h-[2.75rem]" @click="$emit('add')">{{ t.place.add }}</button>
        <template v-else-if="sensors.weather">
            <p class="figure">{{ outside }}°</p>
            <WeatherIcon :name="sky.icon" class="flex-none size-[1.5rem] lg:size-[2rem]" />
            <div class="min-w-0 leading-snug">
                <p>{{ t.weather.inPlace(sky.label, sensors.place.name) }}. {{ t.weather.highLow(sensors.show('temperature', sensors.weather.high), sensors.show('temperature', sensors.weather.low)) }}</p>
                <p class="text-muted">{{ comparison }}</p>
            </div>
        </template>
        <p v-else>{{ sensors.weatherFailed ? t.weather.failed : t.weather.loading }}</p>
    </section>
</template>

<script setup>
import { computed } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { t } from '@/utils/language.js';
import { describeWeather } from '@/utils/readings.js';
import WeatherIcon from '@/components/WeatherIcon.vue';

defineEmits(['add']);

const sensors = useSensorStore();

const outside = computed(() => sensors.show('temperature', sensors.weather.temperature));
const sky = computed(() => describeWeather(sensors.weather.code, sensors.weather.isDay));
const comparison = computed(() => {
    const { weather } = t.value;
    const air = sensors.weather.aqi == null ? '' : weather.airQuality(Math.round(sensors.weather.aqi));
    if (!sensors.isOnline || sensors.reading.temperature == null) return air;
    const gap = outside.value - sensors.show('temperature', sensors.reading.temperature);
    const text = gap === 0 ? weather.same : gap < 0 ? weather.colder(-gap) : weather.warmer(gap);
    return air ? `${text}. ${air}` : text;
});
</script>
