import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Separator } from '@/components/ui/separator'
import { ModeToggle } from '@/components/mode-toggle'
import { useAuth } from '@/stores'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useState } from 'react'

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
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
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

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault()
    void loginWith(email, password)
  }

  return (
    <div className="relative flex min-h-screen w-full items-center justify-center bg-muted/40 p-4">
      <div className="absolute top-4 right-4">
        <ModeToggle />
      </div>

      <div className="flex w-full max-w-4xl flex-col gap-4">
        <Card className="grid gap-0 overflow-hidden p-0 md:grid-cols-2">
          <div className="flex flex-col">
            <CardHeader className="gap-1 p-8 pb-0 md:p-10 md:pb-0">
              <CardTitle className="text-2xl">Welcome back</CardTitle>
              <CardDescription>
                Login to your Project Management account
              </CardDescription>
            </CardHeader>

            <CardContent className="flex flex-1 flex-col gap-6 p-8 md:p-10">
              <form onSubmit={handleSubmit} className="flex flex-col gap-6">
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
                      placeholder="m@example.com"
                      value={email}
                      onChange={(event) => setEmail(event.target.value)}
                      autoComplete="email"
                      required
                    />
                  </Field>

                  <Field>
                    <FieldLabel htmlFor="auth-password">Password</FieldLabel>
                    <Input
                      id="auth-password"
                      type="password"
                      placeholder="••••••••"
                      value={password}
                      onChange={(event) => setPassword(event.target.value)}
                      autoComplete="current-password"
                      required
                    />
                  </Field>
                </FieldGroup>

                <Button type="submit" disabled={isSubmitting}>
                  {isSubmitting ? 'Memproses...' : 'Login'}
                </Button>
              </form>

              {import.meta.env.DEV && (
                <div className="flex flex-col gap-3">
                  <div className="flex items-center gap-3">
                    <Separator className="flex-1" />
                    <span className="text-xs text-muted-foreground">
                      Or continue with
                    </span>
                    <Separator className="flex-1" />
                  </div>
                  <div className="grid grid-cols-3 gap-3">
                    {devAccounts.map((account) => (
                      <Button
                        key={account.email}
                        type="button"
                        variant="outline"
                        disabled={isSubmitting}
                        title={`${account.email} / ${account.password}`}
                        onClick={() => void loginWith(account.email, account.password)}
                      >
                        {account.label}
                      </Button>
                    ))}
                  </div>
                </div>
              )}
            </CardContent>

          </div>

          <div className="relative hidden min-h-96 overflow-hidden bg-muted md:block">
            <img
              src="/auth-image.jpg"
              alt="Notebook, pen, and laptop on a work desk"
              className="absolute inset-0 size-full object-cover"
            />
          </div>
        </Card>

        <p className="text-center text-xs text-muted-foreground">
          By clicking continue, you agree to our Terms of Service and Privacy Policy.
        </p>
      </div>
    </div>
  )
}
