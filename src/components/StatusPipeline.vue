<script setup lang="ts">
import { computed } from 'vue'
import {
  AlertCircle,
  ArrowRight,
  Check,
  CheckCircle2,
  Clock,
  CreditCard,
  Info,
  Sparkles,
} from 'lucide-vue-next'
import type { OrderViewModel } from '../types/order'

const props = defineProps<{
  order: OrderViewModel
}>()

const calloutClasses = computed(() => {
  switch (props.order.nextAction.tone) {
    case 'action':
      return 'border-blue-200 bg-blue-50/70 text-blue-950'
    case 'warning':
      return 'border-amber-200 bg-amber-50/70 text-amber-950'
    case 'success':
      return 'border-emerald-200 bg-emerald-50/70 text-emerald-950'
    case 'info':
    default:
      return 'border-slate-200 bg-slate-50 text-slate-900'
  }
})

const calloutIconColor = computed(() => {
  switch (props.order.nextAction.tone) {
    case 'action':
      return 'text-blue-600'
    case 'warning':
      return 'text-amber-600'
    case 'success':
      return 'text-emerald-600'
    case 'info':
    default:
      return 'text-slate-600'
  }
})

const paymentBoxClasses = computed(() => {
  switch (props.order.paymentStatus) {
    case 'paid':
      return 'border-emerald-200 bg-emerald-50/60'
    case 'unpaid':
      return 'border-blue-200 bg-blue-50/50'
    case 'not_issued':
      return 'border-slate-200 bg-slate-50'
  }
})

const paymentDotClasses = computed(() => {
  switch (props.order.paymentStatus) {
    case 'paid':
      return 'bg-emerald-500'
    case 'unpaid':
      return 'bg-blue-600'
    case 'not_issued':
      return 'bg-slate-400'
  }
})
</script>

<template>
  <section
    aria-label="Статус обработки заявки и оплаты"
    class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs sm:p-6"
  >
    <div class="flex flex-col gap-5">
      <!-- Axis 1: Order Processing Pipeline -->
      <div>
        <div class="mb-4 flex flex-col gap-1 sm:flex-row sm:items-baseline sm:justify-between">
          <div>
            <h2 class="text-base font-semibold text-slate-900">Этапы обработки заявки</h2>
            <p class="mt-0.5 text-sm text-slate-600">{{ order.processingStatusDescription }}</p>
          </div>
          <span class="text-xs font-medium text-slate-400">
            Обработка и оплата отслеживаются раздельно
          </span>
        </div>

        <ol class="grid grid-cols-1 gap-3 sm:grid-cols-5 sm:gap-2">
          <li
            v-for="(step, idx) in order.steps"
            :key="step.id"
            class="relative flex items-start gap-3 rounded-xl border p-3 transition-colors sm:flex-col sm:gap-2"
            :class="
              step.state === 'current'
                ? 'border-blue-200 bg-blue-50/50'
                : step.state === 'done'
                  ? 'border-emerald-100 bg-emerald-50/30'
                  : 'border-slate-100 bg-slate-50/50'
            "
          >
            <div class="flex items-center gap-2 sm:w-full">
              <span
                class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-xs font-bold"
                :class="
                  step.state === 'done'
                    ? 'bg-emerald-600 text-white'
                    : step.state === 'current'
                      ? 'bg-blue-600 text-white ring-4 ring-blue-100'
                      : 'border border-slate-300 bg-white text-slate-400'
                "
              >
                <Check v-if="step.state === 'done'" class="h-3.5 w-3.5" aria-hidden="true" />
                <span v-else>{{ step.order }}</span>
              </span>

              <span
                v-if="step.state === 'current'"
                class="inline-flex items-center gap-1 rounded-full bg-blue-100 px-2 py-0.5 text-[10px] font-semibold text-blue-700"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-blue-600" />
                Сейчас
              </span>
              <span
                v-else-if="step.state === 'done'"
                class="text-[11px] font-medium text-emerald-700"
              >
                Пройден
              </span>
              <span v-else class="text-[11px] text-slate-400">Далее</span>

              <ArrowRight
                v-if="idx < order.steps.length - 1"
                class="ml-auto hidden h-3.5 w-3.5 text-slate-300 sm:block"
                aria-hidden="true"
              />
            </div>

            <div class="min-w-0">
              <p
                class="text-xs font-semibold leading-snug"
                :class="step.state === 'upcoming' ? 'text-slate-500' : 'text-slate-900'"
              >
                {{ step.title }}
              </p>
              <p class="mt-0.5 text-[11px] leading-snug text-slate-500">
                {{ step.shortDescription }}
              </p>
            </div>
          </li>
        </ol>
      </div>

      <!-- Axis 2 (Payment) + Next Step Callout -->
      <div class="grid grid-cols-1 gap-3 lg:grid-cols-12">
        <!-- Payment axis -->
        <div
          class="flex flex-col justify-between rounded-xl border p-4 lg:col-span-4"
          :class="paymentBoxClasses"
        >
          <div>
            <div class="flex items-center justify-between gap-2">
              <span class="flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wide text-slate-500">
                <CreditCard class="h-3.5 w-3.5" aria-hidden="true" />
                Статус оплаты
              </span>
              <span class="flex items-center gap-1.5 text-xs font-bold text-slate-900">
                <span class="h-2 w-2 rounded-full" :class="paymentDotClasses" />
                {{ order.paymentStatusLabel }}
              </span>
            </div>
            <p class="mt-2 text-xs leading-relaxed text-slate-600">
              {{ order.paymentStatusHint }}
            </p>
          </div>
        </div>

        <!-- Next action callout -->
        <div
          class="flex items-start gap-3 rounded-xl border p-4 lg:col-span-8"
          :class="calloutClasses"
        >
          <div class="mt-0.5 shrink-0" :class="calloutIconColor">
            <Sparkles v-if="order.nextAction.tone === 'action'" class="h-5 w-5" aria-hidden="true" />
            <Clock v-else-if="order.nextAction.tone === 'warning'" class="h-5 w-5" aria-hidden="true" />
            <CheckCircle2 v-else-if="order.nextAction.tone === 'success'" class="h-5 w-5" aria-hidden="true" />
            <Info v-else class="h-5 w-5" aria-hidden="true" />
          </div>

          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-[11px] font-bold uppercase tracking-wide opacity-80">
                Что делать дальше · {{ order.nextAction.actorLabel }}
              </span>
              <span
                v-if="order.nextAction.requiresBuyerAction"
                class="inline-flex items-center gap-1 rounded-full bg-blue-600 px-2 py-0.5 text-[10px] font-semibold text-white"
              >
                <AlertCircle class="h-3 w-3" aria-hidden="true" />
                Ждём вас
              </span>
            </div>
            <p class="mt-1 text-sm font-semibold">{{ order.nextAction.title }}</p>
            <p class="mt-1 text-xs leading-relaxed opacity-90">
              {{ order.nextAction.description }}
            </p>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
