<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { Activity, LayoutDashboard, FileText, Settings, Database } from 'lucide-vue-next'

const alive = ref(false)
const basePath = '/__cache__' // Should ideally be dynamic or relative

const checkStatus = async () => {
  try {
    const res = await fetch(`${basePath}/ping`)
    alive.value = res.ok
  } catch (e) {
    alive.value = false
  }
}

let interval
onMounted(() => {
  checkStatus()
  interval = setInterval(checkStatus, 10000)
})

onUnmounted(() => {
  clearInterval(interval)
})
</script>

<template>
  <div class="min-h-screen bg-gray-50 dark:bg-gray-900 text-gray-900 dark:text-gray-100">
    <nav class="bg-white dark:bg-gray-800 border-b border-gray-200 dark:border-gray-700">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex justify-between h-16">
          <div class="flex">
            <div class="flex-shrink-0 flex items-center">
              <Database class="h-8 w-8 text-blue-600 mr-2" />
              <span class="text-xl font-bold">UniProxy</span>
            </div>
            <div class="hidden sm:-my-px sm:ml-10 sm:flex sm:space-x-8">
              <router-link to="/" class="inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium" :class="[$route.path === '/' ? 'border-blue-500 text-gray-900 dark:text-white' : 'border-transparent text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300']">
                <LayoutDashboard class="w-4 h-4 mr-1" />
                Dashboard
              </router-link>
              <router-link to="/files" class="inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium" :class="[$route.path === '/files' ? 'border-blue-500 text-gray-900 dark:text-white' : 'border-transparent text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300']">
                <FileText class="w-4 h-4 mr-1" />
                Cache Files
              </router-link>
              <router-link to="/config" class="inline-flex items-center px-1 pt-1 border-b-2 text-sm font-medium" :class="[$route.path === '/config' ? 'border-blue-500 text-gray-900 dark:text-white' : 'border-transparent text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300']">
                <Settings class="w-4 h-4 mr-1" />
                Config
              </router-link>
            </div>
          </div>
          <div class="flex items-center space-x-4">
            <div class="flex items-center space-x-2">
              <div :class="[alive ? 'bg-green-500' : 'bg-red-500']" class="h-2.5 w-2.5 rounded-full"></div>
              <span class="text-sm font-medium">{{ alive ? 'Online' : 'Offline' }}</span>
            </div>
          </div>
        </div>
      </div>
    </nav>

    <main class="max-w-7xl mx-auto py-6 sm:px-6 lg:px-8">
      <router-view></router-view>
    </main>
  </div>
</template>

<style>
/* Reset style.css centered content */
body {
  display: block;
}
</style>
