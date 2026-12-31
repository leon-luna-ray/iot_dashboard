<template>
    <div ref="box" @keydown.esc="close">
        <button
            ref="button" type="button" class="grid place-items-center size-[2.75rem] bg-fog rounded-control cursor-pointer"
            :aria-expanded="open" aria-controls="settings" :aria-label="t.menu.name" @click="open = !open"
        >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.25" stroke-linecap="round" class="size-[1.5rem]" aria-hidden="true">
                <path :d="open ? 'M6 6l12 12M18 6L6 18' : 'M4 7h16M4 12h16M4 17h16'" />
            </svg>
        </button>

        <!-- Placed against the header, so it is as wide as the page on a phone -->
        <div
            v-if="open" id="settings"
            class="absolute z-10 top-[3.875rem] inset-x-[clamp(1rem,4vw,2rem)] sm:left-auto sm:w-[22rem] max-h-[max(20rem,calc(100dvh-9rem))] overflow-y-auto flex flex-col gap-y-[1rem] p-[1.25rem] bg-page text-ink border border-muted rounded-plate shadow-xl"
        >
            <div role="group" aria-labelledby="language-label">
                <p id="language-label">{{ t.menu.language }}</p>
                <div class="flex gap-x-[0.375rem]">
                    <button v-for="item in LANGUAGES" :key="item.key" type="button" class="tab flex-1" :lang="item.key" :aria-pressed="language === item.key" @click="setLanguage(item.key)">{{ item.label }}</button>
                </div>
            </div>
            <div role="group" aria-labelledby="unit-label">
                <p id="unit-label">{{ t.menu.unit }}</p>
                <div class="flex gap-x-[0.375rem]">
                    <button type="button" class="tab flex-1" :aria-pressed="sensors.isImperial" @click="sensors.setUnits('imperial')">°F</button>
                    <button type="button" class="tab flex-1" :aria-pressed="!sensors.isImperial" @click="sensors.setUnits('metric')">°C</button>
                </div>
            </div>
            <div v-if="sensors.airDevices.length > 1">
                <label for="device" class="block">{{ t.menu.device }}</label>
                <select id="device" :value="sensors.mainId" class="field w-full" @change="sensors.setDevice($event.target.value)">
                    <option v-for="device in sensors.airDevices" :key="device.id" :value="device.id">{{ device.name }}</option>
                </select>
            </div>
            <PlaceSearch ref="place" />
            <div>
                <label for="theme" class="block">{{ t.menu.theme }}</label>
                <select id="theme" v-model="look.theme" class="field w-full">
                    <option v-for="key in THEMES" :key="key" :value="key">{{ t.themes[key] }}</option>
                </select>
            </div>
            <div>
                <label for="mode" class="block">{{ t.menu.mode }}</label>
                <select id="mode" v-model="look.mode" class="field w-full">
                    <option v-for="key in MODES" :key="key" :value="key">{{ t.modes[key] }}</option>
                </select>
            </div>
        </div>
    </div>
</template>

<script setup>
import { nextTick, onMounted, onUnmounted, ref } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { MODES, THEMES, useThemeStore } from '@/stores/theme';
import { LANGUAGES, language, setLanguage, t } from '@/utils/language.js';
import PlaceSearch from '@/components/PlaceSearch.vue';

const sensors = useSensorStore();
const look = useThemeStore();

const open = ref(false);
const box = ref(null);
const button = ref(null);
const place = ref(null);

const close = () => {
    if (!open.value) return;
    open.value = false;
    button.value.focus();
};
const openPlace = async () => {
    open.value = true;
    await nextTick();
    place.value.focus();
};
defineExpose({ openPlace });

const outside = ({ target }) => {
    if (open.value && !box.value.contains(target)) open.value = false;
};
onMounted(() => {
    document.addEventListener('pointerdown', outside);
    document.addEventListener('focusin', outside);
});
onUnmounted(() => {
    document.removeEventListener('pointerdown', outside);
    document.removeEventListener('focusin', outside);
});
</script>
