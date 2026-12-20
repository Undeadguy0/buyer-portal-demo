import rawOrderData from '../data/order.json'
import type {
  DemoScenarioId,
  OrderItem,
  OrderViewModel,
  ProcessingStageId,
  ProcessingStep,
  RawOrderJson,
  ShippingGroupSummary,
} from '../types/order'
import { sumMatchedKopecks } from './money'

export const BASE_ORDER: RawOrderJson = rawOrderData as RawOrderJson

const ITEM_10_MATCHED: OrderItem = {
  id: 10,
  clientName: 'Тройник DN160/110 45°',
  supplierName: 'Тройник ПВХ для наружной канализации DN160/110, 45°',
  supplierSku: 'DEMO-010',
  quantity: 4,
  unit: 'шт.',
  unitPriceKopecks: 148500,
  lineTotalKopecks: 594000,
  shippingEta: '5-7 рабочих дней после оплаты',
  status: 'matched',
}

const PROCESSING_STAGES: ReadonlyArray<{
  id: ProcessingStageId
  order: number
  title: string
  shortDescription: string
}> = [
  {
    id: 'received',
    order: 1,
    title: 'Заявка принята',
    shortDescription: 'Зафиксирована в учётной системе',
  },
  {
    id: 'sourcing',
    order: 2,
    title: 'Подбор позиций',
    shortDescription: 'Менеджер подбирает товары поставщиков',
  },
  {
    id: 'offer_ready',
    order: 3,
    title: 'Предложение готово',
    shortDescription: 'Все позиции оценены, счёт сформирован',
  },
  {
    id: 'fulfillment',
    order: 4,
    title: 'Сборка и отгрузка',
    shortDescription: 'Комплектация и передача в доставку',
  },
  {
    id: 'completed',
    order: 5,
    title: 'Заказ выполнен',
    shortDescription: 'Все товары получены покупателем',
  },
]

export function buildSteps(currentStage: ProcessingStageId): ProcessingStep[] {
  const currentIndex = PROCESSING_STAGES.findIndex((s) => s.id === currentStage)
  return PROCESSING_STAGES.map((stage, index) => ({
    ...stage,
    state:
      index < currentIndex
        ? 'done'
        : index === currentIndex
          ? 'current'
          : 'upcoming',
  }))
}

export function buildShippingGroups(items: readonly OrderItem[]): ShippingGroupSummary[] {
  const counts = new Map<string, { count: number; isPending: boolean }>()

  for (const item of items) {
    if (item.status === 'pending' || !item.shippingEta) {
      const key = 'Срок уточняется после подбора'
      const prev = counts.get(key)
      counts.set(key, { count: (prev?.count ?? 0) + 1, isPending: true })
    } else {
      const prev = counts.get(item.shippingEta)
      counts.set(item.shippingEta, { count: (prev?.count ?? 0) + 1, isPending: false })
    }
  }

  return Array.from(counts.entries())
    .map(([etaLabel, info]) => ({
      etaLabel,
      itemCount: info.count,
      isPending: info.isPending,
    }))
    .sort((a, b) => Number(a.isPending) - Number(b.isPending))
}

export const DEMO_SCENARIOS: ReadonlyArray<{
  id: DemoScenarioId
  label: string
  shortLabel: string
  badge: string
}> = [
  {
    id: 'partial',
    label: 'Подбор позиций (9 из 10)',
    shortLabel: '9 из 10 · Исходные данные',
    badge: 'По умолчанию',
  },
  {
    id: 'received',
    label: 'Новая заявка (0 из 10)',
    shortLabel: '0 из 10 · Принята',
    badge: 'Старт',
  },
  {
    id: 'ready',
    label: 'Предложение готово (10 из 10)',
    shortLabel: '10 из 10 · К оплате',
    badge: 'Typst PDF',
  },
  {
    id: 'paid_shipping',
    label: 'Оплачено · Отгрузка',
    shortLabel: 'Оплачено · Сборка',
    badge: 'Typst PDF',
  },
]

export function getScenarioViewModel(scenarioId: DemoScenarioId): OrderViewModel {
  const baseItems: OrderItem[] = BASE_ORDER.items.map((item) => ({ ...item }))

  if (scenarioId === 'received') {
    const pendingItems: OrderItem[] = baseItems.map((item) => ({
      ...item,
      supplierName: null,
      supplierSku: null,
      unitPriceKopecks: null,
      lineTotalKopecks: null,
      shippingEta: null,
      status: 'pending',
    }))

    return {
      scenarioId: 'received',
      scenarioLabel: 'Новая заявка (0 из 10)',
      scenarioShortLabel: '0 из 10 · Принята',
      scenarioHint: 'Заявка только что поступила в систему — подбор ещё не начался, счёт не сформирован.',
      number: BASE_ORDER.number,
      currency: BASE_ORDER.currency,
      payer: BASE_ORDER.payer,
      items: pendingItems,
      matchedCount: 0,
      pendingCount: pendingItems.length,
      totalCount: pendingItems.length,
      totalKopecks: 0,
      isPreliminaryTotal: true,
      processingStage: 'received',
      processingStatusLabel: 'Заявка принята',
      processingStatusDescription: 'Список из 10 позиций зарегистрирован и передан менеджеру в работу.',
      steps: buildSteps('received'),
      paymentStatus: 'not_issued',
      paymentStatusLabel: 'Счёт не выставлен',
      paymentStatusHint: 'Счёт появится после того, как менеджер подберёт товары и зафиксирует цены.',
      invoice: null,
      invoiceUnavailableReason: 'Счёт ещё не сформирован: менеджер пока не подобрал товары поставщиков.',
      nextAction: {
        requiresBuyerAction: false,
        actorLabel: 'Действий от вас не требуется',
        title: 'Менеджер взял заявку в обработку',
        description:
          'Как только появятся первые предложения поставщиков, в таблице отобразятся цены, сроки отгрузки и ссылка на счёт.',
        tone: 'info',
      },
      shippingGroups: buildShippingGroups(pendingItems),
    }
  }

  if (scenarioId === 'ready') {
    const fullItems: OrderItem[] = [...baseItems.slice(0, 9), { ...ITEM_10_MATCHED }]
    const totalKopecks = sumMatchedKopecks(fullItems)

    return {
      scenarioId: 'ready',
      scenarioLabel: 'Предложение готово (10 из 10)',
      scenarioShortLabel: '10 из 10 · К оплате',
      scenarioHint: 'Позиция №10 подобрана — сумма окончательная, сформирован полный счёт через Typst.',
      number: BASE_ORDER.number,
      currency: BASE_ORDER.currency,
      payer: BASE_ORDER.payer,
      items: fullItems,
      matchedCount: 10,
      pendingCount: 0,
      totalCount: fullItems.length,
      totalKopecks,
      isPreliminaryTotal: false,
      processingStage: 'offer_ready',
      processingStatusLabel: 'Предложение готово',
      processingStatusDescription: 'Все 10 позиций подобраны у поставщиков, цены и сроки отгрузки зафиксированы.',
      steps: buildSteps('offer_ready'),
      paymentStatus: 'unpaid',
      paymentStatusLabel: 'Ожидает оплаты',
      paymentStatusHint: 'Оплата запускает резервирование и отгрузку по указанным срокам.',
      invoice: {
        number: 'DEMO-853933-F',
        filename: 'invoice-demo-853933-full.pdf',
        relativePath: 'materials/invoice-demo-full.pdf',
        isTraining: true,
        isPreliminary: false,
        note: 'Полный учебный счёт на все 10 позиций (сгенерирован через Typst). Не для реальных платежей.',
        generator: 'typst',
      },
      invoiceUnavailableReason: null,
      nextAction: {
        requiresBuyerAction: true,
        actorLabel: 'Требуется ваше действие',
        title: 'Проверьте состав предложения и оплатите счёт',
        description:
          'Сверьте подобранные товары поставщиков, скачайте итоговый PDF-счёт DEMO-853933-F и проведите оплату, чтобы мы запустили сборку.',
        tone: 'action',
      },
      shippingGroups: buildShippingGroups(fullItems),
    }
  }

  if (scenarioId === 'paid_shipping') {
    const paidItems: OrderItem[] = [...baseItems.slice(0, 9), { ...ITEM_10_MATCHED }].map((item) => ({
      ...item,
      shippingEta: item.shippingEta ? item.shippingEta.replace(' после оплаты', '') : null,
    }))
    const totalKopecks = sumMatchedKopecks(paidItems)

    return {
      scenarioId: 'paid_shipping',
      scenarioLabel: 'Оплачено · Подготовка отгрузки',
      scenarioShortLabel: 'Оплачено · Сборка',
      scenarioHint: 'Оплата получена, заказ в комплектации. Сроки отгрузки разбиты на две партии.',
      number: BASE_ORDER.number,
      currency: BASE_ORDER.currency,
      payer: BASE_ORDER.payer,
      items: paidItems,
      matchedCount: 10,
      pendingCount: 0,
      totalCount: paidItems.length,
      totalKopecks,
      isPreliminaryTotal: false,
      processingStage: 'fulfillment',
      processingStatusLabel: 'Сборка и отгрузка',
      processingStatusDescription: 'Оплата подтверждена. Позиции комплектуются на складе согласно срокам поставки.',
      steps: buildSteps('fulfillment'),
      paymentStatus: 'paid',
      paymentStatusLabel: 'Оплачено',
      paymentStatusHint: 'Оплата по счёту DEMO-853933-P подтверждена.',
      invoice: {
        number: 'DEMO-853933-P',
        filename: 'invoice-demo-853933-paid.pdf',
        relativePath: 'materials/invoice-demo-paid.pdf',
        isTraining: true,
        isPreliminary: false,
        note: 'Оплаченный учебный счёт (сгенерирован через Typst). Не для реальных платежей.',
        generator: 'typst',
      },
      invoiceUnavailableReason: null,
      nextAction: {
        requiresBuyerAction: false,
        actorLabel: 'Действий от вас не требуется',
        title: 'Комплектуем заказ к отгрузке двумя партиями',
        description:
          '7 позиций будут готовы к отгрузке через 2–3 рабочих дня, оставшиеся 3 позиции — через 5–7 рабочих дней. Уведомление придёт на buyer@example.com.',
        tone: 'success',
      },
      shippingGroups: buildShippingGroups(paidItems),
    }
  }

  // Default: 'partial' — exact training order.json state (9/10 matched, 131 786 RUB)
  const matchedCount = baseItems.filter((item) => item.status === 'matched').length
  const pendingCount = baseItems.length - matchedCount
  const totalKopecks = sumMatchedKopecks(baseItems)

  return {
    scenarioId: 'partial',
    scenarioLabel: 'Подбор позиций (9 из 10) — исходные данные',
    scenarioShortLabel: '9 из 10 · Исходные данные',
    scenarioHint: 'Точные данные из order.json: 9 позиций подобраны на 131 786 ₽, позиция №10 в подборе.',
    number: BASE_ORDER.number,
    currency: BASE_ORDER.currency,
    payer: BASE_ORDER.payer,
    items: baseItems,
    matchedCount,
    pendingCount,
    totalCount: baseItems.length,
    totalKopecks,
    isPreliminaryTotal: true,
    processingStage: 'sourcing',
    processingStatusLabel: 'Подбор позиций (9 из 10)',
    processingStatusDescription: '9 позиций уже подобраны и оценены; по позиции №10 менеджер уточняет наличие у поставщиков.',
    steps: buildSteps('sourcing'),
    paymentStatus: 'unpaid',
    paymentStatusLabel: 'Ожидает оплаты',
    paymentStatusHint: 'Доступен предварительный счёт на 9 подобранных позиций. Полный счёт будет готов после подбора позиции №10.',
    invoice: {
      number: BASE_ORDER.invoice.number,
      filename: 'invoice-demo-853933.pdf',
      relativePath: 'materials/invoice-demo.pdf',
      isTraining: BASE_ORDER.invoice.isTraining,
      isPreliminary: true,
      note: 'Предварительный учебный счёт на 9 подобранных позиций (оригинал из материалов задания). Не для реальных платежей.',
      generator: 'original',
    },
    invoiceUnavailableReason: null,
    nextAction: {
      requiresBuyerAction: false,
      actorLabel: 'Ожидаем подбор позиции №10 · можно скачать предварительный счёт',
      title: 'Вы можете ознакомиться с 9 подобранными позициями уже сейчас',
      description:
        'Если нужно согласовать бюджет заранее — скачайте предварительный счёт на 131 786 ₽. После подбора «Тройник DN160/110 45°» (4 шт.) мы обновим итоговую сумму и пришлём полный счёт.',
      tone: 'warning',
    },
    shippingGroups: buildShippingGroups(baseItems),
  }
}
