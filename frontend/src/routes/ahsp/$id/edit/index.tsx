import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { z } from 'zod'
import { AhspForm, ahspTabSchema, type AhspTab } from '@/components/ahsp'

const ahspEditSearchSchema = z.object({
  tab: ahspTabSchema.optional().default('informasi'),
})

export const Route = createFileRoute('/ahsp/$id/edit/')({
  component: AhspEditPage,
  validateSearch: ahspEditSearchSchema,
})

function AhspEditPage() {
  const { id } = Route.useParams()
  const navigate = useNavigate()
  const { tab } = Route.useSearch()

  const handleTabChange = (next: AhspTab) => {
    navigate({
      search: ((prev: any) => ({ ...prev, tab: next })) as any,
      replace: true,
    })
  }

  return <AhspForm id={id} tab={tab} onTabChange={handleTabChange} />
}
