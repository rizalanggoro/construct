import {
  QueryCache,
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query";
import { RouterProvider, createRouter } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { IntlProvider } from "react-intl";
import { client } from "./api/client.gen";
import { ThemeProvider } from "./components/theme-provider";
import { Toaster, toast } from "./components/ui/toast";
import { getErrorMessage } from "./lib/error";
import "./index.css";
import { routeTree } from "./routeTree.gen";
import {
  clearAccessToken,
  decodeAccessToken,
  getAccessToken,
  getActiveWorkspaceId,
  isAuthRequest,
  refreshAccess,
  useAuthStore,
} from "./stores";

const clientConfig: Parameters<typeof client.setConfig>[0] = {
  credentials: "include",
};

if (import.meta.env.VITE_API_BASE_URL) {
  const rawBase = import.meta.env.VITE_API_BASE_URL.replace(/\/+$/, "");
  clientConfig.baseUrl = rawBase.endsWith("/api/v1")
    ? rawBase
    : `${rawBase}/api/v1`;
}

client.setConfig(clientConfig);

const retryRequests = new WeakMap<Request, Request>();

client.interceptors.request.use(async (request) => {
  if (!isAuthRequest(request)) {
    let token = getAccessToken();
    if (token && !decodeAccessToken(token)) {
      token = await refreshAccess();
    }
    if (token && !request.headers.has("Authorization")) {
      request.headers.set("Authorization", `Bearer ${token}`);
    }
    const workspaceId = getActiveWorkspaceId();
    if (workspaceId && !request.headers.has("X-Workspace-ID")) {
      request.headers.set("X-Workspace-ID", workspaceId);
    }
  }
  retryRequests.set(request, request.clone());
  return request;
});

client.interceptors.response.use(async (response, request, opts) => {
  const retry = retryRequests.get(request);
  retryRequests.delete(request);

  if (response.status !== 401 || isAuthRequest(request)) return response;

  const token = await refreshAccess();
  if (!token || !retry) {
    clearAccessToken();
    useAuthStore.getState().setSession(undefined);
    if (!window.location.pathname.startsWith("/auth")) {
      window.location.href = "/auth";
    }
    return response;
  }

  const headers = new Headers(retry.headers);
  headers.set("Authorization", `Bearer ${token}`);
  return await (opts.fetch ?? fetch)(new Request(retry, { headers }));
});

const queryClient = new QueryClient({
  queryCache: new QueryCache({
    onError: (error) => {
      toast.add({
        id: "query-error",
        type: "error",
        title: "Gagal memuat data",
        description: getErrorMessage(error),
      });
    },
  }),
  defaultOptions: { queries: { staleTime: 30_000, retry: 1 } },
});

const router = createRouter({ routeTree, defaultPreload: "intent" });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <IntlProvider locale="id" messages={{}}>
      <QueryClientProvider client={queryClient}>
        <ThemeProvider defaultTheme="system" storageKey="vite-ui-theme">
          <Toaster>
            <RouterProvider router={router} />
          </Toaster>
        </ThemeProvider>
      </QueryClientProvider>
    </IntlProvider>
  </StrictMode>,
);
