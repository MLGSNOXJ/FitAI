<template>
  <div class="app">
    <h1>🏋️ FitAI Tracker</h1>
    <p>Frontend: Vue 3 + TypeScript + Vite</p>
    <button @click="checkBackend">Проверить бэкенд</button>
    <p v-if="response">{{ response }}</p>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const response = ref('')

async function checkBackend() {
  try {
    const res = await fetch('http://localhost:8080/api/health')
    const data = await res.json()
    response.value = `✅ Бэкенд ответил: ${JSON.stringify(data)}`
  } catch (e) {
    response.value = '❌ Ошибка подключения к бэкенду'
  }
}
</script>

<style scoped>
.app { text-align: center; margin-top: 40px; font-family: sans-serif; }
button { padding: 10px 20px; margin-top: 10px; cursor: pointer; }
</style>