export type ChannelType = "whatsapp" | "instagram";
export type ChannelFilter = "all" | ChannelType;
export type ConversationStatus = "open" | "pending" | "resolved";
export type ConversationStatusFilter = "all" | ConversationStatus;

export type MessageDirection = "inbound" | "outbound";
export type MessageSenderType = "customer" | "rule" | "ai" | "human";
export type MessageContentType =
  | "text"
  | "image"
  | "audio"
  | "document"
  | "video"
  | "location"
  | "sticker"
  | "template"
  | "system";

export type MessageDeliveryStatus =
  | "sending"
  | "sent"
  | "delivered"
  | "read"
  | "failed";

export interface WAChannelConfig {
  phone_number_id: string;
  waba_id?: string;
  display_phone?: string;
  access_token?: string;
  app_secret?: string;
  has_access_token?: boolean;
  access_token_masked?: string;
  has_app_secret?: boolean;
  webhook_verify_token: string;
  mode: "off" | "rules_only" | "hybrid" | "full_ai";
  welcome_message: string;
  out_of_hours_message: string;
  is_active: boolean;
}

export interface WAChannelCheckResult {
  connected: boolean;
  display_phone?: string;
  verified_name?: string;
  quality_rating?: string;
  phone_status?: string;
  webhook_subscribed?: boolean;
  error?: string;
}

export interface WARule {
  id?: number;
  name: string;
  trigger_type: "first_message" | "keyword";
  trigger_value: string;
  response_type: "text" | "storefront_cta" | "handoff_human";
  response_text: string;
  priority: number;
  is_active: boolean;
}

export interface InboxConversation {
  id: number;
  channel_type: ChannelType;
  external_contact_id: string;
  customer_phone: string;
  customer_name: string;
  customer_id?: number;
  status: ConversationStatus;
  is_human_takeover: boolean;
  last_message_preview: string;
  last_message_at: string;
  last_inbound_at?: string | null;
  session_window_expires_at?: string | null;
  unread_count: number;
}

export interface InboxMessage {
  id: number;
  conversation_id: number;
  channel_type: ChannelType;
  direction: MessageDirection;
  sender_type: MessageSenderType;
  message_type: MessageContentType;
  body: string;
  media_url?: string;
  media_mime?: string;
  media_filename?: string;
  caption?: string;
  status: MessageDeliveryStatus;
  error_code?: string;
  error_reason?: string;
  created_at: string;
}

export interface ContextCustomer {
  id: number;
  full_name: string;
  phone: string;
  email?: string;
  notes?: string;
}

export interface ContextOrder {
  id: number;
  public_code: string;
  status: string;
  payment_status: string;
  payment_method: string;
  fulfillment_type: string;
  delivery_zone_name?: string;
  delivery_address?: string;
  total: number;
  created_at: string;
}

export interface ConversationContext {
  conversation: InboxConversation;
  customer?: ContextCustomer;
  recent_orders: ContextOrder[];
}

export interface MessageStatusEventPayload {
  id: number;
  conversation_id: number;
  wa_message_id?: string;
  status: MessageDeliveryStatus;
  error_code?: string;
  error_reason?: string;
}

export type InboxWSEvent =
  | {
      type: "message.created";
      channel_type: ChannelType;
      org_id: number;
      conversation_id: number;
      payload: InboxMessage;
    }
  | {
      type: "message.status_updated";
      channel_type: ChannelType;
      org_id: number;
      conversation_id: number;
      payload: MessageStatusEventPayload;
    }
  | {
      type: "conversation.updated";
      channel_type: ChannelType;
      org_id: number;
      conversation_id: number;
      payload: InboxConversation;
    };
