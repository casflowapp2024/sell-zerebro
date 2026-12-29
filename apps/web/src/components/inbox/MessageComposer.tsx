"use client";

import { useRef, useState } from "react";
import { AlertTriangle, Clock, Paperclip, Send, X } from "lucide-react";
import type { InboxConversation } from "@/types/inbox";

interface Props {
  conversation: InboxConversation;
  sending: boolean;
  onSendText: (body: string) => Promise<boolean>;
  onSendMedia: (file: File, caption: string) => Promise<boolean>;
}

function getWindowStatus(expiresAt?: string | null): {
  open: boolean;
  label: string;
} {
  if (!expiresAt) {
    return {
      open: false,
      label: "Sin mensaje entrante reciente. Ventana de 24h cerrada.",
    };
  }
  const ms = new Date(expiresAt).getTime() - Date.now();
  if (ms <= 0) {
    return {
      open: false,
      label:
        "Ventana de 24 horas de Meta expirada. Debes esperar un nuevo mensaje del cliente para enviar texto libre.",
    };
  }
  const hrs = Math.floor(ms / (1000 * 60 * 60));
  const mins = Math.floor((ms % (1000 * 60 * 60)) / (1000 * 60));
  return {
    open: true,
    label: `Ventana gratuita de 24h activa (${hrs}h ${mins}m restantes)`,
  };
}

export function MessageComposer({
  conversation,
  sending,
  onSendText,
  onSendMedia,
}: Props) {
  const [text, setText] = useState("");
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const windowInfo = getWindowStatus(conversation.session_window_expires_at);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!windowInfo.open || sending) return;

    if (selectedFile) {
      const ok = await onSendMedia(selectedFile, text.trim());
      if (ok) {
        setSelectedFile(null);
        setText("");
      }
      return;
    }

    if (!text.trim()) return;
    const ok = await onSendText(text.trim());
    if (ok) setText("");
  }

  return (
    <div className="border-t border-[var(--border)] bg-white">
      <div
        className={`flex items-center gap-2 px-4 py-1.5 text-[11px] border-b border-[var(--border)] ${
          windowInfo.open
            ? "bg-emerald-50/50 text-emerald-800"
            : "bg-amber-50 text-amber-900"
        }`}
      >
        {windowInfo.open ? (
          <Clock className="h-3.5 w-3.5 shrink-0" />
        ) : (
          <AlertTriangle className="h-3.5 w-3.5 shrink-0" />
        )}
        <span>{windowInfo.label}</span>
      </div>

      {selectedFile && (
        <div className="flex items-center justify-between gap-2 px-4 py-2 bg-[var(--muted)]/50 text-xs">
          <span className="truncate font-medium">
            Adjunto: {selectedFile.name} ({(selectedFile.size / 1024).toFixed(0)} KB)
          </span>
          <button
            type="button"
            onClick={() => setSelectedFile(null)}
            className="p-0.5 rounded hover:bg-black/10 cursor-pointer"
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </div>
      )}

      <form onSubmit={handleSubmit} className="flex items-center gap-2 p-3">
        <input
          ref={fileInputRef}
          type="file"
          accept="image/jpeg,image/png,image/webp,audio/ogg,audio/mpeg,audio/mp4,application/pdf,video/mp4"
          className="hidden"
          onChange={(e) => {
            const f = e.target.files?.[0] ?? null;
            if (f) setSelectedFile(f);
            e.target.value = "";
          }}
        />

        <button
          type="button"
          disabled={!windowInfo.open || sending}
          onClick={() => fileInputRef.current?.click()}
          title="Adjuntar imagen, audio o PDF"
          className="rounded-xl border border-[var(--border)] p-2 text-[var(--muted-foreground)] hover:bg-[var(--muted)] disabled:opacity-40 cursor-pointer"
        >
          <Paperclip className="h-4 w-4" />
        </button>

        <input
          value={text}
          disabled={!windowInfo.open || sending}
          onChange={(e) => setText(e.target.value)}
          placeholder={
            !windowInfo.open
              ? "Ventana de 24h cerrada..."
              : selectedFile
                ? "Agrega un comentario opcional..."
                : "Escribe una respuesta manual..."
          }
          className="flex-1 rounded-xl border border-[var(--border)] px-3.5 py-2 text-sm disabled:bg-[var(--muted)]/40"
        />

        <button
          type="submit"
          disabled={!windowInfo.open || sending || (!text.trim() && !selectedFile)}
          className="inline-flex items-center gap-1.5 rounded-xl bg-[var(--primary)] px-4 py-2 text-sm font-medium text-white disabled:opacity-40 cursor-pointer"
        >
          <Send className="h-4 w-4" />
          {sending ? "Enviando..." : "Enviar"}
        </button>
      </form>
    </div>
  );
}
