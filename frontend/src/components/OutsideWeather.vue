<template>
    <section class="flex-1 basis-[20rem] min-w-0">
        <div class="flex flex-wrap items-baseline gap-x-[0.75rem]">
            <h2 class="label">{{ sensors.place ? `Outside in ${sensors.place.name}` : 'Outside' }}</h2>
            <button v-if="sensors.place && !editing" ref="changeButton" class="underline cursor-pointer min-h-[1.5rem]" @click="edit">Change<span class="sr-only"> location</span></button>
        </div>

        <form v-if="editing || !sensors.place" class="flex flex-col gap-y-[0.5rem] max-w-[26rem]" @submit.prevent="search" @keydown.esc="close">
            <label for="place">City or ZIP code for the weather</label>
            <div class="flex">
                <input id="place" ref="input" v-model.trim="query" type="search" autocomplete="off" required minlength="2" class="flex-1 min-w-0 min-h-[2.75rem] px-[0.75rem] text-[1rem] bg-page border border-muted" />
                <button class="tab bg-accent text-white" :disabled="searching">Search</button>
            </div>
            <p role="status" :class="{ 'sr-only': !message }">{{ message }}</p>
            <ul v-if="results.length" class="flex flex-col gap-y-[0.25rem]">
                <li v-for="result in results" :key="result.id">
                    <button type="button" class="tab w-full text-left" @click="choose(result)">{{ result.name }}<span v-if="result.detail" class="font-normal">, {{ result.detail }}</span></button>
                </li>
            </ul>
            <div v-if="sensors.place" class="flex gap-x-[1rem]">
                <button type="button" class="underline cursor-pointer min-h-[2.75rem]" @click="close">Cancel</button>
                <button type="button" class="underline cursor-pointer min-h-[2.75rem]" @click="remove">Remove location</button>
            </div>
        </form>

        <template v-else-if="sensors.weather">
            <div class="flex flex-wrap items-center gap-x-[1.25rem] gap-y-[0.5rem]">
                <p class="display">{{ outside }}°</p>
                <WeatherIcon :name="sky.icon" class="size-[4rem]" />
                <p class="body-text-1 leading-snug">
                    <span class="block font-semibold">{{ sky.label }}</span>
                    High {{ sensors.show('temperature', sensors.weather.high) }}°, low {{ sensors.show('temperature', sensors.weather.low) }}°
                </p>
            </div>
            <p class="body-text-1">{{ comparison }}</p>
        </template>
        <p v-else class="body-text-1">{{ sensors.weatherFailed ? 'Weather unavailable right now' : 'Loading weather' }}</p>
    </section>
</template>

<script setup>
import { computed, nextTick, ref } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { describeWeather } from '@/utils/readings.js';
import { searchPlaces } from '@/utils/weather.js';
import WeatherIcon from '@/components/WeatherIcon.vue';

const sensors = useSensorStore();

const editing = ref(false);
const searching = ref(false);
const query = ref('');
const message = ref('');
const results = ref([]);
const input = ref(null);
const changeButton = ref(null);

const reset = () => {
    editing.value = false;
    query.value = '';
    message.value = '';
    results.value = [];
};
const edit = async () => {
    editing.value = true;
    await nextTick();
    input.value.focus();
};
const close = async () => {
    reset();
    await nextTick();
    changeButton.value?.focus();
};
const search = async () => {
    searching.value = true;
    message.value = 'Searching';
    results.value = [];
    try {
        results.value = await searchPlaces(query.value);
        message.value = results.value.length ? 'Choose your location:' : 'Nothing found. Try the city name.';
    } catch {
        message.value = 'Search is not working right now. Try again later.';
    }
    searching.value = false;
};
const choose = ({ name, latitude, longitude }) => {
    sensors.setPlace({ name, latitude, longitude });
    close();
};
const remove = async () => {
    sensors.setPlace(null);
    reset();
    await nextTick();
    input.value?.focus();
};

const outside = computed(() => sensors.show('temperature', sensors.weather.temperature));
const sky = computed(() => describeWeather(sensors.weather.code, sensors.weather.isDay));
const comparison = computed(() => {
    const air = sensors.weather.aqi == null ? '' : `Air quality index ${Math.round(sensors.weather.aqi)}`;
    if (!sensors.isOnline || sensors.reading.temperature == null) return air;
    const gap = outside.value - sensors.show('temperature', sensors.reading.temperature);
    const text = gap === 0 ? 'Same as inside' : `${Math.abs(gap)}° ${gap < 0 ? 'colder' : 'warmer'} than inside`;
    return air ? `${text}. ${air}` : text;
});
</script>
