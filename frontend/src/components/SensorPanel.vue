<template>
    <section class="container" aria-label="Readings">
        <ul class="grid grid-cols-2 lg:grid-cols-4 gap-[1rem] lg:gap-[1.5rem]">
            <li class="card card-lead col-span-2 lg:row-span-2">
                <h3 class="card-label">Temperature</h3>
                <p class="text-[6rem] lg:text-[9rem] card-value">
                    {{ sensors.temperature }}<span class="text-[2rem] lg:text-[3rem] align-super font-medium">{{ sensors.temperatureUnit }}</span>
                </p>
            </li>
            <li v-for="card in cards" :key="card.key" class="card" :class="card.class">
                <h3 class="card-label">{{ card.label }}</h3>
                <p class="text-[2.5rem] lg:text-[3rem] card-value">
                    {{ sensors.reading(card.key) }}<span class="card-unit">{{ card.unit }}</span>
                </p>
            </li>
        </ul>
    </section>
</template>

<script setup>
import { useSensorStore } from '@/stores/sensors';

const sensors = useSensorStore();

const cards = [
    { key: 'humidity', label: 'Humidity', unit: '%' },
    { key: 'co2', label: 'CO₂', unit: 'ppm' },
    { key: 'pm25', label: 'PM2.5', unit: 'µg/m³' },
    { key: 'pm10', label: 'PM10', unit: 'µg/m³' },
    { key: 'battery', label: 'Battery', unit: '%', class: 'col-span-2 lg:col-span-4' },
];
</script>
