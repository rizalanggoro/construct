import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { z } from 'zod'
import { AhspForm, ahspTabSchema, type AhspTab } from '@/components/ahsp'

const ahspNewSearchSchema = z.object({
  tab: ahspTabSchema.optional().default('informasi'),
})

export const Route = createFileRoute('/ahsp/new/')({
  component: AhspNewPage,
  validateSearch: ahspNewSearchSchema,
})

function AhspNewPage() {
  const navigate = useNavigate()
  const { tab } = Route.useSearch()

  const handleTabChange = (next: AhspTab) => {
    navigate({
      search: ((prev: any) => ({ ...prev, tab: next })) as any,
      replace: true,
    })
  }

  return <AhspForm tab={tab} onTabChange={handleTabChange} />
}
