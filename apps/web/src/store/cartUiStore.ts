import { create } from "zustand";

export type CartSheetView = "items" | "info" | "payment";

interface CartUiState {
  isOpen: boolean;
  view: CartSheetView;
  open: (view?: CartSheetView) => void;
  close: () => void;
  setView: (view: CartSheetView) => void;
}

// Deliberately not persisted: a sheet left open across a page reload would be
// disorienting, unlike the cart's contents (cartStore), which should survive one.
export const useCartUiStore = create<CartUiState>((set) => ({
  isOpen: false,
  view: "items",
  open: (view = "items") => set({ isOpen: true, view }),
  close: () => set({ isOpen: false }),
  setView: (view) => set({ view }),
}));
