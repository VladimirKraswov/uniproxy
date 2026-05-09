<script setup>
import { ref, onMounted } from 'vue'

const config = ref(null)
const basePath = '/__cache__'

onMounted(async () => {
  try {
    const res = await fetch(`${basePath}/api/config`)
    config.value = await res.json()
  } catch (e) {}
})
</script>

<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-bold">Configuration</h1>

    <div v-if="config" class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden">
      <div class="p-4 bg-gray-50 dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
        <h2 class="text-lg font-semibold">Current Settings</h2>
      </div>
      <div class="p-6">
        <pre class="bg-gray-900 text-green-400 p-4 rounded-lg overflow-x-auto text-sm leading-relaxed"><code>{{ JSON.stringify(config, null, 2) }}</code></pre>
      </div>
    </div>

    <div v-else class="flex justify-center py-12 text-gray-500">
      Loading configuration...
    </div>
  </div>
</template>
