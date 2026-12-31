<template>
  <div class="flex flex-col min-h-screen">
    <p v-if="isDemo" class="px-[1rem] py-[0.5rem] bg-lead text-on-lead text-center font-semibold">
      {{ t.page.demo }} <a href="https://github.com/leon-luna-ray/iot_dashboard" target="_blank" class="underline">{{ t.page.demoLink }}</a>
    </p>
    <Header />
    <main class="flex-1 flex flex-col">
      <HomeView />
    </main>
    <Footer />
  </div>
</template>

<script setup>
import { t } from '@/utils/language.js'
import Header from '@/components/Header.vue'
import Footer from '@/components/Footer.vue'
import HomeView from '@/views/HomeView.vue'

const isDemo = Boolean(import.meta.env.VITE_DEMO)
</script>
