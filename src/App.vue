<script setup lang="ts">
import { computed, ref } from 'vue'
import TrainingBanner from './components/TrainingBanner.vue'
import DemoScenarioBar from './components/DemoScenarioBar.vue'
import OrderHeader from './components/OrderHeader.vue'
import StatusPipeline from './components/StatusPipeline.vue'
import OrderSummaryCard from './components/OrderSummaryCard.vue'
import PayerCard from './components/PayerCard.vue'
import OrderItemsSection from './components/OrderItemsSection.vue'
import type { DemoScenarioId } from './types/order'
import { getScenarioViewModel } from './utils/scenarios'

const activeScenario = ref<DemoScenarioId>('partial')
const order = computed(() => getScenarioViewModel(activeScenario.value))
</script>

<template>
  <div class="min-h-screen bg-slate-50 text-slate-900">
    <TrainingBanner />

    <main class="mx-auto max-w-7xl space-y-5 px-4 py-6 sm:px-6 lg:px-8 lg:py-8">
      <!-- Interactive demo state switcher -->
      <DemoScenarioBar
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
          Vue 3 + TypeScript + Tailwind CSS · PDF-счета через Typst
        </p>
      </div>
    </footer>
  </div>
</template>
