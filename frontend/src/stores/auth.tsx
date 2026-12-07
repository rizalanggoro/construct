import { useMutation, useQueryClient } from "@tanstack/react-query";
import {
  loginMutation,
  logoutMutation,
} from "@/api/@tanstack/react-query.gen";
import { listWorkspaces, refreshToken } from "@/api/sdk.gen";
import type { UserRole } from "@/api/types.gen";
import { create } from "zustand";

import { useActiveProjectStore } from "@/stores/active-project-store";

export const ACCESS_TOKEN_KEY = "construct_access_token";
export const WORKSPACE_KEY = "construct_workspace_id";

export interface SessionUser {
  id: string;
  email: string;
  name: string;
  role: UserRole;
}

export interface WorkspaceInfo {
  id: string;
  name: string;
  role: "manager" | "member";
}

interface AuthState {
  user: SessionUser | undefined;
  /** True for the global admin role. */
  isAdmin: boolean;
  /** True for global admin or workspace manager — may edit workspace data. */
  canManage: boolean;
  workspaceId: string | undefined;
  workspaces: WorkspaceInfo[];
  setSession: (user: SessionUser | undefined) => void;
  setWorkspaces: (workspaces: WorkspaceInfo[]) => void;
  setActiveWorkspace: (workspaceId: string | undefined) => void;
}

function canManageWorkspace(
  user: SessionUser | undefined,
  workspaceId: string | undefined,
  workspaces: WorkspaceInfo[],
): boolean {
  if (!user) return false;
  if (user.role === "admin") return true;
  return workspaces.find((w) => w.id === workspaceId)?.role === "manager";
}

export const useAuthStore = create<AuthState>()((set, get) => ({
  user: undefined,
  isAdmin: false,
  canManage: false,
  workspaceId: typeof localStorage !== "undefined" ? (localStorage.getItem(WORKSPACE_KEY) ?? undefined) : undefined,
  workspaces: [],
  setSession: (user) => {
    const { workspaceId, workspaces } = get();
    set({
      user,
      isAdmin: user?.role === "admin",
      canManage: canManageWorkspace(user, workspaceId, workspaces),
    });
  },
  setWorkspaces: (workspaces) => {
    let workspaceId = get().workspaceId;
    if (!workspaces.some((w) => w.id === workspaceId)) {
      workspaceId = workspaces[0]?.id;
    }
    if (workspaceId) localStorage.setItem(WORKSPACE_KEY, workspaceId);
    else localStorage.removeItem(WORKSPACE_KEY);
    set({
      workspaces,
      workspaceId,
      canManage: canManageWorkspace(get().user, workspaceId, workspaces),
    });
  },
  setActiveWorkspace: (workspaceId) => {
    if (workspaceId) localStorage.setItem(WORKSPACE_KEY, workspaceId);
    else localStorage.removeItem(WORKSPACE_KEY);
    useActiveProjectStore.getState().clearActiveProject();
    set({
      workspaceId,
      canManage: canManageWorkspace(get().user, workspaceId, get().workspaces),
    });
  },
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

export function getActiveWorkspaceId() {
  return useAuthStore.getState().workspaceId;
}

export async function loadWorkspaces(): Promise<WorkspaceInfo[]> {
  const { data, response } = await listWorkspaces();
  if (!response?.ok || !data?.data) return [];
  const items: WorkspaceInfo[] = data.data.map((w) => ({
    id: String(w.id),
    name: w.name,
    role: w.role as WorkspaceInfo["role"],
  }));
  useAuthStore.getState().setWorkspaces(items);
  return items;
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
  const { user, canManage, isAdmin, workspaceId, workspaces } = useAuthStore();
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
    await loadWorkspaces();
    await queryClient.invalidateQueries();
  };

  const logout = async () => {
    try {
      await logoutMut.mutateAsync({});
    } finally {
      clearAccessToken();
      localStorage.removeItem(WORKSPACE_KEY);
      useActiveProjectStore.getState().clearActiveProject();
      useAuthStore.getState().setWorkspaces([]);
      useAuthStore.getState().setSession(undefined);
      await queryClient.invalidateQueries();
    }
  };

  const openLoginModal = () => {
    if (typeof window !== "undefined") {
      window.location.href = "/auth";
    }
  };

  return {
    user,
    canManage,
    isAdmin,
    workspaceId,
    workspaces,
    login,
    logout,
    openLoginModal,
  };
}
