import { useEffect } from "react";
import {
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import {
  getMeOptions,
  loginMutation,
  logoutMutation,
} from "@/api/@tanstack/react-query.gen";
import type { User } from "@/api/types.gen";
import { create } from "zustand";

import { useActiveProjectStore } from "@/stores/active-project-store";

interface AuthState {
  user: User | undefined;
  isLoading: boolean;
  isAdmin: boolean;
  setSession: (user: User | undefined, isLoading: boolean) => void;
}

export const useAuthStore = create<AuthState>()((set) => ({
  user: undefined,
  isLoading: true,
  isAdmin: false,
  setSession: (user, isLoading) =>
    set({
      user,
      isLoading,
      isAdmin: user?.role === "admin",
    }),
}));

export function AuthBootstrap() {
  const { data: user, isLoading } = useQuery({
    ...getMeOptions(),
    retry: false,
  });
  const setSession = useAuthStore((state) => state.setSession);

  useEffect(() => {
    setSession(user, isLoading);
  }, [user, isLoading, setSession]);

  return null;
}

export function useAuth() {
  const queryClient = useQueryClient();
  const { user, isLoading, isAdmin } = useAuthStore();
  const loginMut = useMutation(loginMutation());
  const logoutMut = useMutation(logoutMutation());

  const login = async (email: string, pass: string) => {
    const res = await loginMut.mutateAsync({
      body: { email, password: pass },
    });
    if (res?.token) {
      localStorage.setItem("musashi_token", res.token);
    }
    await queryClient.invalidateQueries();
  };

  const logout = async () => {
    try {
      await logoutMut.mutateAsync({});
    } finally {
      localStorage.removeItem("musashi_token");
      useActiveProjectStore.getState().clearActiveProject();
      queryClient.removeQueries({ queryKey: getMeOptions().queryKey });
      await queryClient.invalidateQueries();
    }
  };

  const openLoginModal = () => {
    if (typeof window !== "undefined") {
      window.location.href = "/auth";
    }
  };

  return { user, isLoading, isAdmin, login, logout, openLoginModal };
}
