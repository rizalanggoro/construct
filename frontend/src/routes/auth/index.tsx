import { useState } from 'react'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useAuth } from '@/stores'
import { Card, CardHeader, CardTitle, CardDescription, CardContent, CardFooter } from '@/components/ui/card'
import { FieldGroup, Field, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { ModeToggle } from '@/components/mode-toggle'
import { LogIn, Construction } from 'lucide-react'

export const Route = createFileRoute('/auth/')({
  component: AuthPage,
})

const devAccounts = [
  { label: 'Admin', email: 'admin@musashi.local', password: 'admin123' },
  { label: 'Manager', email: 'manager@musashi.local', password: 'admin123' },
  { label: 'Member', email: 'staff@musashi.local', password: 'staff123' },
]

function AuthPage() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const [email, setEmail] = useState('admin@musashi.local')
  const [password, setPassword] = useState('admin123')
  const [errorMsg, setErrorMsg] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)

  const loginWith = async (nextEmail: string, nextPassword: string) => {
    setEmail(nextEmail)
    setPassword(nextPassword)
    setErrorMsg('')
    setIsSubmitting(true)
    try {
      await login(nextEmail, nextPassword)
      navigate({ to: '/projects', replace: true })
    } catch (err: unknown) {
      const errorObj = err as { error?: { message?: string }; message?: string }
      const msg = errorObj?.error?.message || errorObj?.message || 'Gagal masuk: Periksa email dan kata sandi.'
      setErrorMsg(msg)
    } finally {
      setIsSubmitting(false)
    }
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    void loginWith(email, password)
  }

  return (
    <div className="relative flex min-h-screen w-full items-center justify-center bg-muted/40 p-4">
      <div className="absolute top-4 right-4">
        <ModeToggle />
      </div>
      <Card>
        <CardHeader>
          <div className="mx-auto mb-2 flex size-10 items-center justify-center rounded-lg bg-primary text-primary-foreground">
            <Construction className="size-5" />
          </div>
          <CardTitle>Manajemen Proyek</CardTitle>
          <CardDescription>
            Estimasi Biaya &amp; Manajemen Proyek Konstruksi
          </CardDescription>
        </CardHeader>

        <CardContent>
          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            {errorMsg && (
              <Alert variant="destructive">
                <AlertDescription>{errorMsg}</AlertDescription>
              </Alert>
            )}

            <FieldGroup>
              <Field>
                <FieldLabel htmlFor="auth-email">Email</FieldLabel>
                <Input
                  id="auth-email"
                  type="email"
                  placeholder="admin@musashi.local"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  autoComplete="email"
                  required
                />
              </Field>

              <Field>
                <FieldLabel htmlFor="auth-password">Kata Sandi</FieldLabel>
                <Input
                  id="auth-password"
                  type="password"
                  placeholder="••••••••"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  autoComplete="current-password"
                  required
                />
              </Field>
            </FieldGroup>

            <Button type="submit" disabled={isSubmitting}>
              <LogIn data-icon="inline-start" />
              {isSubmitting ? 'Memproses...' : 'Masuk'}
            </Button>
          </form>
        </CardContent>

        <CardFooter className="flex flex-col items-start gap-2">
          {import.meta.env.DEV ? (
            <>
              <span className="text-xs text-muted-foreground">
                Login cepat (development):
              </span>
              <div className="flex flex-wrap gap-2">
                {devAccounts.map((account) => (
                  <Button
                    key={account.email}
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={isSubmitting}
                    title={`${account.email} / ${account.password}`}
                    onClick={() => void loginWith(account.email, account.password)}
                  >
                    {account.label}
                  </Button>
                ))}
              </div>
            </>
          ) : (
            <>
              <span>Akun default admin:</span>
              <span className="font-mono text-[11px] text-foreground">
                admin@musashi.local / admin123
              </span>
            </>
          )}
        </CardFooter>
      </Card>
    </div>
  )
}

