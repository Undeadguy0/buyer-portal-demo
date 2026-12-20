import type {
  NextActionCallout,
  OrderItem,
  OrderPayer,
  OrderViewModel,
  PaymentStatus,
  ProcessingStageId,
} from '../types/order'
import { buildShippingGroups, buildSteps } from './scenarios'

export interface ApiOrderResponse {
  number: string
  processingStatus: ProcessingStageId
  paymentStatus: 'unpaid' | 'paid'
  processedCount: number
  totalCount: number
  currency: string
  totalKopecks: number
  version: number
  updatedAt: string
  payer: OrderPayer
  invoice: {
    number: string
    filename: string
    url: string
    isTraining: boolean
    isPreliminary: boolean
    note: string
  } | null
  items: OrderItem[]
  processingNote: string
}

export const DEMO_ORDER_TOKEN = 'demo-853933-token'

export function isLiveApiEnabled(): boolean {
  return import.meta.env.VITE_ENABLE_API === 'true' || Boolean(import.meta.env.VITE_API_URL)
}

export function getApiBaseUrl(): string {
  const base = (import.meta.env.VITE_API_URL as string | undefined) ?? ''
  return base.replace(/\/+$/, '')
}

export function getOrderTokenFromUrl(): string {
  if (typeof window === 'undefined') return DEMO_ORDER_TOKEN
  const params = new URLSearchParams(window.location.search)
  return params.get('token') || DEMO_ORDER_TOKEN
}

export async function fetchLiveOrder(token: string = getOrderTokenFromUrl()): Promise<OrderViewModel> {
  const apiBase = getApiBaseUrl()
  const res = await fetch(`${apiBase}/api/orders/${encodeURIComponent(token)}`, {
    headers: { Accept: 'application/json' },
  })
  if (!res.ok) {
    throw new Error(`API returned HTTP ${res.status}`)
  }
  const data = (await res.json()) as ApiOrderResponse
  return mapApiOrderToViewModel(data, apiBase, token)
}

export function mapApiOrderToViewModel(
  data: ApiOrderResponse,
  apiBase: string,
  token: string,
): OrderViewModel {
  const matchedCount = data.processedCount
  const totalCount = data.totalCount
  const pendingCount = Math.max(0, totalCount - matchedCount)
  const isPreliminaryTotal = matchedCount < totalCount

  const paymentStatus: PaymentStatus =
    matchedCount === 0 ? 'not_issued' : data.paymentStatus === 'paid' ? 'paid' : 'unpaid'

  const stage: ProcessingStageId = data.processingStatus || (
    matchedCount === 0
      ? 'received'
      : matchedCount < totalCount
        ? 'sourcing'
        : paymentStatus === 'paid'
          ? 'fulfillment'
          : 'offer_ready'
  )

  const processingLabels: Record<ProcessingStageId, { label: string; desc: string }> = {
    received: {
      label: 'Заявка принята',
      desc: `Список из ${totalCount} позиций зарегистрирован и передан менеджеру в работу.`,
    },
    sourcing: {
      label: `Подбор позиций (${matchedCount} из ${totalCount})`,
      desc: `${matchedCount} позиций уже подобраны и оценены; по оставшимся менеджер уточняет наличие у поставщиков.`,
    },
    offer_ready: {
      label: 'Предложение готово',
      desc: `Все ${totalCount} позиций подобраны у поставщиков, цены и сроки отгрузки зафиксированы.`,
    },
    fulfillment: {
      label: 'Сборка и отгрузка',
      desc: 'Оплата подтверждена. Позиции комплектуются на складе согласно срокам поставки.',
    },
    completed: {
      label: 'Заказ выполнен',
      desc: 'Все позиции отгружены и получены покупателем.',
    },
  }

  const paymentMeta: Record<PaymentStatus, { label: string; hint: string }> = {
    not_issued: {
      label: 'Счёт не выставлен',
      hint: 'Счёт появится после того, как менеджер подберёт товары и зафиксирует цены.',
    },
    unpaid: {
      label: 'Ожидает оплаты',
      hint: isPreliminaryTotal
        ? `Доступен предварительный счёт на ${matchedCount} подобранных позиций. Полный счёт сформируется после подбора всех позиций.`
        : 'Оплата запускает резервирование и отгрузку по указанным срокам.',
    },
    paid: {
      label: 'Оплачено',
      hint: `Оплата по счёту ${data.invoice?.number ?? 'DEMO-' + data.number} подтверждена.`,
    },
  }

  let nextAction: NextActionCallout
  if (stage === 'received') {
    nextAction = {
      requiresBuyerAction: false,
      actorLabel: 'Действий от вас не требуется',
      title: 'Менеджер взял заявку в обработку',
      description: 'Как только появятся предложения поставщиков, в таблице отобразятся цены и ссылка на счёт.',
      tone: 'info',
    }
  } else if (stage === 'sourcing') {
    nextAction = {
      requiresBuyerAction: false,
      actorLabel: 'Ожидаем завершение подбора · можно скачать предварительный счёт',
      title: `Вы можете ознакомиться с ${matchedCount} подобранными позициями уже сейчас`,
      description:
        'Предварительный PDF-счёт генерируется сервером через Typst по актуальным данным в SQLite и обновится автоматически после подбора оставшихся позиций.',
      tone: 'warning',
    }
  } else if (stage === 'offer_ready') {
    nextAction = {
      requiresBuyerAction: true,
      actorLabel: 'Требуется ваше действие',
      title: 'Проверьте состав предложения и оплатите счёт',
      description: `Сверьте подобранные товары, скачайте актуальный PDF-счёт ${data.invoice?.number ?? ''} и проведите оплату для запуска сборки.`,
      tone: 'action',
    }
  } else {
    nextAction = {
      requiresBuyerAction: false,
      actorLabel: 'Действий от вас не требуется',
      title: 'Комплектуем заказ к отгрузке',
      description: `Оплата подтверждена. Уведомление об отгрузке придёт на ${data.payer.email}.`,
      tone: 'success',
    }
  }

  const pdfBase = `${apiBase}/api/orders/${encodeURIComponent(token)}/invoice.pdf`
  const pdfCacheBust = `v=${data.version}`

  return {
    scenarioId:
      stage === 'received'
        ? 'received'
        : stage === 'sourcing'
          ? 'partial'
          : paymentStatus === 'paid'
            ? 'paid_shipping'
            : 'ready',
    scenarioLabel: `Go API · версия v${data.version}`,
    scenarioShortLabel: `Go API · v${data.version}`,
    scenarioHint: `Данные загружены с Go-сервера (SQLite, версия v${data.version}). PDF-счёт компилируется на лету через Typst.`,
    number: data.number,
    currency: data.currency,
    payer: data.payer,
    items: data.items,
    matchedCount,
    pendingCount,
    totalCount,
    totalKopecks: data.totalKopecks,
    isPreliminaryTotal,
    processingStage: stage,
    processingStatusLabel: processingLabels[stage].label,
    processingStatusDescription: processingLabels[stage].desc,
    steps: buildSteps(stage),
    paymentStatus,
    paymentStatusLabel: paymentMeta[paymentStatus].label,
    paymentStatusHint: paymentMeta[paymentStatus].hint,
    invoice: data.invoice
      ? {
          number: data.invoice.number,
          filename: data.invoice.filename,
          relativePath: 'materials/invoice-demo.pdf',
          isTraining: data.invoice.isTraining,
          isPreliminary: data.invoice.isPreliminary,
          note: data.invoice.note,
          generator: 'typst',
          downloadUrl: `${pdfBase}?download=1&${pdfCacheBust}`,
          previewUrl: `${pdfBase}?${pdfCacheBust}`,
        }
      : null,
    invoiceUnavailableReason:
      data.invoice === null
        ? 'Счёт ещё не сформирован: менеджер пока не подобрал товары поставщиков.'
        : null,
    nextAction,
    shippingGroups: buildShippingGroups(data.items),
  }
}
