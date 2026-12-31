import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { defineStore } from 'pinia';
import { readLocalStorage, setLocalStorage } from '@/utils/localStorage.js';

// The first one is the default, and index.html names it too. The colors are in
// assets/css/theme.css, and the names in utils/texts.js.
export const THEMES = ['gentle', 'blocks', 'futuristic'];

export const MODES = ['auto', 'light', 'dark'];

// index.html applies the saved choice before the page draws. This keeps it in step after that.
export const useThemeStore = defineStore('theme', () => {
    const saved = (key, list) => {
        const value = readLocalStorage(key);
        return list.includes(value) ? value : list[0];
    };
    const theme = ref(saved('theme', THEMES));
    const mode = ref(saved('mode', MODES));

    const apply = () => {
        document.documentElement.dataset.theme = theme.value;
        document.documentElement.dataset.mode = mode.value;
        // The browser's own bar has the color of the page
        const color = getComputedStyle(document.body).backgroundColor;
        document.querySelectorAll('meta[name="theme-color"]').forEach((meta) => { meta.content = color; });
    };

    const choose = (key, state) => computed({
        get: () => state.value,
        set: (value) => {
            state.value = value;
            setLocalStorage(key, value);
        },
    });

    watch([theme, mode], apply);

    const device = matchMedia('(prefers-color-scheme: dark)');
    onMounted(() => {
        apply();
        device.addEventListener('change', apply);
    });
    onUnmounted(() => device.removeEventListener('change', apply));

    return { theme: choose('theme', theme), mode: choose('mode', mode) };
});
