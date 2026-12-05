import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import {
  Field,
  FieldError,
  FieldGroup,
  FieldLabel,
} from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Separator } from '@/components/ui/separator'
import { Spinner } from '@/components/ui/spinner'
import { ModeToggle } from '@/components/mode-toggle'
import { useAuth } from '@/stores'
import { zodResolver } from '@hookform/resolvers/zod'
import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { Controller, useForm } from 'react-hook-form'
import { z } from 'zod'

export const Route = createFileRoute('/auth/')({
  component: AuthPage,
})

const devAccounts = [
  { label: 'Admin', email: 'admin@musashi.local', password: 'admin123' },
  { label: 'Manager', email: 'manager@musashi.local', password: 'admin123' },
  { label: 'Member', email: 'staff@musashi.local', password: 'staff123' },
]

const formSchema = z.object({
  email: z
    .string()
    .trim()
    .min(1, 'Email wajib diisi.')
    .email('Email tidak valid.'),
  password: z.string().min(1, 'Password wajib diisi.'),
})

type FormValues = z.infer<typeof formSchema>

function AuthPage() {
  const { login } = useAuth()
  const navigate = useNavigate()

  const form = useForm<FormValues>({
    resolver: zodResolver(formSchema),
    defaultValues: { email: '', password: '' },
  })

  const {
    control,
    handleSubmit,
    reset,
    setError,
    formState: { errors, isSubmitting },
  } = form

  const onSubmit = async (values: FormValues) => {
    try {
      await login(values.email, values.password)
      navigate({ to: '/projects', replace: true })
    } catch (err: unknown) {
      const errorObj = err as { error?: { message?: string }; message?: string }
      setError('root', {
        message:
          errorObj?.error?.message ||
          errorObj?.message ||
          'Gagal masuk: Periksa email dan kata sandi.',
      })
    }
  }

  const handleDevLogin = (account: (typeof devAccounts)[number]) => {
    reset({ email: account.email, password: account.password })
    void handleSubmit(onSubmit)()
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
              <form
                onSubmit={handleSubmit(onSubmit)}
                className="flex flex-col gap-6"
              >
                {errors.root?.message && (
                  <Alert variant="destructive">
                    <AlertDescription>{errors.root.message}</AlertDescription>
                  </Alert>
                )}

                <FieldGroup>
                  <Controller
                    name="email"
                    control={control}
                    render={({ field, fieldState }) => (
                      <Field data-invalid={fieldState.invalid}>
                        <FieldLabel htmlFor={field.name}>Email</FieldLabel>
                        <Input
                          {...field}
                          id={field.name}
                          type="email"
                          placeholder="m@example.com"
                          autoComplete="email"
                          aria-invalid={fieldState.invalid}
                        />
                        {fieldState.invalid && (
                          <FieldError errors={[fieldState.error]} />
                        )}
                      </Field>
                    )}
                  />

                  <Controller
                    name="password"
                    control={control}
                    render={({ field, fieldState }) => (
                      <Field data-invalid={fieldState.invalid}>
                        <FieldLabel htmlFor={field.name}>Password</FieldLabel>
                        <Input
                          {...field}
                          id={field.name}
                          type="password"
                          placeholder="••••••••"
                          autoComplete="current-password"
                          aria-invalid={fieldState.invalid}
                        />
                        {fieldState.invalid && (
                          <FieldError errors={[fieldState.error]} />
                        )}
                      </Field>
                    )}
                  />
                </FieldGroup>

                <Button type="submit" disabled={isSubmitting}>
                  {isSubmitting ? (
                    <>
                      <Spinner data-icon="inline-start" />
                      Memproses...
                    </>
                  ) : (
                    'Login'
                  )}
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
                        onClick={() => handleDevLogin(account)}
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
