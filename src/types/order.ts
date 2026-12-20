export type OrderItemStatus = 'matched' | 'pending'

export type PaymentStatus = 'not_issued' | 'unpaid' | 'paid'

export type ProcessingStageId =
  | 'received'
  | 'sourcing'
  | 'offer_ready'
  | 'fulfillment'
  | 'completed'

export type DemoScenarioId = 'partial' | 'received' | 'ready' | 'paid_shipping'

export interface OrderPayer {
  name: string
  inn: string
  kpp: string
  address: string
  email: string
  isFictional: boolean
  note: string
}

export interface OrderInvoice {
  number: string
  filename: string
  /** Relative path under public/, resolved with import.meta.env.BASE_URL */
  relativePath: string
  isTraining: boolean
  isPreliminary: boolean
  note: string
  generator: 'original' | 'typst'
  /** Optional direct URLs when backed by the live Go API */
  downloadUrl?: string
  previewUrl?: string
}

export interface OrderItem {
  id: number
  clientName: string
  supplierName: string | null
  supplierSku: string | null
  quantity: number
  unit: string
  unitPriceKopecks: number | null
  lineTotalKopecks: number | null
  shippingEta: string | null
  status: OrderItemStatus
}

export interface RawOrderJson {
  number: string
  paymentStatus: 'unpaid' | 'paid'
  processedCount: number
  totalCount: number
  currency: string
  totalKopecks: number
  payer: OrderPayer
  invoice: {
    number: string
    filename: string
    url: string
    isTraining: boolean
    note: string
  }
  items: OrderItem[]
  processingNote: string
}

export interface ProcessingStep {
  id: ProcessingStageId
  order: number
  title: string
  shortDescription: string
  state: 'done' | 'current' | 'upcoming'
}

export interface NextActionCallout {
  requiresBuyerAction: boolean
  actorLabel: string
  title: string
  description: string
  tone: 'info' | 'warning' | 'action' | 'success'
}

export interface ShippingGroupSummary {
  etaLabel: string
  itemCount: number
  isPending: boolean
}

export interface OrderViewModel {
  scenarioId: DemoScenarioId
  scenarioLabel: string
  scenarioShortLabel: string
  scenarioHint: string
  number: string
  currency: string
  payer: OrderPayer
  items: OrderItem[]
  matchedCount: number
  pendingCount: number
  totalCount: number
  totalKopecks: number
  isPreliminaryTotal: boolean
  processingStage: ProcessingStageId
  processingStatusLabel: string
  processingStatusDescription: string
  steps: ProcessingStep[]
  paymentStatus: PaymentStatus
  paymentStatusLabel: string
  paymentStatusHint: string
  invoice: OrderInvoice | null
  invoiceUnavailableReason: string | null
  nextAction: NextActionCallout
  shippingGroups: ShippingGroupSummary[]
}
