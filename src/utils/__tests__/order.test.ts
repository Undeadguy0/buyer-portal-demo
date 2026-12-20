import { describe, expect, it } from 'vitest'
import { formatRubles, resolveAssetUrl, sumMatchedKopecks } from '../money'
import { BASE_ORDER, getScenarioViewModel } from '../scenarios'

describe('money utilities', () => {
  it('sums matched items in integer kopecks to exact 13 178 600 (131 786 RUB)', () => {
    const sum = sumMatchedKopecks(BASE_ORDER.items)
    expect(sum).toBe(13178600)
    expect(sum).toBe(BASE_ORDER.totalKopecks)
  })

  it('excludes pending items from totals without treating them as zero-priced offers', () => {
    const pendingOnly = BASE_ORDER.items.filter((i) => i.status === 'pending')
    expect(pendingOnly).toHaveLength(1)
    expect(pendingOnly[0]?.id).toBe(10)
    expect(pendingOnly[0]?.unitPriceKopecks).toBeNull()
    expect(pendingOnly[0]?.lineTotalKopecks).toBeNull()
    expect(sumMatchedKopecks(pendingOnly)).toBe(0)
  })

  it('formats rubles with non-breaking spaces cleanly', () => {
    expect(formatRubles(13178600)).toBe('131\u00A0786\u00A0₽')
    expect(formatRubles(13178600, { alwaysShowKopecks: true })).toBe('131\u00A0786,00\u00A0₽')
    expect(formatRubles(148550)).toBe('1\u00A0485,50\u00A0₽')
  })

  it('resolves static asset URLs with BASE_URL safely', () => {
    expect(resolveAssetUrl('materials/invoice-demo.pdf', '/buyer-portal-demo/')).toBe(
      '/buyer-portal-demo/materials/invoice-demo.pdf',
    )
    expect(resolveAssetUrl('/materials/invoice-demo.pdf', '/')).toBe('/materials/invoice-demo.pdf')
  })
})

describe('order scenarios and status transitions', () => {
  it('builds default partial scenario matching exact order.json data', () => {
    const vm = getScenarioViewModel('partial')
    expect(vm.number).toBe('853933')
    expect(vm.matchedCount).toBe(9)
    expect(vm.pendingCount).toBe(1)
    expect(vm.totalCount).toBe(10)
    expect(vm.totalKopecks).toBe(13178600)
    expect(vm.isPreliminaryTotal).toBe(true)
    expect(vm.processingStage).toBe('sourcing')
    expect(vm.paymentStatus).toBe('unpaid')
    expect(vm.invoice?.relativePath).toBe('materials/invoice-demo.pdf')
  })

  it('builds received scenario with 0 matched items and no invoice', () => {
    const vm = getScenarioViewModel('received')
    expect(vm.matchedCount).toBe(0)
    expect(vm.pendingCount).toBe(10)
    expect(vm.totalKopecks).toBe(0)
    expect(vm.paymentStatus).toBe('not_issued')
    expect(vm.invoice).toBeNull()
    expect(vm.invoiceUnavailableReason).toBeTruthy()
  })

  it('builds ready scenario with all 10 items matched and final total 137 726 RUB', () => {
    const vm = getScenarioViewModel('ready')
    expect(vm.matchedCount).toBe(10)
    expect(vm.pendingCount).toBe(0)
    expect(vm.totalKopecks).toBe(13772600)
    expect(vm.isPreliminaryTotal).toBe(false)
    expect(vm.paymentStatus).toBe('unpaid')
    expect(vm.nextAction.requiresBuyerAction).toBe(true)
    expect(vm.invoice?.relativePath).toBe('materials/invoice-demo-full.pdf')
  })

  it('builds paid_shipping scenario with paid status and 2 shipping ETA groups (7 + 3 items)', () => {
    const vm = getScenarioViewModel('paid_shipping')
    expect(vm.matchedCount).toBe(10)
    expect(vm.paymentStatus).toBe('paid')
    expect(vm.processingStage).toBe('fulfillment')
    expect(vm.shippingGroups).toHaveLength(2)
    const counts = vm.shippingGroups.map((g) => g.itemCount).sort((a, b) => b - a)
    expect(counts).toEqual([7, 3])
    expect(vm.invoice?.relativePath).toBe('materials/invoice-demo-paid.pdf')
  })
})
