"use client";

import { useEffect, useRef } from "react";

interface Props {
  open: boolean;
  onClose: () => void;
  title: string;
  children: React.ReactNode;
}

/**
 * A bottom-anchored sheet that slides up over the page. Stays mounted (just
 * transformed off-screen) while closed, so a consumer like CartSheet never loses its
 * form state when the user minimizes and reopens it — that persistence is the whole
 * point of "minimize" rather than "close".
 *
 * Closes on: backdrop tap, Escape, or dragging the handle down more than 100px.
 * Known limitation: focus moves into the sheet on open and back out on close, but
 * Tab does not cycle within the sheet (no full focus trap) — acceptable for a
 * short-lived cart sheet, revisit if this pattern grows more dialogs.
 */
export function BottomSheet({ open, onClose, title, children }: Props) {
  const sheetRef = useRef<HTMLDivElement>(null);
  const previouslyFocused = useRef<HTMLElement | null>(null);
  const dragStartY = useRef<number | null>(null);

  useEffect(() => {
    if (!open) return;
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.body.style.overflow = previousOverflow;
    };
  }, [open]);

  useEffect(() => {
    if (!open) return;
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === "Escape") onClose();
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [open, onClose]);

  useEffect(() => {
    if (open) {
      previouslyFocused.current = document.activeElement as HTMLElement | null;
      sheetRef.current?.focus();
    } else {
      previouslyFocused.current?.focus();
    }
  }, [open]);

  function handlePointerDown(e: React.PointerEvent<HTMLDivElement>) {
    dragStartY.current = e.clientY;
    e.currentTarget.setPointerCapture(e.pointerId);
  }

  function handlePointerMove(e: React.PointerEvent<HTMLDivElement>) {
    if (dragStartY.current === null || !sheetRef.current) return;
    const delta = Math.max(0, e.clientY - dragStartY.current);
    sheetRef.current.style.transform = `translateY(${delta}px)`;
  }

  function handlePointerUp(e: React.PointerEvent<HTMLDivElement>) {
    if (dragStartY.current === null || !sheetRef.current) return;
    const delta = Math.max(0, e.clientY - dragStartY.current);
    dragStartY.current = null;
    sheetRef.current.style.transform = "";
    if (delta > 100) onClose();
  }

  return (
    <div
      className={`fixed inset-0 z-50 transition-opacity duration-200 ${
        open ? "opacity-100 pointer-events-auto" : "opacity-0 pointer-events-none"
      }`}
      aria-hidden={!open}
    >
      <div className="absolute inset-0 bg-black/45" onClick={onClose} />

      <div
        ref={sheetRef}
        role="dialog"
        aria-modal="true"
        aria-label={title}
        tabIndex={-1}
        className={`absolute bottom-0 inset-x-0 mx-auto flex w-full max-w-xl flex-col rounded-t-3xl bg-white shadow-2xl transition-transform duration-300 ease-out max-h-[85dvh] outline-none ${
          open ? "translate-y-0" : "translate-y-full"
        }`}
        style={{ paddingBottom: "env(safe-area-inset-bottom, 0px)" }}
        onClick={(e) => e.stopPropagation()}
      >
        <div
          className="flex shrink-0 cursor-grab touch-none justify-center pb-1 pt-2.5 active:cursor-grabbing"
          onPointerDown={handlePointerDown}
          onPointerMove={handlePointerMove}
          onPointerUp={handlePointerUp}
          onPointerCancel={handlePointerUp}
        >
          <div className="h-1.5 w-9 rounded-full bg-neutral-300" />
        </div>

        <div className="flex-1 overflow-y-auto overscroll-contain px-1">{children}</div>
      </div>
    </div>
  );
}
