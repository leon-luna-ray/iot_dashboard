<template>
    <svg viewBox="0 0 48 48" fill="none" stroke="currentColor" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path :d="ICONS[name]" />
    </svg>
</template>

<script setup>
defineProps({ name: { type: String, required: true } });

const CLOUD = 'M14 31a9 9 0 0 1 0-18 12 12 0 0 1 23 3 7.5 7.5 0 0 1-1 15z';
const ICONS = {
    sun: 'M24 15a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM24 4v4M24 40v4M4 24h4M40 24h4M10 10l3 3M35 35l3 3M38 10l-3 3M13 35l-3 3',
    moon: 'M40 28A17 17 0 1 1 20 8a13 13 0 0 0 20 20z',
    cloud: 'M14 37a9 9 0 0 1 0-18 12 12 0 0 1 23 3 7.5 7.5 0 0 1-1 15z',
    fog: `${CLOUD}M12 37h24M17 43h14`,
    rain: `${CLOUD}M16 37l-2 5M25 37l-2 5M34 37l-2 5`,
    snow: `${CLOUD}M15 39h.01M24 39h.01M33 39h.01M19.5 44h.01M28.5 44h.01`,
    storm: `${CLOUD}M25 34l-4 6h6l-4 6`,
};
</script>
