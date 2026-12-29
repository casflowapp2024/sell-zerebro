"use client";

import { useEffect, useRef } from "react";
import { inboxApi } from "@/lib/api/inbox";
import { useInboxStore } from "@/store/inboxStore";
import type { InboxWSEvent } from "@/types/inbox";

const WS_BASE_URL_RAW = (
  process.env.NEXT_PUBLIC_WS_URL ||
  (process.env.NEXT_PUBLIC_API_URL
    ? process.env.NEXT_PUBLIC_API_URL.replace(/^http/, "ws")
    : "ws://localhost:8080")
)
  .trim()
  .replace(/\/+$/, "");

const BASE_DELAY = 1000;
const MAX_DELAY = 30_000;
const TICKET_RETRY_DELAY = 5000;
const CLOSE_CODE_TEARDOWN = 4000;

function resolveWSBaseUrl(): string {
  if (typeof window === "undefined") return WS_BASE_URL_RAW;
  if (
    window.location.protocol === "https:" &&
    WS_BASE_URL_RAW.startsWith("ws://")
  ) {
    return `wss://${WS_BASE_URL_RAW.slice("ws://".length)}`;
  }
  return WS_BASE_URL_RAW;
}

/**
 * Maintains a persistent per-organization WebSocket connection to `apps/api`
 * using single-use short-lived tickets and generation-guarded reconnection.
 */
export function useInboxSocket(orgId: string | undefined) {
  const wsRef = useRef<WebSocket | null>(null);
  const retryCount = useRef(0);
  const retryTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const genRef = useRef(0);

  const setWsConnected = useInboxStore((s) => s.setWsConnected);
  const handleWsEvent = useInboxStore((s) => s.handleWsEvent);
  const loadConversations = useInboxStore((s) => s.loadConversations);

  const setWsConnectedRef = useRef(setWsConnected);
  const handleWsEventRef = useRef(handleWsEvent);
  const loadConversationsRef = useRef(loadConversations);

  useEffect(() => {
    setWsConnectedRef.current = setWsConnected;
    handleWsEventRef.current = handleWsEvent;
    loadConversationsRef.current = loadConversations;
  }, [setWsConnected, handleWsEvent, loadConversations]);

  useEffect(() => {
    if (!orgId) return;

    const gen = ++genRef.current;
    const isStale = () => genRef.current !== gen;

    const clearRetry = () => {
      if (retryTimer.current) {
        clearTimeout(retryTimer.current);
        retryTimer.current = null;
      }
    };

    const scheduleRetry = (delay: number) => {
      if (isStale()) return;
      clearRetry();
      retryTimer.current = setTimeout(() => {
        retryTimer.current = null;
        if (isStale()) return;
        connect();
      }, delay);
    };

    const scheduleBackoffRetry = () => {
      const delay = Math.min(BASE_DELAY * 2 ** retryCount.current, MAX_DELAY);
      retryCount.current += 1;
      scheduleRetry(delay);
    };

    const connect = () => {
      if (isStale()) return;
      const existing = wsRef.current;
      if (
        existing &&
        (existing.readyState === WebSocket.OPEN ||
          existing.readyState === WebSocket.CONNECTING)
      ) {
        return;
      }

      inboxApi
        .issueWSTicket(orgId)
        .then(({ ticket }) => {
          if (isStale()) return;

          const url = `${resolveWSBaseUrl()}/ws?ticket=${encodeURIComponent(ticket)}`;
          let ws: WebSocket;
          try {
            ws = new WebSocket(url);
          } catch {
            scheduleBackoffRetry();
            return;
          }

          wsRef.current = ws;

          ws.onopen = () => {
            if (isStale()) {
              ws.close(CLOSE_CODE_TEARDOWN, "superseded");
              return;
            }
            retryCount.current = 0;
            setWsConnectedRef.current(true);
          };

          ws.onmessage = (evt) => {
            if (isStale()) return;
            try {
              const lines = (evt.data as string).split("\n");
              for (const line of lines) {
                if (!line.trim()) continue;
                handleWsEventRef.current(JSON.parse(line) as InboxWSEvent);
              }
            } catch {
              // ignore malformed frames
            }
          };

          ws.onclose = (evt) => {
            if (wsRef.current === ws) wsRef.current = null;
            if (isStale()) return;
            setWsConnectedRef.current(false);
            if (evt.code === CLOSE_CODE_TEARDOWN) return;
            scheduleBackoffRetry();
          };
        })
        .catch(() => {
          if (isStale()) return;
          scheduleRetry(TICKET_RETRY_DELAY);
        });
    };

    const reconnectNow = () => {
      if (isStale()) return;
      if (document.visibilityState !== "visible") return;
      if (wsRef.current?.readyState === WebSocket.OPEN) return;
      retryCount.current = 0;
      clearRetry();
      connect();
    };

    document.addEventListener("visibilitychange", reconnectNow);
    window.addEventListener("online", reconnectNow);

    // Hydrate unread badge across the dashboard on mount.
    void loadConversationsRef.current(orgId);
    connect();

    return () => {
      genRef.current += 1;
      document.removeEventListener("visibilitychange", reconnectNow);
      window.removeEventListener("online", reconnectNow);
      clearRetry();
      if (wsRef.current) {
        wsRef.current.close(CLOSE_CODE_TEARDOWN, "cleanup");
        wsRef.current = null;
      }
      setWsConnectedRef.current(false);
    };
  }, [orgId]);
}
