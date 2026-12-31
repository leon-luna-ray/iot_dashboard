import { computed, ref, watch } from 'vue';
import { readLocalStorage, setLocalStorage } from '@/utils/localStorage.js';
import { TEXTS } from '@/utils/texts.js';

// Each name is in its own language, so people can find theirs
export const LANGUAGES = [
    { key: 'en', label: 'English' },
    { key: 'es', label: 'Español' },
];

const DEFAULT_LOCALES = { en: 'en-US', es: 'es-US' };
const baseOf = (tag) => tag.toLowerCase().split('-')[0];

// Follows the device until someone picks a language. index.html does the same before the page draws.
const saved = readLocalStorage('language');
export const language = ref(TEXTS[saved] ? saved : baseOf(navigator.language) === 'es' ? 'es' : 'en');

export const setLanguage = (key) => {
    language.value = key;
    setLocalStorage('language', key);
};

export const t = computed(() => TEXTS[language.value]);

// For dates and numbers: the device's own region if it has the same language
export const locale = computed(() =>
    navigator.languages.find((tag) => tag.includes('-') && baseOf(tag) === language.value) ?? DEFAULT_LOCALES[language.value]);

watch(language, () => {
    document.documentElement.lang = language.value;
    document.title = t.value.page.title;
    document.querySelector('meta[name="description"]').content = t.value.page.description;
}, { immediate: true });
