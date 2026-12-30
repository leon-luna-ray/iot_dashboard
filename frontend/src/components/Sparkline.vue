<template>
    <svg viewBox="0 0 1000 100" preserveAspectRatio="none" class="block w-full overflow-visible" aria-hidden="true">
        <path v-for="d in lines" :key="d" :d="d" fill="none" stroke="currentColor" :stroke-width="width" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
    </svg>
</template>

<script setup>
import { computed } from 'vue';
import { plot } from '@/utils/plot.js';

const props = defineProps({
    points: { type: Array, required: true },
    metric: { type: String, required: true },
    start: { type: Number, required: true },
    end: { type: Number, required: true },
    step: { type: Number, required: true },
    width: { type: Number, default: 3 },
});

const lines = computed(() => plot({ ...props, height: 100 }).segments.map(({ line }) => line));
</script>
