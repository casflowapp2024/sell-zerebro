import { create } from "zustand";
import { orgApi } from "@/lib/api/zerebro";
import type { Organization, StorefrontConfig } from "@/types/zerebro";

interface OrgState {
  orgs: Organization[];
  currentOrg: Organization | null;
  storefront: StorefrontConfig | null;
  loading: boolean;
  fetchOrgs: () => Promise<Organization[]>;
  loadOrgContext: (orgId: number | string) => Promise<void>;
  setStorefront: (cfg: StorefrontConfig) => void;
  setCurrentOrg: (org: Organization) => void;
}

export const useOrgStore = create<OrgState>((set) => ({
  orgs: [],
  currentOrg: null,
  storefront: null,
  loading: false,
  fetchOrgs: async () => {
    set({ loading: true });
    try {
      const orgs = await orgApi.list();
      set({ orgs, loading: false });
      return orgs;
    } catch {
      set({ loading: false });
      return [];
    }
  },
  loadOrgContext: async (orgId) => {
    set({ loading: true });
    try {
      const [org, sf] = await Promise.all([
        orgApi.get(orgId),
        orgApi.getStorefront(orgId),
      ]);
      set({ currentOrg: org, storefront: sf, loading: false });
    } catch {
      set({ loading: false });
    }
  },
  setStorefront: (storefront) => set({ storefront }),
  setCurrentOrg: (currentOrg) => set({ currentOrg }),
}));
