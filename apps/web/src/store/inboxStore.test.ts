import { beforeEach, describe, expect, it } from "vitest";
import {
  selectFilteredConversations,
  selectTotalUnread,
  useInboxStore,
} from "./inboxStore";
import type { InboxConversation, InboxMessage } from "@/types/inbox";

const sampleConv = (overrides: Partial<InboxConversation> = {}): InboxConversation => ({
  id: 1,
  channel_type: "whatsapp",
  external_contact_id: "573001112233",
  customer_phone: "573001112233",
  customer_name: "Ana Pérez",
  status: "open",
  is_human_takeover: false,
  last_message_preview: "Hola",
  last_message_at: "2026-12-28T15:00:00Z",
  last_inbound_at: "2026-12-28T15:00:00Z",
  unread_count: 2,
  ...overrides,
});

const sampleMsg = (overrides: Partial<InboxMessage> = {}): InboxMessage => ({
  id: 10,
  conversation_id: 1,
  channel_type: "whatsapp",
  direction: "outbound",
  sender_type: "human",
  message_type: "text",
  body: "Tu pedido está listo",
  status: "sent",
  created_at: "2026-12-28T15:01:00Z",
  ...overrides,
});

describe("inboxStore", () => {
  beforeEach(() => {
    useInboxStore.setState({
      conversations: [],
      activeConvId: null,
      messages: [],
      activeContext: null,
      statusFilter: "all",
      channelFilter: "all",
      searchQuery: "",
      wsConnected: false,
      error: null,
    });
  });

  it("deduplicates message.created events and updates delivery status in place", () => {
    useInboxStore.setState({ activeConvId: 1, messages: [] });
    const msg = sampleMsg();

    useInboxStore.getState().handleWsEvent({
      type: "message.created",
      channel_type: "whatsapp",
      org_id: 1,
      conversation_id: 1,
      payload: msg,
    });
    // Duplicate delivery from REST + WS race
    useInboxStore.getState().handleWsEvent({
      type: "message.created",
      channel_type: "whatsapp",
      org_id: 1,
      conversation_id: 1,
      payload: msg,
    });

    expect(useInboxStore.getState().messages).toHaveLength(1);

    useInboxStore.getState().handleWsEvent({
      type: "message.status_updated",
      channel_type: "whatsapp",
      org_id: 1,
      conversation_id: 1,
      payload: { id: 10, conversation_id: 1, status: "read" },
    });

    expect(useInboxStore.getState().messages[0].status).toBe("read");
  });

  it("computes unread badge count independently of status filter and filters multi-channel", () => {
    useInboxStore.setState({
      conversations: [
        sampleConv({ id: 1, channel_type: "whatsapp", status: "open", unread_count: 1 }),
        sampleConv({ id: 2, channel_type: "instagram", status: "pending", unread_count: 0 }),
        sampleConv({ id: 3, channel_type: "whatsapp", status: "resolved", unread_count: 0 }),
      ],
      statusFilter: "resolved",
      channelFilter: "all",
    });

    expect(selectTotalUnread(useInboxStore.getState())).toBe(2);
    expect(selectFilteredConversations(useInboxStore.getState()).map((c) => c.id)).toEqual([3]);

    useInboxStore.getState().setStatusFilter("all");
    useInboxStore.getState().setChannelFilter("instagram");
    expect(selectFilteredConversations(useInboxStore.getState()).map((c) => c.id)).toEqual([2]);
  });
});
