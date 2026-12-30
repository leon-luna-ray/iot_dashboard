<template>
    <header class="container">
        <div class="flex flex-wrap justify-between items-center gap-[1rem] py-[1.5rem]">
            <h1 class="h5">IoT Dashboard</h1>
            <div class="flex items-center gap-x-[0.75rem]">
                <p class="status" role="status">
                    <span class="size-[0.5rem] rounded-full" :class="sensors.isOnline ? 'bg-green-600 dark:bg-green-400' : 'bg-stone-400'"></span>
                    {{ sensors.isOnline ? 'Live' : 'Sensor offline' }}
                </p>
                <button class="btn" :aria-label="`Switch to ${isImperial ? 'Celsius' : 'Fahrenheit'}`" @click="sensors.toggleUnits">
                    <span class="btn-option" :class="{ 'is-active': isImperial }">°F</span>
                    <span class="btn-option" :class="{ 'is-active': !isImperial }">°C</span>
                </button>
            </div>
        </div>
    </header>
</template>

<script setup>
import { computed } from 'vue';
import { useSensorStore } from '@/stores/sensors';

const sensors = useSensorStore();
const isImperial = computed(() => sensors.units === 'imperial');
</script>
