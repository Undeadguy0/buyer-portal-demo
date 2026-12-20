<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  Check,
  Copy,
  CreditCard,
  Download,
  ExternalLink,
  FileText,
  PackageCheck,
} from 'lucide-vue-next'
import type { OrderViewModel } from '../types/order'
import { resolveAssetUrl } from '../utils/money'

const props = defineProps<{
  order: OrderViewModel
}>()

const copied = ref(false)

const invoiceDownloadUrl = computed(() =>
  props.order.invoice
    ? (props.order.invoice.downloadUrl ?? resolveAssetUrl(props.order.invoice.relativePath))
    : null,
)

const invoicePreviewUrl = computed(() =>
  props.order.invoice
    ? (props.order.invoice.previewUrl ?? resolveAssetUrl(props.order.invoice.relativePath))
    : null,
)

const progressPercent = computed(() =>
  props.order.totalCount > 0
    ? Math.round((props.order.matchedCount / props.order.totalCount) * 100)
    : 0,
)

const processingBadgeClass = computed(() => {
  switch (props.order.processingStage) {
    case 'received':
      return 'border-slate-200 bg-slate-100 text-slate-700'
    case 'sourcing':
      return 'border-amber-200 bg-amber-50 text-amber-800'
    case 'offer_ready':
      return 'border-blue-200 bg-blue-50 text-blue-800'
    case 'fulfillment':
    case 'completed':
      return 'border-emerald-200 bg-emerald-50 text-emerald-800'
  }
})

const paymentBadgeClass = computed(() => {
  switch (props.order.paymentStatus) {
    case 'not_issued':
      return 'border-slate-200 bg-slate-100 text-slate-600'
    case 'unpaid':
      return 'border-blue-200 bg-blue-50 text-blue-800'
    case 'paid':
      return 'border-emerald-200 bg-emerald-50 text-emerald-800'
  }
})

async function copyOrderNumber() {
  try {
    await navigator.clipboard.writeText(props.order.number)
    copied.value = true
    window.setTimeout(() => {
      copied.value = false
    }, 1800)
  } catch {
    // Clipboard API may be unavailable in restricted contexts
  }
}
</script>

<template>
  <header class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs sm:p-6">
    <div class="flex flex-col gap-5 lg:flex-row lg:items-start lg:justify-between">
      <div class="min-w-0 space-y-3">
        <div class="flex flex-wrap items-center gap-2 text-xs font-medium text-slate-500">
          <span>Кабинет покупателя</span>
          <span aria-hidden="true">·</span>
          <span>{{ order.payer.name }}</span>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <h1 class="text-2xl font-bold tracking-tight text-slate-900 sm:text-3xl">
            Заявка № {{ order.number }}
          </h1>
          <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-slate-50 px-2.5 py-1 text-xs font-medium text-slate-600 transition-colors hover:border-slate-300 hover:bg-slate-100 hover:text-slate-900"
            :title="copied ? 'Скопировано' : 'Скопировать номер заявки'"
            @click="copyOrderNumber"
          >
            <Check v-if="copied" class="h-3.5 w-3.5 text-emerald-600" aria-hidden="true" />
            <Copy v-else class="h-3.5 w-3.5" aria-hidden="true" />
            <span>{{ copied ? 'Скопировано' : 'Копировать №' }}</span>
          </button>
        </div>

        <!-- Two distinct status badges + progress bar -->
        <div class="flex flex-wrap items-center gap-2 pt-0.5">
          <span
            class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold"
            :class="processingBadgeClass"
          >
            <PackageCheck class="h-3.5 w-3.5" aria-hidden="true" />
            <span>Обработка: {{ order.processingStatusLabel }}</span>
          </span>

          <span
            class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-semibold"
            :class="paymentBadgeClass"
          >
            <CreditCard class="h-3.5 w-3.5" aria-hidden="true" />
            <span>Оплата: {{ order.paymentStatusLabel }}</span>
          </span>

          <span
            class="inline-flex items-center gap-2 rounded-full border border-slate-200 bg-white px-3 py-1 text-xs font-medium text-slate-700"
          >
            <span class="tabular-nums font-semibold text-slate-900">
              {{ order.matchedCount }} из {{ order.totalCount }}
            </span>
            <span class="text-slate-500">позиций подобрано</span>
            <span class="hidden h-1.5 w-14 overflow-hidden rounded-full bg-slate-100 sm:inline-block">
              <span
                class="block h-full rounded-full transition-all duration-300"
                :class="order.matchedCount === order.totalCount ? 'bg-emerald-500' : 'bg-blue-600'"
                :style="{ width: progressPercent + '%' }"
              />
            </span>
          </span>
        </div>
      </div>

      <!-- Primary Invoice CTA -->
      <div class="flex shrink-0 flex-col items-stretch gap-2 sm:flex-row sm:items-center lg:flex-col lg:items-end">
        <template v-if="order.invoice && invoiceDownloadUrl && invoicePreviewUrl">
          <div class="flex flex-wrap items-center gap-2">
            <a
              :href="invoiceDownloadUrl"
              :download="order.invoice.filename"
              class="inline-flex flex-1 items-center justify-center gap-2 rounded-xl bg-blue-600 px-4 py-2.5 text-sm font-semibold text-white shadow-xs transition-colors hover:bg-blue-700 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600 sm:flex-none"
            >
              <Download class="h-4 w-4" aria-hidden="true" />
              <span>
                {{
                  order.invoice.isPreliminary
                    ? 'Скачать предварительный счёт'
                    : 'Скачать счёт (PDF)'
                }}
              </span>
            </a>

            <a
              :href="invoicePreviewUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="inline-flex items-center justify-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2.5 text-sm font-medium text-slate-700 transition-colors hover:border-slate-300 hover:bg-slate-50"
              title="Открыть PDF в новой вкладке"
            >
              <ExternalLink class="h-4 w-4 text-slate-500" aria-hidden="true" />
              <span class="sm:hidden lg:inline">Открыть</span>
            </a>
          </div>

          <p class="flex items-center gap-1.5 text-xs text-slate-500">
            <FileText class="h-3.5 w-3.5 shrink-0 text-slate-400" aria-hidden="true" />
            <span>
              Счёт <span class="font-medium text-slate-700">{{ order.invoice.number }}</span>
              · PDF
              <span v-if="order.invoice.generator === 'typst'" class="text-slate-400">(Typst)</span>
            </span>
          </p>
        </template>

        <template v-else>
          <button
            type="button"
            disabled
            class="inline-flex cursor-not-allowed items-center justify-center gap-2 rounded-xl border border-slate-200 bg-slate-100 px-4 py-2.5 text-sm font-semibold text-slate-400"
          >
            <Download class="h-4 w-4" aria-hidden="true" />
            <span>Счёт пока не сформирован</span>
          </button>
          <p class="max-w-xs text-xs text-slate-500 lg:text-right">
            {{ order.invoiceUnavailableReason }}
          </p>
        </template>
      </div>
    </div>
  </header>
</template>
