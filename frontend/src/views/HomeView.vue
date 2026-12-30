<template>
    <div class="flex flex-col gap-y-[1.5rem] pt-[1rem]">
        <div class="container flex flex-wrap items-baseline justify-between gap-x-[1rem]">
            <h2 class="h3">Sensor Data</h2>
            <p class="text-muted">{{ sensors.timestamp ? `Updated at ${sensors.timestamp}` : 'No data yet' }}</p>
        </div>
        <SensorPanel />
    </div>
</template>

<script setup>
import SensorPanel from '@/components/SensorPanel.vue';
import { useSensorStore } from '@/stores/sensors';

const sensors = useSensorStore();
</script>
