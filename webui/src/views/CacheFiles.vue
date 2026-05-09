<script setup>
import { ref, onMounted, watch } from 'vue'
import { Search, Trash2, ArrowUpDown, Loader2 } from 'lucide-vue-next'

const files = ref([])
const loading = ref(true)
const search = ref('')
const sortField = ref('created_at')
const order = ref('desc')

const basePath = '/__cache__'

const fetchFiles = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams({
      search: search.value,
      sort: sortField.value,
      order: order.value
    })
    const res = await fetch(`${basePath}/api/files?${params}`)
    files.value = await res.json()
  } catch (e) {
  } finally {
    loading.value = false
  }
}

const deleteFile = async (hash) => {
  if (!confirm('Are you sure you want to delete this file from cache?')) return
  try {
    const res = await fetch(`${basePath}/api/files/${hash}`, { method: 'DELETE' })
    if (res.ok) fetchFiles()
  } catch (e) {}
}

const clearAll = async () => {
  if (!confirm('CRITICAL: Are you sure you want to CLEAR ALL CACHE?')) return
  try {
    const res = await fetch(`${basePath}/api/clear`, { method: 'POST' })
    if (res.ok) fetchFiles()
  } catch (e) {}
}

const toggleSort = (field) => {
  if (sortField.value === field) {
    order.value = order.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = field
    order.value = 'asc'
  }
}

const formatSize = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatDate = (dateStr) => {
  return new Date(dateStr).toLocaleString()
}

const getAge = (dateStr) => {
    const diff = new Date() - new Date(dateStr)
    const sec = Math.floor(diff / 1000)
    if (sec < 60) return `${sec}s`
    const min = Math.floor(sec / 60)
    if (min < 60) return `${min}m`
    const hr = Math.floor(min / 60)
    if (hr < 24) return `${hr}h`
    return `${Math.floor(hr / 24)}d`
}

watch([search, sortField, order], () => {
  fetchFiles()
})

onMounted(fetchFiles)
</script>

<template>
  <div class="space-y-6">
    <div class="flex justify-between items-center">
      <h1 class="text-2xl font-bold">Cache Files</h1>
      <button @click="clearAll" class="bg-red-600 hover:bg-red-700 text-white px-4 py-2 rounded-lg text-sm font-medium transition-colors">
        Clear All Cache
      </button>
    </div>

    <div class="bg-white dark:bg-gray-800 rounded-lg shadow-sm border border-gray-200 dark:border-gray-700 overflow-hidden">
      <div class="p-4 border-b border-gray-200 dark:border-gray-700 flex items-center">
        <div class="relative flex-1 max-w-md">
          <span class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-gray-400">
            <Search class="h-4 w-4" />
          </span>
          <input v-model.lazy="search" type="text" placeholder="Search by URL..." class="block w-full pl-10 pr-3 py-2 border border-gray-300 dark:border-gray-600 rounded-md leading-5 bg-white dark:bg-gray-900 placeholder-gray-500 focus:outline-none focus:ring-1 focus:ring-blue-500 sm:text-sm" />
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200 dark:divide-gray-700">
          <thead class="bg-gray-50 dark:bg-gray-900">
            <tr>
              <th @click="toggleSort('name')" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:text-blue-600">
                URL <ArrowUpDown class="inline h-3 w-3 ml-1" />
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                Status
              </th>
              <th @click="toggleSort('size')" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:text-blue-600">
                Size <ArrowUpDown class="inline h-3 w-3 ml-1" />
              </th>
              <th @click="toggleSort('created_at')" class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider cursor-pointer hover:text-blue-600">
                Age <ArrowUpDown class="inline h-3 w-3 ml-1" />
              </th>
              <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                Actions
              </th>
            </tr>
          </thead>
          <tbody class="bg-white dark:bg-gray-800 divide-y divide-gray-200 dark:divide-gray-700">
            <tr v-if="loading" class="text-center">
              <td colspan="5" class="px-6 py-10">
                <Loader2 class="h-8 w-8 animate-spin mx-auto text-blue-500" />
              </td>
            </tr>
            <tr v-else-if="files.length === 0" class="text-center text-gray-500">
              <td colspan="5" class="px-6 py-10">No files found in cache</td>
            </tr>
            <tr v-for="file in files" :key="file.hash" class="hover:bg-gray-50 dark:hover:bg-gray-700/50 transition-colors">
              <td class="px-6 py-4">
                <div class="text-sm font-medium text-gray-900 dark:text-white truncate max-w-xl" :title="file.url">
                  {{ file.url || 'Restored from disk (URL unknown)' }}
                </div>
                <div class="text-xs text-gray-500 font-mono">{{ file.hash }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full" :class="[file.status_code === 200 ? 'bg-green-100 text-green-800' : 'bg-yellow-100 text-yellow-800']">
                  {{ file.status_code || '???' }}
                </span>
                <div class="text-xs text-gray-400 mt-1">{{ file.content_type }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400">
                {{ formatSize(file.size) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500 dark:text-gray-400" :title="formatDate(file.created_at)">
                {{ getAge(file.created_at) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-right text-sm font-medium">
                <button @click="deleteFile(file.hash)" class="text-red-600 hover:text-red-900 dark:text-red-400 dark:hover:text-red-300">
                  <Trash2 class="h-5 w-5" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>
