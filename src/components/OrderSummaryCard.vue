<script setup lang="ts">
import { computed } from 'vue'
import { AlertTriangle, CheckCircle2, Clock, Download, ExternalLink, Truck } from 'lucide-vue-next'
import type { OrderViewModel } from '../types/order'
import { formatRubles, resolveAssetUrl } from '../utils/money'

const props = defineProps<{
  order: OrderViewModel
}>()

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

const formattedTotal = computed(() => formatRubles(props.order.totalKopecks))

const pendingItem = computed(() =>
  props.order.items.find((item) => item.status === 'pending'),
)

const summaryTitle = computed(() => {
  if (props.order.matchedCount === 0) return 'Сумма заявки'
  if (props.order.isPreliminaryTotal) return 'Предварительный итог'
  if (props.order.paymentStatus === 'paid') return 'Оплачено по счёту'
  return 'Итого к оплате'
})

function pluralizePositions(count: number): string {
  const mod10 = count % 10
  const mod100 = count % 100
  if (mod10 === 1 && mod100 !== 11) return `${count} позиция`
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return `${count} позиции`
  return `${count} позиций`
}
</script>

<template>
  <section
    aria-label="Итоговая стоимость и сроки отгрузки"
    class="rounded-2xl border border-slate-200 bg-white p-5 shadow-xs"
  >
    <div class="flex items-start justify-between gap-2">
      <div>
        <h2 class="text-xs font-semibold uppercase tracking-wide text-slate-500">
          {{ summaryTitle }}
        </h2>
        <p class="mt-0.5 text-xs text-slate-500">
          <template v-if="order.matchedCount === 0">
            Позиции на подборе (0 из {{ order.totalCount }})
          </template>
          <template v-else-if="order.isPreliminaryTotal">
            по {{ order.matchedCount }} из {{ order.totalCount }} подобранных позиций
          </template>
          <template v-else>
            все {{ order.totalCount }} из {{ order.totalCount }} позиций подобраны
          </template>
        </p>
      </div>

      <span
        v-if="order.isPreliminaryTotal && order.matchedCount > 0"
        class="rounded-full border border-amber-200 bg-amber-50 px-2.5 py-0.5 text-[11px] font-semibold text-amber-800"
      >
        Может измениться
      </span>
      <span
        v-else-if="order.paymentStatus === 'paid'"
        class="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-800"
      >
        <CheckCircle2 class="h-3 w-3" aria-hidden="true" />
        Оплачено
      </span>
    </div>

    <!-- Main Amount -->
    <div class="mt-3">
      <div
        v-if="order.matchedCount > 0"
        class="tabular-nums text-3xl font-bold tracking-tight text-slate-900"
      >
        {{ formattedTotal }}
      </div>
      <div v-else class="text-xl font-semibold text-slate-400">
        Ожидает расчёта
      </div>
      <p class="mt-1 text-[11px] text-slate-500">
        Учебная сумма; отдельное начисление НДС не предусмотрено.
      </p>
    </div>

    <!-- Explanation why preliminary total may change -->
    <div
      v-if="order.isPreliminaryTotal && order.matchedCount > 0"
      class="mt-4 rounded-xl border border-amber-200/80 bg-amber-50/70 p-3.5 text-xs leading-relaxed text-amber-950"
    >
      <div class="flex items-start gap-2">
        <AlertTriangle class="mt-0.5 h-4 w-4 shrink-0 text-amber-600" aria-hidden="true" />
        <div>
          <p class="font-semibold">Почему итог предварительный</p>
          <p class="mt-1 text-amber-900/90">
            <template v-if="pendingItem">
              Позиция №{{ pendingItem.id }} («{{ pendingItem.clientName }}», {{ pendingItem.quantity }} {{ pendingItem.unit }})
              ожидает подбора и не включена в текущую сумму и предварительный счёт. Итог
              обновится после добавления предложения поставщика.
            </template>
            <template v-else>
              Не все позиции ещё оценены. Итоговая сумма обновится после завершения подбора.
            </template>
          </p>
        </div>
      </div>
    </div>

    <!-- Shipping ETA breakdown -->
    <div class="mt-4 border-t border-slate-100 pt-4">
      <div class="flex items-center gap-1.5 text-xs font-semibold text-slate-700">
        <Truck class="h-3.5 w-3.5 text-slate-400" aria-hidden="true" />
        <span>Сроки отгрузки по составу</span>
      </div>
      <ul class="mt-2.5 space-y-2">
        <li
          v-for="group in order.shippingGroups"
          :key="group.etaLabel"
          class="flex items-center justify-between gap-2 text-xs"
        >
          <span
            class="flex items-center gap-1.5"
            :class="group.isPending ? 'text-amber-800' : 'text-slate-600'"
          >
            <Clock v-if="group.isPending" class="h-3.5 w-3.5 shrink-0 text-amber-500" aria-hidden="true" />
            <span v-else class="h-1.5 w-1.5 shrink-0 rounded-full bg-blue-500" />
            <span>{{ group.etaLabel }}</span>
          </span>
          <span class="shrink-0 tabular-nums font-semibold text-slate-800">
            {{ pluralizePositions(group.itemCount) }}
          </span>
        </li>
      </ul>
    </div>

    <!-- Invoice action in summary card -->
    <div class="mt-5 border-t border-slate-100 pt-4">
      <template v-if="order.invoice && invoiceDownloadUrl && invoicePreviewUrl">
        <a
          :href="invoiceDownloadUrl"
          :download="order.invoice.filename"
          class="flex w-full items-center justify-center gap-2 rounded-xl bg-slate-900 px-4 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-slate-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-900"
        >
          <Download class="h-4 w-4" aria-hidden="true" />
          <span>Скачать счёт {{ order.invoice.number }}</span>
        </a>
        <div class="mt-2 flex items-center justify-between text-[11px] text-slate-500">
          <span>{{ order.invoice.isPreliminary ? 'Предварительный PDF' : 'Итоговый PDF' }}</span>
          <a
            :href="invoicePreviewUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-1 font-medium text-blue-700 hover:underline"
          >
            <span>Открыть в браузере</span>
            <ExternalLink class="h-3 w-3" aria-hidden="true" />
          </a>
        </div>
      </template>

      <div
        v-else
        class="rounded-xl border border-dashed border-slate-200 bg-slate-50 px-3.5 py-3 text-center text-xs text-slate-500"
      >
        Счёт станет доступен после подбора позиций
      </div>
    </div>
  </section>
</template>
