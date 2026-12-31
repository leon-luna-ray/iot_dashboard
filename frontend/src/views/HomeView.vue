<template>
    <SensorPanel v-if="sensors.mainId" />
    <ClimatePanel v-for="device in sensors.climateDevices" :key="device.id" :device="device" />
    <ExtraPanel v-if="sensors.extras.length" />
    <template v-if="sensors.mainId">
        <HistoryChart />
        <SpikeLog v-if="sensors.metrics.includes('pm25') || sensors.metrics.includes('co2')" />
        <MonthGrid />
    </template>
    <section v-if="sensors.loaded && !sensors.failed && !sensors.devices.length" class="container py-[2rem]">
        <h2 class="h3">{{ t.page.noSensors }}</h2>
        <p class="body-text-1">{{ t.page.noSensorsHelp }}</p>
    </section>
</template>

<script setup>
import { useSensorStore } from '@/stores/sensors';
import { t } from '@/utils/language.js';
import SensorPanel from '@/components/SensorPanel.vue';
import ClimatePanel from '@/components/ClimatePanel.vue';
import ExtraPanel from '@/components/ExtraPanel.vue';
import HistoryChart from '@/components/HistoryChart.vue';
import SpikeLog from '@/components/SpikeLog.vue';
import MonthGrid from '@/components/MonthGrid.vue';

const sensors = useSensorStore();
</script>
