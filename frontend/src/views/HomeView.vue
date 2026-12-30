<template>
    <SensorPanel />
    <ThermostatPanel />
    <HistoryChart />
    <SpikeLog />
    <MonthGrid />
</template>

<script setup>
import SensorPanel from '@/components/SensorPanel.vue';
import ThermostatPanel from '@/components/ThermostatPanel.vue';
import HistoryChart from '@/components/HistoryChart.vue';
import SpikeLog from '@/components/SpikeLog.vue';
import MonthGrid from '@/components/MonthGrid.vue';
</script>
