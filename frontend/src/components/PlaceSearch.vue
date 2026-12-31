<template>
    <div>
        <div v-if="sensors.place && !editing" class="flex items-center justify-between gap-x-[1rem]">
            <div class="min-w-0">
                <p>{{ t.menu.place }}</p>
                <p class="font-semibold">{{ sensors.place.name }}</p>
            </div>
            <button ref="changeButton" type="button" class="tab" @click="edit">{{ t.place.change }}<span class="sr-only">{{ t.place.changeEnd }}</span></button>
        </div>

        <form v-else class="flex flex-col gap-y-[0.5rem]" @submit.prevent="search" @keydown.esc="escape">
            <label for="place">{{ t.menu.place }}</label>
            <div class="flex gap-x-seam">
                <input id="place" ref="input" v-model.trim="query" type="search" autocomplete="off" required minlength="2" :placeholder="t.place.label" class="field flex-1 min-w-0 placeholder:text-muted" />
                <button class="tab bg-accent text-on-accent" :disabled="searching">{{ t.place.search }}</button>
            </div>
            <p role="status" :class="{ 'sr-only': !message }">{{ message && t.place[message] }}</p>
            <ul v-if="results.length" class="flex flex-col gap-y-[0.25rem]">
                <li v-for="result in results" :key="result.id">
                    <button type="button" class="tab w-full text-left" @click="choose(result)">{{ result.name }}<span v-if="result.detail" class="font-normal">, {{ result.detail }}</span></button>
                </li>
            </ul>
            <div v-if="sensors.place" class="flex gap-x-[1rem]">
                <button type="button" class="underline cursor-pointer min-h-[2.75rem]" @click="close">{{ t.place.cancel }}</button>
                <button type="button" class="underline cursor-pointer min-h-[2.75rem]" @click="remove">{{ t.place.remove }}</button>
            </div>
        </form>
    </div>
</template>

<script setup>
import { nextTick, ref } from 'vue';
import { useSensorStore } from '@/stores/sensors';
import { t } from '@/utils/language.js';
import { searchPlaces } from '@/utils/weather.js';

const sensors = useSensorStore();

const editing = ref(false);
const searching = ref(false);
const query = ref('');
// A key of the place texts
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
// Closes only the search. Without a location there is nothing to go back to, so the menu closes.
const escape = (event) => {
    if (!sensors.place) return;
    event.stopPropagation();
    close();
};
const search = async () => {
    searching.value = true;
    message.value = 'searching';
    results.value = [];
    try {
        results.value = await searchPlaces(query.value);
        message.value = results.value.length ? 'choose' : 'nothing';
    } catch {
        message.value = 'failed';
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

defineExpose({ focus: () => input.value?.focus() });
</script>
