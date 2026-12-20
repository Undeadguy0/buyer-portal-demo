<script setup lang="ts">
import { Info } from 'lucide-vue-next'
</script>

<template>
  <div class="border-b border-amber-200/80 bg-amber-50/90 text-amber-900">
    <div class="mx-auto flex max-w-7xl items-center gap-2.5 px-4 py-2 text-xs sm:px-6 lg:px-8">
      <Info class="h-3.5 w-3.5 shrink-0 text-amber-600" aria-hidden="true" />
      <p class="leading-snug">
        <span class="font-semibold">Учебный прототип:</span>
        все реквизиты, цены и PDF-счета вымышленные и не предназначены для реальных платежей.
      </p>
    </div>
  </div>
</template>
