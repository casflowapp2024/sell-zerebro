import { create } from "zustand";
import { inboxApi } from "@/lib/api/inbox";
import { ApiError } from "@/lib/api/client";
import type {
  ChannelFilter,
  ConversationContext,
  ConversationStatus,
  ConversationStatusFilter,
  InboxConversation,
  InboxMessage,
  InboxWSEvent,
} from "@/types/inbox";

interface InboxState {
  conversations: InboxConversation[];
  activeConvId: number | null;
  messages: InboxMessage[];
  activeContext: ConversationContext | null;

  statusFilter: ConversationStatusFilter;
  channelFilter: ChannelFilter;
  searchQuery: string;

  loadingConversations: boolean;
  loadingMessages: boolean;
  sending: boolean;
  wsConnected: boolean;
  error: string | null;

  setStatusFilter: (status: ConversationStatusFilter) => void;
  setChannelFilter: (channel: ChannelFilter) => void;
  setSearchQuery: (q: string) => void;
  setActiveConvId: (id: number | null) => void;
  setWsConnected: (connected: boolean) => void;
  clearError: () => void;

  loadConversations: (orgId: string) => Promise<void>;
  loadThread: (orgId: string, convId: number) => Promise<void>;
  sendText: (orgId: string, convId: number, body: string) => Promise<boolean>;
  sendMedia: (orgId: string, convId: number, file: File, caption?: string) => Promise<boolean>;
  toggleTakeover: (orgId: string, convId: number, next: boolean) => Promise<void>;
  changeStatus: (orgId: string, convId: number, status: ConversationStatus) => Promise<void>;
  handleWsEvent: (event: InboxWSEvent) => void;
}

export const selectTotalUnread = (s: InboxState): number =>
  s.conversations.reduce(
    (acc, c) => acc + (c.unread_count > 0 || c.status === "pending" ? 1 : 0),
    0
  );

export const selectFilteredConversations = (s: InboxState): InboxConversation[] => {
  const q = s.searchQuery.trim().toLowerCase();
  return s.conversations.filter((c) => {
    if (s.statusFilter !== "all" && c.status !== s.statusFilter) return false;
    if (s.channelFilter !== "all" && c.channel_type !== s.channelFilter) return false;
    if (q) {
      const hay = `${c.customer_name} ${c.customer_phone} ${c.last_message_preview}`.toLowerCase();
      if (!hay.includes(q)) return false;
    }
    return true;
  });
};

function upsertAndSort(
  list: InboxConversation[],
  updated: InboxConversation
): InboxConversation[] {
  const idx = list.findIndex((c) => c.id === updated.id);
  const next = idx === -1 ? [updated, ...list] : list.map((c) => (c.id === updated.id ? { ...c, ...updated } : c));
  return next.sort(
    (a, b) => new Date(b.last_message_at).getTime() - new Date(a.last_message_at).getTime()
  );
}

export const useInboxStore = create<InboxState>((set, get) => ({
  conversations: [],
  activeConvId: null,
  messages: [],
  activeContext: null,

  statusFilter: "all",
  channelFilter: "all",
  searchQuery: "",

  loadingConversations: false,
  loadingMessages: false,
  sending: false,
  wsConnected: false,
  error: null,

  setStatusFilter: (statusFilter) => set({ statusFilter }),
  setChannelFilter: (channelFilter) => set({ channelFilter }),
  setSearchQuery: (searchQuery) => set({ searchQuery }),
  setActiveConvId: (activeConvId) =>
    set((s) => ({
      activeConvId,
      conversations: activeConvId
        ? s.conversations.map((c) => (c.id === activeConvId ? { ...c, unread_count: 0 } : c))
        : s.conversations,
    })),
  setWsConnected: (wsConnected) => set({ wsConnected }),
  clearError: () => set({ error: null }),

  loadConversations: async (orgId) => {
    set({ loadingConversations: true, error: null });
    try {
      const conversations = await inboxApi.listConversations(orgId);
      set({ conversations, loadingConversations: false, error: null });
    } catch (err) {
      set({
        loadingConversations: false,
        error: err instanceof ApiError ? err.message : "No se pudieron cargar las conversaciones.",
      });
    }
  },

  loadThread: async (orgId, convId) => {
    set({ loadingMessages: true, error: null });
    try {
      const [messages, activeContext] = await Promise.all([
        inboxApi.listMessages(orgId, convId),
        inboxApi.getConversationContext(orgId, convId).catch(() => null),
      ]);
      if (get().activeConvId !== convId) return;
      set((s) => ({
        messages,
        activeContext,
        loadingMessages: false,
        conversations: s.conversations.map((c) =>
          c.id === convId ? { ...c, unread_count: 0 } : c
        ),
      }));
    } catch (err) {
      set({
        loadingMessages: false,
        error: err instanceof ApiError ? err.message : "No se pudo cargar el historial del chat.",
      });
    }
  },

  sendText: async (orgId, convId, body) => {
    set({ sending: true, error: null });
    try {
      const sent = await inboxApi.sendReply(orgId, convId, body);
      set((s) => {
        const exists = s.messages.some((m) => m.id === sent.id);
        return {
          sending: false,
          messages: s.activeConvId === convId && !exists ? [...s.messages, sent] : s.messages,
        };
      });
      return true;
    } catch (err) {
      set({
        sending: false,
        error: err instanceof ApiError ? err.message : "No se pudo enviar el mensaje.",
      });
      return false;
    }
  },

  sendMedia: async (orgId, convId, file, caption) => {
    set({ sending: true, error: null });
    try {
      const sent = await inboxApi.sendMedia(orgId, convId, file, caption);
      set((s) => {
        const exists = s.messages.some((m) => m.id === sent.id);
        return {
          sending: false,
          messages: s.activeConvId === convId && !exists ? [...s.messages, sent] : s.messages,
        };
      });
      return true;
    } catch (err) {
      set({
        sending: false,
        error: err instanceof ApiError ? err.message : "No se pudo enviar el archivo.",
      });
      return false;
    }
  },

  toggleTakeover: async (orgId, convId, next) => {
    try {
      const updated = await inboxApi.setTakeover(orgId, convId, next);
      set((s) => ({
        conversations: upsertAndSort(s.conversations, updated),
        activeContext:
          s.activeContext && s.activeContext.conversation.id === updated.id
            ? { ...s.activeContext, conversation: updated }
            : s.activeContext,
      }));
    } catch (err) {
      set({
        error: err instanceof ApiError ? err.message : "No se pudo cambiar el control del chat.",
      });
    }
  },

  changeStatus: async (orgId, convId, status) => {
    try {
      const updated = await inboxApi.setStatus(orgId, convId, status);
      set((s) => ({
        conversations: upsertAndSort(s.conversations, updated),
        activeContext:
          s.activeContext && s.activeContext.conversation.id === updated.id
            ? { ...s.activeContext, conversation: updated }
            : s.activeContext,
      }));
    } catch (err) {
      set({
        error: err instanceof ApiError ? err.message : "No se pudo actualizar el estado.",
      });
    }
  },

  handleWsEvent: (event) => {
    if (event.type === "message.created") {
      const msg = event.payload;
      set((s) => {
        if (s.activeConvId !== msg.conversation_id) return s;
        if (s.messages.some((m) => m.id === msg.id)) return s;
        return { messages: [...s.messages, msg] };
      });
      return;
    }

    if (event.type === "message.status_updated") {
      const st = event.payload;
      set((s) => {
        if (s.activeConvId !== st.conversation_id) return s;
        return {
          messages: s.messages.map((m) =>
            m.id === st.id
              ? {
                  ...m,
                  status: st.status,
                  error_code: st.error_code ?? m.error_code,
                  error_reason: st.error_reason ?? m.error_reason,
                }
              : m
          ),
        };
      });
      return;
    }

    if (event.type === "conversation.updated") {
      const conv = event.payload;
      set((s) => {
        const normalized: InboxConversation =
          s.activeConvId === conv.id ? { ...conv, unread_count: 0 } : conv;
        return {
          conversations: upsertAndSort(s.conversations, normalized),
          activeContext:
            s.activeContext && s.activeContext.conversation.id === conv.id
              ? { ...s.activeContext, conversation: normalized }
              : s.activeContext,
        };
      });
    }
  },
}));
