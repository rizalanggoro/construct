import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { IntlProvider } from 'react-intl'
import { RouterProvider, createRouter } from '@tanstack/react-router'
import { routeTree } from './routeTree.gen'
import { AuthBootstrap } from './stores'
import { ThemeProvider } from './components/theme-provider'
import { client } from './api/client.gen'
import './index.css'

const clientConfig: Parameters<typeof client.setConfig>[0] = {
  credentials: 'include',
}

if (import.meta.env.VITE_API_BASE_URL) {
  const rawBase = import.meta.env.VITE_API_BASE_URL.replace(/\/+$/, '')
  clientConfig.baseUrl = rawBase.endsWith('/api/v1') ? rawBase : `${rawBase}/api/v1`
}

client.setConfig(clientConfig)

client.interceptors.request.use((request) => {
  const token = localStorage.getItem('musashi_token')
  if (token && !request.headers.has('Authorization')) {
    request.headers.set('Authorization', `Bearer ${token}`)
  }
  return request
})

const queryClient = new QueryClient({
  defaultOptions: { queries: { staleTime: 30_000, retry: 1 } },
})

const router = createRouter({ routeTree, defaultPreload: 'intent' })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <IntlProvider locale="id" messages={{}}>
      <QueryClientProvider client={queryClient}>
        <ThemeProvider defaultTheme="system" storageKey="vite-ui-theme">
          <AuthBootstrap />
          <RouterProvider router={router} />
        </ThemeProvider>
      </QueryClientProvider>
    </IntlProvider>
  </StrictMode>,
)
