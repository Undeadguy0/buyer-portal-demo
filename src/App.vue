<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Database, RefreshCw, Server } from 'lucide-vue-next'
import TrainingBanner from './components/TrainingBanner.vue'
import DemoScenarioBar from './components/DemoScenarioBar.vue'
import OrderHeader from './components/OrderHeader.vue'
import StatusPipeline from './components/StatusPipeline.vue'
import OrderSummaryCard from './components/OrderSummaryCard.vue'
import PayerCard from './components/PayerCard.vue'
import OrderItemsSection from './components/OrderItemsSection.vue'
import type { DemoScenarioId, OrderViewModel } from './types/order'
import { getScenarioViewModel } from './utils/scenarios'
import { fetchLiveOrder, isLiveApiEnabled } from './utils/api'

const activeScenario = ref<DemoScenarioId>('partial')
const apiEnabled = isLiveApiEnabled()
const dataSource = ref<'static' | 'live'>('static')
const liveOrder = ref<OrderViewModel | null>(null)
const liveLoading = ref(false)
const liveAvailable = ref(false)

async function refreshLiveOrder() {
  if (!apiEnabled) return
  liveLoading.value = true
  try {
    liveOrder.value = await fetchLiveOrder()
    liveAvailable.value = true
    dataSource.value = 'live'
  } catch {
    liveAvailable.value = false
    dataSource.value = 'static'
  } finally {
    liveLoading.value = false
  }
}

onMounted(() => {
  if (apiEnabled) {
    void refreshLiveOrder()
  }
})

const order = computed<OrderViewModel>(() => {
  if (dataSource.value === 'live' && liveOrder.value) {
    return liveOrder.value
  }
  return getScenarioViewModel(activeScenario.value)
})
</script>

<template>
  <div class="min-h-screen bg-slate-50 text-slate-900">
    <TrainingBanner />

    <main class="mx-auto max-w-7xl space-y-5 px-4 py-6 sm:px-6 lg:px-8 lg:py-8">
      <!-- Live Go API source toggle (only shown when backend API is configured & reachable) -->
      <div
        v-if="liveAvailable"
        class="flex flex-col gap-2.5 rounded-2xl border border-emerald-200 bg-emerald-50/70 px-4 py-3 text-xs sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="flex items-center gap-2 text-emerald-950">
          <Server class="h-4 w-4 shrink-0 text-emerald-600" aria-hidden="true" />
          <span>
            <span class="font-semibold">Источник данных:</span>
            {{
              dataSource === 'live'
                ? 'Go API (живой сервер · SQLite + Typst PDF)'
                : 'Статические демо-сценарии'
            }}
          </span>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <div class="inline-flex rounded-xl border border-emerald-200 bg-white p-0.5">
            <button
              type="button"
              class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-medium transition-colors"
              :class="
                dataSource === 'live'
                  ? 'bg-emerald-600 text-white'
                  : 'text-slate-600 hover:text-slate-900'
              "
              @click="dataSource = 'live'"
            >
              <Server class="h-3.5 w-3.5" aria-hidden="true" />
              <span>Go API</span>
            </button>
            <button
              type="button"
              class="inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs font-medium transition-colors"
              :class="
                dataSource === 'static'
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:text-slate-900'
              "
              @click="dataSource = 'static'"
            >
              <Database class="h-3.5 w-3.5" aria-hidden="true" />
              <span>Демо-сценарии</span>
            </button>
          </div>

          <button
            v-if="dataSource === 'live'"
            type="button"
            :disabled="liveLoading"
            class="inline-flex items-center gap-1.5 rounded-xl border border-emerald-200 bg-white px-3 py-1.5 text-xs font-medium text-emerald-800 transition-colors hover:bg-emerald-100/60 disabled:opacity-60"
            @click="refreshLiveOrder"
          >
            <RefreshCw class="h-3.5 w-3.5" :class="liveLoading ? 'animate-spin' : ''" aria-hidden="true" />
            <span>Обновить</span>
          </button>
        </div>
      </div>

      <!-- Interactive demo state switcher (shown in static mode) -->
      <DemoScenarioBar
        v-if="dataSource === 'static'"
        v-model="activeScenario"
        :hint="order.scenarioHint"
      />

      <!-- Order number, badges, progress & primary invoice download -->
      <OrderHeader :order="order" />

      <!-- Two-axis status (Processing vs Payment) + Next action -->
      <StatusPipeline :order="order" />

      <!-- Financial summary & Payer requisites side-by-side -->
      <div class="grid grid-cols-1 gap-5 lg:grid-cols-12 lg:items-start">
        <div class="lg:col-span-7">
          <OrderSummaryCard :order="order" />
        </div>
        <div class="lg:col-span-5">
          <PayerCard :payer="order.payer" />
        </div>
      </div>

      <!-- Full-width line items table (desktop) / stacked cards (mobile) -->
      <OrderItemsSection
        :items="order.items"
        :matched-count="order.matchedCount"
        :pending-count="order.pendingCount"
      />
    </main>

    <footer class="mt-10 border-t border-slate-200 bg-white">
      <div
        class="mx-auto flex max-w-7xl flex-col gap-2 px-4 py-5 text-xs text-slate-500 sm:flex-row sm:items-center sm:justify-between sm:px-6 lg:px-8"
      >
        <p>
          Кабинет покупателя · Заявка № {{ order.number }} · Все реквизиты и счета учебные, не для
          реальных платежей.
        </p>
        <p class="text-slate-400">
          Vue 3 + TypeScript + Tailwind CSS · Go + SQLite + Typst PDF
        </p>
      </div>
    </footer>
  </div>
</template>
