<script setup lang="ts">
import { computed, ref } from 'vue'
import { CheckCircle2, Clock, CornerDownRight, Search, X } from 'lucide-vue-next'
import type { OrderItem } from '../types/order'
import { formatRubles } from '../utils/money'

const props = defineProps<{
  items: readonly OrderItem[]
  matchedCount: number
  pendingCount: number
}>()

type FilterMode = 'all' | 'matched' | 'pending'

const filterMode = ref<FilterMode>('all')
const searchQuery = ref('')

const filteredItems = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return props.items.filter((item) => {
    if (filterMode.value === 'matched' && item.status !== 'matched') return false
    if (filterMode.value === 'pending' && item.status !== 'pending') return false
    if (!q) return true
    return (
      item.clientName.toLowerCase().includes(q) ||
      (item.supplierName?.toLowerCase().includes(q) ?? false) ||
      (item.supplierSku?.toLowerCase().includes(q) ?? false) ||
      String(item.id) === q
    )
  })
})
</script>

<template>
  <section
    aria-label="Товарные позиции заявки"
    class="rounded-2xl border border-slate-200 bg-white shadow-xs"
  >
    <!-- Header, Filter Tabs & Search -->
    <div class="border-b border-slate-100 p-5">
      <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 class="text-base font-semibold text-slate-900">
            Товарные позиции
            <span class="ml-1 text-sm font-normal text-slate-500">({{ items.length }})</span>
          </h2>
          <p class="mt-0.5 text-xs text-slate-500">
            Для каждой строки показана исходная позиция вашей заявки и подобранный товар поставщика
          </p>
        </div>

        <!-- Search input -->
        <div class="relative w-full sm:w-64">
          <Search
            class="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-slate-400"
            aria-hidden="true"
          />
          <input
            v-model="searchQuery"
            type="search"
            placeholder="Поиск по названию или артикулу..."
            class="w-full rounded-xl border border-slate-200 bg-slate-50/70 py-2 pr-8 pl-9 text-xs text-slate-900 placeholder:text-slate-400 focus:border-blue-500 focus:bg-white focus:outline-none focus:ring-2 focus:ring-blue-100"
          />
          <button
            v-if="searchQuery"
            type="button"
            class="absolute top-1/2 right-2.5 -translate-y-1/2 rounded p-0.5 text-slate-400 hover:text-slate-700"
            aria-label="Очистить поиск"
            @click="searchQuery = ''"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>
      </div>

      <!-- Filter pills -->
      <div class="mt-3.5 flex flex-wrap items-center gap-1.5" role="group" aria-label="Фильтр позиций">
        <button
          type="button"
          class="rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
          :class="
            filterMode === 'all'
              ? 'bg-slate-900 text-white'
              : 'bg-slate-100 text-slate-600 hover:bg-slate-200/70'
          "
          @click="filterMode = 'all'"
        >
          Все ({{ items.length }})
        </button>

        <button
          type="button"
          class="rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
          :class="
            filterMode === 'matched'
              ? 'bg-emerald-700 text-white'
              : 'bg-slate-100 text-slate-600 hover:bg-slate-200/70'
          "
          @click="filterMode = 'matched'"
        >
          Подобраны ({{ matchedCount }})
        </button>

        <button
          type="button"
          class="rounded-lg px-3 py-1.5 text-xs font-medium transition-colors"
          :class="
            filterMode === 'pending'
              ? 'bg-amber-600 text-white'
              : 'bg-slate-100 text-slate-600 hover:bg-slate-200/70'
          "
          @click="filterMode = 'pending'"
        >
          Ожидает подбора ({{ pendingCount }})
        </button>
      </div>
    </div>

    <!-- Empty search state -->
    <div v-if="filteredItems.length === 0" class="px-5 py-10 text-center">
      <p class="text-sm font-medium text-slate-700">Позиции не найдены</p>
      <p class="mt-1 text-xs text-slate-500">
        Попробуйте изменить запрос или сбросить фильтр.
      </p>
      <button
        type="button"
        class="mt-3 rounded-lg border border-slate-200 px-3 py-1.5 text-xs font-medium text-slate-700 hover:bg-slate-50"
        @click="
          searchQuery = '';
          filterMode = 'all'
        "
      >
        Показать все позиции
      </button>
    </div>

    <!-- Desktop table (lg+) -->
    <div v-else class="hidden lg:block">
      <table class="w-full border-collapse text-left">
        <thead>
          <tr class="border-b border-slate-100 bg-slate-50/70 text-[11px] font-semibold uppercase tracking-wide text-slate-500">
            <th class="w-11 py-3 pr-2 pl-5 text-center">#</th>
            <th class="py-3 pr-4">Запрошено вами / Подобрано поставщиком</th>
            <th class="w-24 py-3 pr-4 text-right">Кол-во</th>
            <th class="w-28 py-3 pr-4 text-right">Цена</th>
            <th class="w-32 py-3 pr-4 text-right">Сумма</th>
            <th class="w-40 py-3 pr-4">Срок отгрузки</th>
            <th class="w-36 py-3 pr-5 text-right">Статус</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100 text-sm">
          <tr
            v-for="item in filteredItems"
            :key="item.id"
            class="align-top transition-colors"
            :class="
              item.status === 'pending'
                ? 'bg-amber-50/35 hover:bg-amber-50/60'
                : 'hover:bg-slate-50/70'
            "
          >
            <td
              class="py-4 pr-2 pl-5 text-center tabular-nums text-xs font-semibold text-slate-400"
              :class="item.status === 'pending' ? 'border-l-3 border-l-amber-400' : 'border-l-3 border-l-transparent'"
            >
              {{ item.id }}
            </td>

            <!-- Requested -> Matched pairing -->
            <td class="py-4 pr-4">
              <div class="space-y-1.5">
                <div>
                  <span class="text-[11px] font-medium text-slate-400">Ваша заявка:</span>
                  <p class="text-sm font-medium leading-snug text-slate-900">
                    {{ item.clientName }}
                  </p>
                </div>

                <div
                  v-if="item.status === 'matched' && item.supplierName"
                  class="flex items-start gap-1.5 rounded-lg bg-slate-50/90 px-2.5 py-1.5 ring-1 ring-slate-200/70"
                >
                  <CornerDownRight class="mt-0.5 h-3.5 w-3.5 shrink-0 text-blue-500" aria-hidden="true" />
                  <div class="min-w-0">
                    <div class="flex flex-wrap items-center gap-1.5">
                      <span class="text-[11px] font-medium text-slate-500">Предложение поставщика</span>
                      <span
                        v-if="item.supplierSku"
                        class="rounded bg-white px-1.5 py-0.5 font-mono text-[10px] font-semibold text-slate-600 ring-1 ring-slate-200"
                      >
                        {{ item.supplierSku }}
                      </span>
                    </div>
                    <p class="mt-0.5 text-xs leading-snug text-slate-700">
                      {{ item.supplierName }}
                    </p>
                  </div>
                </div>

                <div
                  v-else
                  class="flex items-center gap-1.5 rounded-lg bg-amber-50 px-2.5 py-1.5 text-xs text-amber-800 ring-1 ring-amber-200/70"
                >
                  <Clock class="h-3.5 w-3.5 shrink-0 text-amber-600" aria-hidden="true" />
                  <span>Менеджер подбирает аналог и уточняет наличие у поставщиков</span>
                </div>
              </div>
            </td>

            <td class="py-4 pr-4 text-right tabular-nums text-sm font-medium text-slate-800">
              {{ item.quantity }}&nbsp;{{ item.unit }}
            </td>

            <td class="py-4 pr-4 text-right tabular-nums text-sm">
              <span v-if="item.unitPriceKopecks !== null" class="text-slate-700">
                {{ formatRubles(item.unitPriceKopecks) }}
              </span>
              <span v-else class="text-slate-400" title="Цена появится после подбора">—</span>
            </td>

            <td class="py-4 pr-4 text-right tabular-nums text-sm">
              <span v-if="item.lineTotalKopecks !== null" class="font-semibold text-slate-900">
                {{ formatRubles(item.lineTotalKopecks) }}
              </span>
              <span v-else class="text-slate-400" title="Не включено в предварительный итог">—</span>
            </td>

            <td class="py-4 pr-4 text-xs leading-snug">
              <span v-if="item.shippingEta" class="text-slate-600">
                {{ item.shippingEta }}
              </span>
              <span v-else class="text-slate-400">—</span>
            </td>

            <td class="py-4 pr-5 text-right">
              <span
                v-if="item.status === 'matched'"
                class="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-800"
              >
                <CheckCircle2 class="h-3.5 w-3.5" aria-hidden="true" />
                Подобрано
              </span>
              <span
                v-else
                class="inline-flex items-center gap-1 rounded-full border border-amber-200 bg-amber-50 px-2.5 py-1 text-xs font-semibold text-amber-800"
              >
                <Clock class="h-3.5 w-3.5" aria-hidden="true" />
                Ожидает подбора
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Mobile / Tablet cards (< lg), zero horizontal scroll -->
    <div v-if="filteredItems.length > 0" class="divide-y divide-slate-100 lg:hidden">
      <article
        v-for="item in filteredItems"
        :key="item.id"
        class="p-4 sm:p-5"
        :class="item.status === 'pending' ? 'border-l-4 border-l-amber-400 bg-amber-50/30' : ''"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="tabular-nums text-xs font-semibold text-slate-400">
            Позиция №{{ item.id }}
          </span>
          <span
            v-if="item.status === 'matched'"
            class="inline-flex items-center gap-1 rounded-full border border-emerald-200 bg-emerald-50 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-800"
          >
            <CheckCircle2 class="h-3 w-3" aria-hidden="true" />
            Подобрано
          </span>
          <span
            v-else
            class="inline-flex items-center gap-1 rounded-full border border-amber-200 bg-amber-50 px-2.5 py-0.5 text-[11px] font-semibold text-amber-800"
          >
            <Clock class="h-3 w-3" aria-hidden="true" />
            Ожидает подбора
          </span>
        </div>

        <div class="mt-2.5 space-y-2">
          <div>
            <p class="text-[11px] font-medium text-slate-400">Ваша заявка</p>
            <p class="text-sm font-semibold leading-snug text-slate-900">{{ item.clientName }}</p>
          </div>

          <div
            v-if="item.status === 'matched' && item.supplierName"
            class="rounded-xl bg-slate-50 p-3 ring-1 ring-slate-200/70"
          >
            <div class="flex flex-wrap items-center gap-1.5">
              <CornerDownRight class="h-3.5 w-3.5 text-blue-500" aria-hidden="true" />
              <span class="text-[11px] font-medium text-slate-500">Предложение поставщика</span>
              <span
                v-if="item.supplierSku"
                class="rounded bg-white px-1.5 py-0.5 font-mono text-[10px] font-semibold text-slate-600 ring-1 ring-slate-200"
              >
                {{ item.supplierSku }}
              </span>
            </div>
            <p class="mt-1 text-xs leading-snug text-slate-700">{{ item.supplierName }}</p>
          </div>

          <div
            v-else
            class="flex items-start gap-2 rounded-xl bg-amber-50 p-3 text-xs text-amber-900 ring-1 ring-amber-200/70"
          >
            <Clock class="mt-0.5 h-3.5 w-3.5 shrink-0 text-amber-600" aria-hidden="true" />
            <span>Менеджер подбирает аналог у поставщиков. В текущую сумму не входит.</span>
          </div>
        </div>

        <dl class="mt-3.5 grid grid-cols-3 gap-2 rounded-xl bg-slate-50/70 p-3 text-xs">
          <div>
            <dt class="text-[11px] text-slate-500">Кол-во</dt>
            <dd class="mt-0.5 tabular-nums font-semibold text-slate-900">
              {{ item.quantity }}&nbsp;{{ item.unit }}
            </dd>
          </div>
          <div>
            <dt class="text-[11px] text-slate-500">Цена</dt>
            <dd class="mt-0.5 tabular-nums font-medium text-slate-700">
              {{ item.unitPriceKopecks !== null ? formatRubles(item.unitPriceKopecks) : '—' }}
            </dd>
          </div>
          <div class="text-right">
            <dt class="text-[11px] text-slate-500">Сумма</dt>
            <dd class="mt-0.5 tabular-nums font-bold text-slate-900">
              {{ item.lineTotalKopecks !== null ? formatRubles(item.lineTotalKopecks) : '—' }}
            </dd>
          </div>
        </dl>

        <div class="mt-2.5 flex items-center justify-between text-xs text-slate-500">
          <span>Срок отгрузки:</span>
          <span class="font-medium text-slate-700">{{ item.shippingEta ?? 'Уточняется' }}</span>
        </div>
      </article>
    </div>
  </section>
</template>
