<template>
    <footer class="py-[1.5rem]">
        <div class="container flex flex-wrap justify-between gap-x-[2rem] gap-y-[0.5rem] text-[0.875rem]">
            <p>&copy;{{ year }} <a href="https://www.rayluna.dev/" target="_blank" class="underline">rayluna.dev</a></p>
            <p v-if="sensors.weather">{{ t.page.weatherBy }} <a href="https://open-meteo.com/" target="_blank" class="underline">Open-Meteo</a></p>
        </div>
    </footer>
</template>

<script setup>
import { useSensorStore } from '@/stores/sensors';
import { t } from '@/utils/language.js';

const sensors = useSensorStore();
const year = new Date().getFullYear();
</script>
