import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  loginMutation,
  logoutMutation,
} from "@/api/@tanstack/react-query.gen";
import { refreshToken } from "@/api/sdk.gen";
import type { UserRole } from "@/api/types.gen";
import { create } from "zustand";

import { useActiveProjectStore } from "@/stores/active-project-store";

export const ACCESS_TOKEN_KEY = "musashi_access_token";

export interface SessionUser {
  id: string;
  email: string;
  name: string;
  role: UserRole;
}

interface AuthState {
  user: SessionUser | undefined;
  isAdmin: boolean;
  setSession: (user: SessionUser | undefined) => void;
}

export const useAuthStore = create<AuthState>()((set) => ({
  user: undefined,
  isAdmin: false,
  setSession: (user) => set({ user, isAdmin: user?.role === "admin" }),
}));

export function getAccessToken() {
  return localStorage.getItem(ACCESS_TOKEN_KEY);
}

export function setAccessToken(token: string) {
  localStorage.setItem(ACCESS_TOKEN_KEY, token);
}

export function clearAccessToken() {
  localStorage.removeItem(ACCESS_TOKEN_KEY);
}

export function decodeAccessToken(token: string | null): SessionUser | undefined {
  if (!token) return undefined;
  try {
    const payload = token.split(".")[1];
    if (!payload) return undefined;
    const base64 = payload.replace(/-/g, "+").replace(/_/g, "/");
    const json = atob(base64 + "=".repeat((4 - (base64.length % 4)) % 4));
    const claims = JSON.parse(json);
    if (!claims.sub || !claims.exp) return undefined;
    if (Date.now() >= claims.exp * 1000) return undefined;
    return {
      id: String(claims.sub),
      email: claims.email ?? "",
      name: claims.name ?? "",
      role: claims.role,
    };
  } catch {
    return undefined;
  }
}

export function isAuthRequest(request: Request) {
  return [
    "/auth/login",
    "/auth/refresh",
    "/auth/logout",
  ].some((path) => request.url.includes(path));
}

let refreshPromise: Promise<string | null> | null = null;

export function refreshAccess(): Promise<string | null> {
  if (!refreshPromise) {
    refreshPromise = (async () => {
      try {
        const { data, response } = await refreshToken();
        if (response?.ok && data?.access_token) {
          setAccessToken(data.access_token);
          return data.access_token;
        }
      } catch {
        // handled below
      }
      clearAccessToken();
      return null;
    })().finally(() => {
      refreshPromise = null;
    });
  }
  return refreshPromise;
}

export function useAuth() {
  const queryClient = useQueryClient();
  const { user, isAdmin } = useAuthStore();
  const loginMut = useMutation(loginMutation());
  const logoutMut = useMutation(logoutMutation());

  const login = async (email: string, pass: string) => {
    const res = await loginMut.mutateAsync({
      body: { email, password: pass },
    });
    if (!res?.access_token) {
      throw new Error("Gagal masuk: periksa email dan kata sandi.");
    }
    setAccessToken(res.access_token);
    useAuthStore.getState().setSession({
      id: res.id,
      email: res.email,
      name: res.name,
      role: res.role,
    });
    await queryClient.invalidateQueries();
  };

  const logout = async () => {
    try {
      await logoutMut.mutateAsync({});
    } finally {
      clearAccessToken();
      useActiveProjectStore.getState().clearActiveProject();
      useAuthStore.getState().setSession(undefined);
      await queryClient.invalidateQueries();
    }
  };

  const openLoginModal = () => {
    if (typeof window !== "undefined") {
      window.location.href = "/auth";
    }
  };

  return { user, isAdmin, login, logout, openLoginModal };
}
