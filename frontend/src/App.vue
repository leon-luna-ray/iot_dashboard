<template>
  <div class="flex flex-col min-h-screen">
    <Header />
    <main class="flex-1 flex flex-col">
      <HomeView />
    </main>
    <Footer />
  </div>
</template>

<script setup>
import Header from '@/components/Header.vue'
import Footer from '@/components/Footer.vue'
import HomeView from '@/views/HomeView.vue'
</script>
