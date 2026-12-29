"use client";

import { Bot, Camera, MessageCircle, Search, User } from "lucide-react";
import type {
  ChannelFilter,
  ConversationStatusFilter,
  InboxConversation,
} from "@/types/inbox";

interface Props {
  conversations: InboxConversation[];
  activeConvId: number | null;
  statusFilter: ConversationStatusFilter;
  channelFilter: ChannelFilter;
  searchQuery: string;
  onSelect: (id: number) => void;
  onStatusFilter: (status: ConversationStatusFilter) => void;
  onChannelFilter: (channel: ChannelFilter) => void;
  onSearch: (q: string) => void;
}

const STATUS_TABS: [ConversationStatusFilter, string][] = [
  ["all", "Todas"],
  ["open", "Abiertas"],
  ["pending", "Pendientes"],
  ["resolved", "Resueltas"],
];

function formatRelativeTime(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return "";
  const now = new Date();
  const sameDay =
    date.getDate() === now.getDate() &&
    date.getMonth() === now.getMonth() &&
    date.getFullYear() === now.getFullYear();
  if (sameDay) {
    return date.toLocaleTimeString("es-CO", { hour: "2-digit", minute: "2-digit" });
  }
  return date.toLocaleDateString("es-CO", { day: "2-digit", month: "short" });
}

export function ConversationList({
  conversations,
  activeConvId,
  statusFilter,
  channelFilter,
  searchQuery,
  onSelect,
  onStatusFilter,
  onChannelFilter,
  onSearch,
}: Props) {
  return (
    <div className="flex flex-col border-r border-[var(--border)] bg-white min-h-0">
      <div className="p-3 border-b border-[var(--border)] space-y-2.5">
        <div className="relative">
          <Search className="h-3.5 w-3.5 text-[var(--muted-foreground)] absolute left-3 top-1/2 -translate-y-1/2" />
          <input
            value={searchQuery}
            onChange={(e) => onSearch(e.target.value)}
            placeholder="Buscar cliente o teléfono..."
            className="w-full rounded-xl border border-[var(--border)] bg-[var(--background)] pl-8 pr-3 py-1.5 text-xs focus:outline-none focus:ring-1 focus:ring-[var(--primary)]"
          />
        </div>

        <div className="flex items-center gap-1 overflow-x-auto">
          {STATUS_TABS.map(([id, label]) => (
            <button
              key={id}
              type="button"
              onClick={() => onStatusFilter(id)}
              className={`rounded-lg px-2 py-1 text-[11px] font-medium transition cursor-pointer shrink-0 ${
                statusFilter === id
                  ? "bg-emerald-50 text-[var(--primary)]"
                  : "text-[var(--muted-foreground)] hover:bg-[var(--muted)]"
              }`}
            >
              {label}
            </button>
          ))}
        </div>

        <div className="flex items-center gap-1">
          {(
            [
              ["all", "Todos"],
              ["whatsapp", "WhatsApp"],
              ["instagram", "Instagram"],
            ] as const
          ).map(([id, label]) => (
            <button
              key={id}
              type="button"
              onClick={() => onChannelFilter(id)}
              className={`rounded-md px-2 py-0.5 text-[10px] font-medium border transition cursor-pointer ${
                channelFilter === id
                  ? "border-[var(--primary)] bg-emerald-50/70 text-[var(--primary)]"
                  : "border-[var(--border)] text-[var(--muted-foreground)] hover:bg-[var(--muted)]"
              }`}
            >
              {label}
            </button>
          ))}
        </div>
      </div>

      <div className="flex-1 overflow-y-auto divide-y divide-[var(--border)]">
        {conversations.length === 0 ? (
          <p className="p-6 text-center text-xs text-[var(--muted-foreground)]">
            No hay conversaciones en esta vista.
          </p>
        ) : (
          conversations.map((c) => {
            const active = activeConvId === c.id;
            return (
              <button
                key={c.id}
                type="button"
                onClick={() => onSelect(c.id)}
                className={`w-full p-3.5 text-left transition cursor-pointer ${
                  active ? "bg-emerald-50/70" : "hover:bg-[var(--muted)]/40"
                }`}
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-1.5 min-w-0">
                    {c.channel_type === "instagram" ? (
                      <Camera className="h-3.5 w-3.5 text-pink-600 shrink-0" />
                    ) : (
                      <MessageCircle className="h-3.5 w-3.5 text-emerald-600 shrink-0" />
                    )}
                    <span className="text-sm font-semibold truncate">
                      {c.customer_name || c.customer_phone}
                    </span>
                  </div>
                  <span className="text-[10px] text-[var(--muted-foreground)] shrink-0">
                    {formatRelativeTime(c.last_message_at)}
                  </span>
                </div>

                <div className="mt-1 flex items-center justify-between gap-2">
                  <p className="text-xs text-[var(--muted-foreground)] truncate">
                    {c.last_message_preview}
                  </p>
                  <div className="flex items-center gap-1.5 shrink-0">
                    {c.is_human_takeover ? (
                      <User className="h-3.5 w-3.5 text-amber-600" aria-label="Atención humana" />
                    ) : (
                      <Bot className="h-3.5 w-3.5 text-emerald-600" aria-label="Bot / IA activo" />
                    )}
                    {c.unread_count > 0 && (
                      <span className="inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-[var(--primary)] px-1 text-[10px] font-semibold text-white">
                        {c.unread_count}
                      </span>
                    )}
                  </div>
                </div>
              </button>
            );
          })
        )}
      </div>
    </div>
  );
}
