<script setup lang="ts">
import { ref } from 'vue'
import { Building2, Check, ChevronDown, Copy, Mail, MapPin } from 'lucide-vue-next'
import type { OrderPayer } from '../types/order'

defineProps<{
  payer: OrderPayer
}>()

const expanded = ref(true)
const copiedField = ref<string | null>(null)

async function copyValue(field: string, value: string) {
  try {
    await navigator.clipboard.writeText(value)
    copiedField.value = field
    window.setTimeout(() => {
      if (copiedField.value === field) copiedField.value = null
    }, 1600)
  } catch {
    // Ignore if clipboard API is unavailable
  }
}
</script>

<template>
  <section
    aria-label="Реквизиты плательщика"
    class="rounded-2xl border border-slate-200 bg-white shadow-xs"
  >
    <button
      type="button"
      class="flex w-full items-center justify-between gap-3 px-5 py-4 text-left"
      :aria-expanded="expanded"
      @click="expanded = !expanded"
    >
      <div class="flex items-center gap-2.5">
        <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-slate-100 text-slate-600">
          <Building2 class="h-4 w-4" aria-hidden="true" />
        </div>
        <div>
          <h2 class="text-sm font-semibold text-slate-900">Плательщик и реквизиты</h2>
          <p class="text-xs text-slate-500">{{ payer.name }}</p>
        </div>
      </div>
      <ChevronDown
        class="h-4 w-4 shrink-0 text-slate-400 transition-transform duration-200"
        :class="expanded ? 'rotate-180' : ''"
        aria-hidden="true"
      />
    </button>

    <div v-show="expanded" class="border-t border-slate-100 px-5 py-4">
      <dl class="space-y-3 text-sm">
        <div>
          <dt class="text-xs font-medium text-slate-500">Организация</dt>
          <dd class="mt-0.5 font-semibold text-slate-900">{{ payer.name }}</dd>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div>
            <dt class="text-xs font-medium text-slate-500">ИНН</dt>
            <dd class="mt-0.5 flex items-center gap-1.5">
              <span class="font-mono text-xs font-medium text-slate-800">{{ payer.inn }}</span>
              <button
                type="button"
                class="rounded p-1 text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-700"
                :title="copiedField === 'inn' ? 'Скопировано' : 'Скопировать ИНН'"
                @click="copyValue('inn', payer.inn)"
              >
                <Check v-if="copiedField === 'inn'" class="h-3.5 w-3.5 text-emerald-600" />
                <Copy v-else class="h-3.5 w-3.5" />
              </button>
            </dd>
          </div>

          <div>
            <dt class="text-xs font-medium text-slate-500">КПП</dt>
            <dd class="mt-0.5 flex items-center gap-1.5">
              <span class="font-mono text-xs font-medium text-slate-800">{{ payer.kpp }}</span>
              <button
                type="button"
                class="rounded p-1 text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-700"
                :title="copiedField === 'kpp' ? 'Скопировано' : 'Скопировать КПП'"
                @click="copyValue('kpp', payer.kpp)"
              >
                <Check v-if="copiedField === 'kpp'" class="h-3.5 w-3.5 text-emerald-600" />
                <Copy v-else class="h-3.5 w-3.5" />
              </button>
            </dd>
          </div>
        </div>

        <div class="flex items-start gap-2 text-xs text-slate-600">
          <MapPin class="mt-0.5 h-3.5 w-3.5 shrink-0 text-slate-400" aria-hidden="true" />
          <span>{{ payer.address }}</span>
        </div>

        <div class="flex items-center gap-2 text-xs text-slate-600">
          <Mail class="h-3.5 w-3.5 shrink-0 text-slate-400" aria-hidden="true" />
          <a
            :href="'mailto:' + payer.email"
            class="text-blue-700 underline-offset-2 hover:underline"
          >
            {{ payer.email }}
          </a>
        </div>
      </dl>

      <p
        v-if="payer.isFictional"
        class="mt-3.5 rounded-lg bg-slate-50 px-3 py-2 text-[11px] leading-snug text-slate-500"
      >
        {{ payer.note }}
      </p>
    </div>
  </section>
</template>
