import { apiRequest } from "./client";
import type {
  ChannelFilter,
  ConversationContext,
  ConversationStatus,
  ConversationStatusFilter,
  InboxConversation,
  InboxMessage,
  WAChannelCheckResult,
  WAChannelConfig,
  WARule,
} from "@/types/inbox";

export const inboxApi = {
  getChannel: (orgId: string) =>
    apiRequest<WAChannelConfig>(`/orgs/${orgId}/whatsapp/channel`),

  saveChannel: (orgId: string, body: WAChannelConfig) =>
    apiRequest<WAChannelConfig>(`/orgs/${orgId}/whatsapp/channel`, {
      method: "PUT",
      body: JSON.stringify(body),
    }),

  verifyConnection: (orgId: string) =>
    apiRequest<WAChannelCheckResult>(`/orgs/${orgId}/whatsapp/channel/verify`, {
      method: "POST",
    }),

  listRules: (orgId: string) =>
    apiRequest<WARule[]>(`/orgs/${orgId}/whatsapp/rules`),

  createRule: (orgId: string, body: WARule) =>
    apiRequest<WARule>(`/orgs/${orgId}/whatsapp/rules`, {
      method: "POST",
      body: JSON.stringify(body),
    }),

  deleteRule: (orgId: string, ruleId: number) =>
    apiRequest<{ deleted: boolean }>(`/orgs/${orgId}/whatsapp/rules/${ruleId}`, {
      method: "DELETE",
    }),

  listConversations: (
    orgId: string,
    params?: {
      status?: ConversationStatusFilter;
      channel?: ChannelFilter;
      q?: string;
    }
  ) => {
    const qs = new URLSearchParams();
    if (params?.status && params.status !== "all") qs.set("status", params.status);
    if (params?.channel && params.channel !== "all") qs.set("channel", params.channel);
    if (params?.q?.trim()) qs.set("q", params.q.trim());
    const suffix = qs.toString() ? `?${qs.toString()}` : "";
    return apiRequest<InboxConversation[]>(
      `/orgs/${orgId}/whatsapp/conversations${suffix}`
    );
  },

  listMessages: (orgId: string, convId: number) =>
    apiRequest<InboxMessage[]>(
      `/orgs/${orgId}/whatsapp/conversations/${convId}/messages`
    ),

  getConversationContext: (orgId: string, convId: number) =>
    apiRequest<ConversationContext>(
      `/orgs/${orgId}/whatsapp/conversations/${convId}/context`
    ),

  sendReply: (orgId: string, convId: number, body: string) =>
    apiRequest<InboxMessage>(
      `/orgs/${orgId}/whatsapp/conversations/${convId}/messages`,
      {
        method: "POST",
        body: JSON.stringify({ body }),
      }
    ),

  sendMedia: (orgId: string, convId: number, file: File, caption?: string) => {
    const fd = new FormData();
    fd.append("file", file);
    if (caption?.trim()) fd.append("caption", caption.trim());
    return apiRequest<InboxMessage>(
      `/orgs/${orgId}/whatsapp/conversations/${convId}/media`,
      {
        method: "POST",
        body: fd,
      }
    );
  },

  setTakeover: (orgId: string, convId: number, isHumanTakeover: boolean) =>
    apiRequest<InboxConversation>(
      `/orgs/${orgId}/whatsapp/conversations/${convId}/takeover`,
      {
        method: "PATCH",
        body: JSON.stringify({ is_human_takeover: isHumanTakeover }),
      }
    ),

  setStatus: (orgId: string, convId: number, status: ConversationStatus) =>
    apiRequest<InboxConversation>(
      `/orgs/${orgId}/whatsapp/conversations/${convId}/status`,
      {
        method: "PATCH",
        body: JSON.stringify({ status }),
      }
    ),

  issueWSTicket: (orgId: string) =>
    apiRequest<{ ticket: string }>(`/orgs/${orgId}/ws/ticket`, {
      method: "POST",
    }),
};
