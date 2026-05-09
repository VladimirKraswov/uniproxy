<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { HardDrive, Files, Package, Clock, Activity } from 'lucide-vue-next'

const stats = ref({
  file_count: 0,
  total_size: 0,
  cache_dir: '',
  uptime_sec: 0,
})

const disk = ref({
  total: 0,
  used: 0,
  free: 0,
})

const basePath = '/__cache__'

const fetchStats = async () => {
  try {
    const res = await fetch(`${basePath}/api/stats`)
    stats.value = await res.json()
  } catch (e) {}
}

const fetchDisk = async () => {
  try {
    const res = await fetch(`${basePath}/api/disks`)
    disk.value = await res.json()
  } catch (e) {}
}

const formatSize = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatUptime = (sec) => {
  const d = Math.floor(sec / 86400)
  const h = Math.floor((sec % 86400) / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = sec % 60
  return `${d}d ${h}h ${m}m ${s}s`
}

let interval
onMounted(() => {
  fetchStats()
  fetchDisk()
  interval = setInterval(() => {
    fetchStats()
    fetchDisk()
  }, 5000)
})

onUnmounted(() => {
  clearInterval(interval)
})
</script>

<template>
  <div class="space-y-6">
    <h1 class="text-2xl font-bold">Dashboard</h1>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
      <!-- File Count -->
      <div class="bg-white dark:bg-gray-800 p-6 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 flex items-center">
        <div class="p-3 bg-blue-100 dark:bg-blue-900 rounded-full mr-4">
          <Files class="h-6 w-6 text-blue-600 dark:text-blue-300" />
        </div>
        <div>
          <p class="text-sm text-gray-500 dark:text-gray-400">File Count</p>
          <p class="text-2xl font-bold">{{ stats.file_count }}</p>
        </div>
      </div>

      <!-- Total Size -->
      <div class="bg-white dark:bg-gray-800 p-6 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 flex items-center">
        <div class="p-3 bg-purple-100 dark:bg-purple-900 rounded-full mr-4">
          <Package class="h-6 w-6 text-purple-600 dark:text-purple-300" />
        </div>
        <div>
          <p class="text-sm text-gray-500 dark:text-gray-400">Total Cache Size</p>
          <p class="text-2xl font-bold">{{ formatSize(stats.total_size) }}</p>
        </div>
      </div>

      <!-- Disk Usage -->
      <div class="bg-white dark:bg-gray-800 p-6 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 flex items-center">
        <div class="p-3 bg-orange-100 dark:bg-orange-900 rounded-full mr-4">
          <HardDrive class="h-6 w-6 text-orange-600 dark:text-orange-300" />
        </div>
        <div>
          <p class="text-sm text-gray-500 dark:text-gray-400">Disk Free</p>
          <p class="text-2xl font-bold">{{ formatSize(disk.free) }}</p>
        </div>
      </div>

      <!-- Uptime -->
      <div class="bg-white dark:bg-gray-800 p-6 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 flex items-center">
        <div class="p-3 bg-green-100 dark:bg-green-900 rounded-full mr-4">
          <Clock class="h-6 w-6 text-green-600 dark:text-green-300" />
        </div>
        <div>
          <p class="text-sm text-gray-500 dark:text-gray-400">Uptime</p>
          <p class="text-xl font-bold">{{ formatUptime(stats.uptime_sec) }}</p>
        </div>
      </div>
    </div>

    <div class="bg-white dark:bg-gray-800 p-6 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700">
      <h2 class="text-lg font-semibold mb-4">Storage Information</h2>
      <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
        <div>
          <p class="text-sm text-gray-500 dark:text-gray-400 mb-1">Cache Directory</p>
          <p class="font-mono text-sm bg-gray-100 dark:bg-gray-900 p-2 rounded">{{ stats.cache_dir }}</p>
        </div>
        <div v-if="disk.total">
           <p class="text-sm text-gray-500 dark:text-gray-400 mb-1">Disk Allocation</p>
           <div class="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-4 mb-2">
             <div class="bg-blue-600 h-4 rounded-full" :style="{ width: (disk.used / disk.total * 100) + '%' }"></div>
           </div>
           <p class="text-xs text-gray-500 flex justify-between">
             <span>Used: {{ formatSize(disk.used) }}</span>
             <span>Total: {{ formatSize(disk.total) }}</span>
           </p>
        </div>
      </div>
    </div>
  </div>
</template>
