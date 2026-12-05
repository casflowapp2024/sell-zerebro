import { create } from "zustand";
import { authApi } from "@/lib/api/zerebro";
import type { User } from "@/types/zerebro";

interface AuthState {
  user: User | null;
  loading: boolean;
  setUser: (user: User | null) => void;
  fetchMe: () => Promise<User | null>;
  logout: () => Promise<void>;
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  loading: true,
  setUser: (user) => set({ user, loading: false }),
  fetchMe: async () => {
    set({ loading: true });
    try {
      const res = await authApi.me();
      set({ user: res.user, loading: false });
      return res.user;
    } catch {
      set({ user: null, loading: false });
      return null;
    }
  },
  logout: async () => {
    await authApi.logout().catch(() => {});
    set({ user: null, loading: false });
  },
}));
