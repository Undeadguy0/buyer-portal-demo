<script setup lang="ts">
import { SlidersHorizontal } from 'lucide-vue-next'
import type { DemoScenarioId } from '../types/order'
import { DEMO_SCENARIOS } from '../utils/scenarios'

defineProps<{
  modelValue: DemoScenarioId
  hint: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: DemoScenarioId]
}>()
</script>

<template>
  <section
    aria-label="Демо-режим переключения состояний заявки"
    class="rounded-2xl border border-slate-200 bg-white p-3.5 shadow-xs sm:p-4"
  >
    <div class="flex flex-col gap-3">
      <div class="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between">
        <div class="flex items-center gap-2">
          <div
            class="flex h-6 w-6 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-600"
          >
            <SlidersHorizontal class="h-3.5 w-3.5" aria-hidden="true" />
          </div>
          <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">
            Демо-режим: переключение состояния заявки
          </span>
        </div>
        <p class="text-xs text-slate-500">{{ hint }}</p>
      </div>

      <div
        role="tablist"
        aria-label="Сценарии состояния заявки"
        class="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-4"
      >
        <button
          v-for="scenario in DEMO_SCENARIOS"
          :key="scenario.id"
          type="button"
          role="tab"
          :aria-selected="modelValue === scenario.id"
          :data-scenario="scenario.id"
          class="flex items-center justify-between gap-2 rounded-xl border px-3 py-2 text-left text-xs font-medium transition-all focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
          :class="
            modelValue === scenario.id
              ? 'border-blue-600 bg-blue-600 text-white shadow-xs'
              : 'border-slate-200 bg-slate-50/70 text-slate-700 hover:border-slate-300 hover:bg-slate-100'
          "
          @click="emit('update:modelValue', scenario.id)"
        >
          <span class="truncate">{{ scenario.shortLabel }}</span>
          <span
            class="shrink-0 rounded-md px-1.5 py-0.5 text-[10px] font-semibold"
            :class="
              modelValue === scenario.id
                ? 'bg-white/20 text-white'
                : 'bg-slate-200/80 text-slate-600'
            "
          >
            {{ scenario.badge }}
          </span>
        </button>
      </div>
    </div>
  </section>
</template>
