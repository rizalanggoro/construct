import { createIntl } from 'react-intl'

export { cn } from 'cn'

// Single source of number formatting config, usable from React and plain modules.
export const intl = createIntl({ locale: 'id', messages: {} })

function formatCurrency(value: number): string {
  return intl.formatNumber(value, {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  })
}

export function formatRupiah(value: string | number | null | undefined): string {
  if (value === null || value === undefined || value === '') return formatCurrency(0)
  const num = typeof value === 'string' ? Number.parseInt(value, 10) : value
  if (Number.isNaN(num)) return formatCurrency(0)
  return formatCurrency(num)
}

export function formatDecimal(value: string | number | null | undefined): string {
  if (value === null || value === undefined || value === '') return '0,00'
  const num = typeof value === 'string' ? Number.parseFloat(value.replace(',', '.')) : value
  if (Number.isNaN(num)) return '0,00'
  return intl.formatNumber(num, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
}
