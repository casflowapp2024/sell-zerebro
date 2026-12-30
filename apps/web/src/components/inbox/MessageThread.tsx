"use client";

import { useEffect, useRef } from "react";
import {
  AlertCircle,
  Check,
  CheckCheck,
  Clock,
  FileText,
  MapPin,
} from "lucide-react";
import type { InboxMessage, MessageDeliveryStatus } from "@/types/inbox";

interface Props {
  messages: InboxMessage[];
  loading: boolean;
}

function DeliveryTicks({
  status,
  errorReason,
}: {
  status: MessageDeliveryStatus;
  errorReason?: string;
}) {
  switch (status) {
    case "sending":
      return <Clock className="h-3 w-3 opacity-75" />;
    case "sent":
      return <Check className="h-3 w-3 opacity-80" />;
    case "delivered":
      return <CheckCheck className="h-3 w-3 opacity-80" />;
    case "read":
      return <CheckCheck className="h-3 w-3 text-sky-300" />;
    case "failed":
      return (
        <span
          title={errorReason || "Error de entrega"}
          className="inline-flex items-center gap-0.5 text-red-200"
        >
          <AlertCircle className="h-3 w-3" />
        </span>
      );
    default:
      return null;
  }
}

export function MessageThread({ messages, loading }: Props) {
  const bottomRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages.length]);

  if (loading) {
    return (
      <div className="flex-1 flex items-center justify-center text-xs text-[var(--muted-foreground)] bg-[var(--background)]">
        Cargando mensajes...
      </div>
    );
  }

  return (
    <div className="flex-1 overflow-y-auto p-5 space-y-2.5 bg-[var(--background)]">
      {messages.map((m) => {
        const isOut = m.direction === "outbound";
        const timeStr = new Date(m.created_at).toLocaleTimeString("es-CO", {
          hour: "2-digit",
          minute: "2-digit",
        });

        return (
          <div
            key={m.id}
            className={`max-w-[78%] rounded-2xl px-3.5 py-2.5 text-sm whitespace-pre-wrap shadow-xs ${
              isOut
                ? "ml-auto bg-[var(--primary)] text-white"
                : "bg-white border border-[var(--border)] text-[var(--foreground)]"
            }`}
          >
            {m.message_type === "image" && m.media_url && (
              <a
                href={m.media_url}
                target="_blank"
                rel="noopener noreferrer"
                className="block mb-1.5"
              >
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img
                  src={m.media_url}
                  alt={m.caption || "Imagen adjunta"}
                  className="max-h-64 rounded-xl object-cover border border-black/10"
                />
              </a>
            )}

            {m.message_type === "audio" && m.media_url && (
              <audio controls src={m.media_url} className="w-full max-w-[260px] mb-1.5" />
            )}

            {m.message_type === "document" && m.media_url && (
              <a
                href={m.media_url}
                target="_blank"
                rel="noopener noreferrer"
                className={`mb-1.5 flex items-center gap-2 rounded-xl px-3 py-2 text-xs font-medium ${
                  isOut
                    ? "bg-white/15 text-white hover:bg-white/25"
                    : "bg-[var(--muted)] text-[var(--foreground)] hover:opacity-80"
                }`}
              >
                <FileText className="h-4 w-4 shrink-0" />
                <span className="truncate">{m.media_filename || "Abrir documento"}</span>
              </a>
            )}

            {m.message_type === "video" && m.media_url && (
              <video
                controls
                src={m.media_url}
                className="max-h-64 rounded-xl mb-1.5 border border-black/10"
              />
            )}

            {m.message_type === "location" ? (
              <div className="flex items-start gap-1.5">
                <MapPin className="h-4 w-4 mt-0.5 shrink-0" />
                <p>{m.body}</p>
              </div>
            ) : m.media_url && !m.caption ? null : (
              m.body && <p>{m.body}</p>
            )}

            {m.status === "failed" && m.error_reason && (
              <p className="mt-1.5 rounded-lg bg-red-900/30 px-2 py-1 text-[11px] text-red-100">
                {m.error_reason}
              </p>
            )}

            <div className="mt-1 flex items-center justify-end gap-1.5 text-[10px] opacity-75">
              <span className="uppercase">{m.sender_type}</span>
              <span>·</span>
              <span>{timeStr}</span>
              {isOut && (
                <DeliveryTicks status={m.status} errorReason={m.error_reason} />
              )}
            </div>
          </div>
        );
      })}
      <div ref={bottomRef} />
    </div>
  );
}
