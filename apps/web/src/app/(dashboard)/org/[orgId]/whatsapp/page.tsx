"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { Bot, MessageSquare, Plug, Send, Sparkles, Trash2, User } from "lucide-react";
import { apiRequest, ApiError } from "@/lib/api/client";

type ViewMode = "inbox" | "rules" | "connection";

interface WAChannel {
  phone_number_id: string;
  waba_id?: string;
  display_phone?: string;
  access_token: string;
  webhook_verify_token: string;
  mode: "off" | "rules_only" | "hybrid" | "full_ai";
  welcome_message: string;
  out_of_hours_message: string;
  is_active: boolean;
}

interface WARule {
  id?: number;
  name: string;
  trigger_type: "first_message" | "keyword";
  trigger_value: string;
  response_type: "text" | "storefront_cta" | "handoff_human";
  response_text: string;
  priority: number;
  is_active: boolean;
}

interface Conversation {
  id: number;
  customer_phone: string;
  customer_name: string;
  is_human_takeover: boolean;
  last_message_preview: string;
  last_message_at: string;
  unread_count: number;
}

interface WAMessage {
  id: number;
  direction: "inbound" | "outbound";
  sender_type: "customer" | "rule" | "ai" | "human";
  body: string;
  created_at: string;
}

export default function WhatsAppAdminPage() {
  const params = useParams<{ orgId: string }>();
  const [view, setView] = useState<ViewMode>("inbox");

  // Inbox state
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [activeConvId, setActiveConvId] = useState<number | null>(null);
  const [messages, setMessages] = useState<WAMessage[]>([]);
  const [replyText, setReplyText] = useState("");

  // Rules state
  const [rules, setRules] = useState<WARule[]>([]);
  const [newRule, setNewRule] = useState<WARule>({
    name: "",
    trigger_type: "keyword",
    trigger_value: "menu, carta, catalogo",
    response_type: "storefront_cta",
    response_text: "¡Hola! Aquí puedes ver nuestro catálogo completo y hacer tu pedido:",
    priority: 0,
    is_active: true,
  });

  // Channel state
  const [channel, setChannel] = useState<WAChannel>({
    phone_number_id: "",
    waba_id: "",
    display_phone: "",
    access_token: "",
    webhook_verify_token: "zerebro-verify-token",
    mode: "rules_only",
    welcome_message: "¡Hola! Bienvenido a nuestra tienda. Aquí puedes ver nuestro menú y pedir en línea:",
    out_of_hours_message: "¡Hola! En este momento estamos cerrados. Te responderemos apenas abramos.",
    is_active: true,
  });
  const [notice, setNotice] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    Promise.all([
      apiRequest<Conversation[]>(`/orgs/${params.orgId}/whatsapp/conversations`).catch(() => []),
      apiRequest<WARule[]>(`/orgs/${params.orgId}/whatsapp/rules`).catch(() => []),
      apiRequest<WAChannel>(`/orgs/${params.orgId}/whatsapp/channel`).catch(() => null),
    ]).then(([convs, rls, ch]) => {
      if (!active) return;
      setConversations(convs);
      setRules(rls);
      if (ch) setChannel(ch);
    });
    return () => {
      active = false;
    };
  }, [params.orgId]);

  useEffect(() => {
    if (!activeConvId) return;
    let active = true;
    apiRequest<WAMessage[]>(`/orgs/${params.orgId}/whatsapp/conversations/${activeConvId}/messages`)
      .then((list) => {
        if (active) setMessages(list);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [params.orgId, activeConvId]);

  const activeConv = conversations.find((c) => c.id === activeConvId) ?? null;

  async function handleSaveChannel(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setNotice(null);
    try {
      const saved = await apiRequest<WAChannel>(`/orgs/${params.orgId}/whatsapp/channel`, {
        method: "PUT",
        body: JSON.stringify(channel),
      });
      setChannel(saved);
      setNotice("Canal de Meta WhatsApp Cloud API guardado correctamente.");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo guardar el canal.");
    }
  }

  async function handleCreateRule(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      const created = await apiRequest<WARule>(`/orgs/${params.orgId}/whatsapp/rules`, {
        method: "POST",
        body: JSON.stringify(newRule),
      });
      setRules((prev) => [...prev, created]);
      setNewRule({ ...newRule, name: "", trigger_value: "" });
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo crear la regla.");
    }
  }

  async function handleSendReply(e: React.FormEvent) {
    e.preventDefault();
    if (!activeConvId || !replyText.trim()) return;
    try {
      const sent = await apiRequest<WAMessage>(
        `/orgs/${params.orgId}/whatsapp/conversations/${activeConvId}/messages`,
        { method: "POST", body: JSON.stringify({ body: replyText.trim() }) }
      );
      setMessages((prev) => [...prev, sent]);
      setReplyText("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo enviar el mensaje.");
    }
  }

  async function toggleTakeover() {
    if (!activeConv) return;
    const updated = await apiRequest<Conversation>(
      `/orgs/${params.orgId}/whatsapp/conversations/${activeConv.id}/takeover`,
      { method: "PATCH", body: JSON.stringify({ is_human_takeover: !activeConv.is_human_takeover }) }
    );
    setConversations((prev) => prev.map((c) => (c.id === updated.id ? updated : c)));
  }

  return (
    <div className="max-w-6xl mx-auto">
      <div className="mb-4">
        <h1 className="text-2xl font-semibold tracking-tight">WhatsApp Business (Directo)</h1>
        <p className="text-sm text-[var(--muted-foreground)]">
          Conectado directo a Meta Cloud API sin Chatwoot. Combina reglas costo $0 con tu agente IA.
        </p>
      </div>

      {/* Inline view bar */}
      <div className="flex items-center gap-5 border-b border-[var(--border)] pb-3 mb-6">
        {(
          [
            ["inbox", `Bandeja (${conversations.length})`, MessageSquare],
            ["rules", `Reglas automáticas (${rules.length})`, Sparkles],
            ["connection", "Conexión Meta Cloud API", Plug],
          ] as const
        ).map(([id, label, Icon]) => {
          const active = view === id;
          return (
            <button
              key={id}
              type="button"
              onClick={() => setView(id)}
              className={`flex items-center gap-1.5 text-sm transition cursor-pointer ${
                active
                  ? "text-[var(--foreground)] font-medium"
                  : "text-[var(--muted-foreground)] hover:opacity-80"
              }`}
            >
              <Icon className={`h-4 w-4 ${active ? "text-[var(--primary)]" : "opacity-60"}`} />
              {label}
            </button>
          );
        })}
      </div>

      {notice && <div className="mb-4 rounded-xl bg-emerald-50 px-4 py-3 text-sm text-emerald-800">{notice}</div>}
      {error && <div className="mb-4 rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>}

      {view === "inbox" ? (
        <div className="grid md:grid-cols-[300px_1fr] rounded-2xl border border-[var(--border)] bg-white overflow-hidden min-h-[520px]">
          <div className="border-r border-[var(--border)] divide-y divide-[var(--border)] overflow-y-auto">
            {conversations.length === 0 ? (
              <p className="p-6 text-center text-xs text-[var(--muted-foreground)]">
                Aún no hay conversaciones. Configura tu canal en <strong>Conexión Meta Cloud API</strong>.
              </p>
            ) : (
              conversations.map((c) => (
                <button
                  key={c.id}
                  type="button"
                  onClick={() => setActiveConvId(c.id)}
                  className={`w-full p-3.5 text-left transition cursor-pointer ${
                    activeConvId === c.id ? "bg-emerald-50/70" : "hover:bg-[var(--muted)]/40"
                  }`}
                >
                  <div className="flex items-center justify-between">
                    <span className="text-sm font-semibold truncate">
                      {c.customer_name || c.customer_phone}
                    </span>
                    {c.is_human_takeover ? (
                      <User className="h-3.5 w-3.5 text-amber-600" />
                    ) : (
                      <Bot className="h-3.5 w-3.5 text-emerald-600" />
                    )}
                  </div>
                  <p className="mt-0.5 text-xs text-[var(--muted-foreground)] truncate">
                    {c.last_message_preview}
                  </p>
                </button>
              ))
            )}
          </div>

          <div className="flex flex-col">
            {!activeConv ? (
              <div className="flex-1 flex items-center justify-center text-sm text-[var(--muted-foreground)]">
                Selecciona una conversación para ver el historial y responder.
              </div>
            ) : (
              <>
                <div className="flex items-center justify-between border-b border-[var(--border)] px-5 py-3">
                  <div>
                    <p className="text-sm font-semibold">
                      {activeConv.customer_name || activeConv.customer_phone}
                    </p>
                    <p className="text-xs text-[var(--muted-foreground)]">{activeConv.customer_phone}</p>
                  </div>
                  <button
                    type="button"
                    onClick={() => void toggleTakeover()}
                    className="rounded-lg border border-[var(--border)] px-3 py-1.5 text-xs font-medium hover:bg-[var(--muted)] cursor-pointer"
                  >
                    {activeConv.is_human_takeover ? "Reactivar bot/reglas" : "Tomar control humano"}
                  </button>
                </div>

                <div className="flex-1 overflow-y-auto p-5 space-y-2.5 bg-[var(--background)]">
                  {messages.map((m) => (
                    <div
                      key={m.id}
                      className={`max-w-[78%] rounded-2xl px-3.5 py-2 text-sm whitespace-pre-wrap ${
                        m.direction === "outbound"
                          ? "ml-auto bg-[var(--primary)] text-white"
                          : "bg-white border border-[var(--border)]"
                      }`}
                    >
                      <p>{m.body}</p>
                      <p className="mt-1 text-[10px] opacity-70 uppercase">{m.sender_type}</p>
                    </div>
                  ))}
                </div>

                <form
                  onSubmit={handleSendReply}
                  className="flex gap-2 border-t border-[var(--border)] p-3 bg-white"
                >
                  <input
                    value={replyText}
                    onChange={(e) => setReplyText(e.target.value)}
                    placeholder="Escribe una respuesta manual..."
                    className="flex-1 rounded-xl border border-[var(--border)] px-3.5 py-2 text-sm"
                  />
                  <button
                    type="submit"
                    className="inline-flex items-center gap-1.5 rounded-xl bg-[var(--primary)] px-4 py-2 text-sm font-medium text-white cursor-pointer"
                  >
                    <Send className="h-4 w-4" /> Enviar
                  </button>
                </form>
              </>
            )}
          </div>
        </div>
      ) : view === "rules" ? (
        <div className="grid gap-6 lg:grid-cols-2 items-start">
          <form
            onSubmit={handleCreateRule}
            className="rounded-2xl border border-[var(--border)] bg-white p-5 space-y-3"
          >
            <h2 className="text-base font-semibold">Nueva regla automática (Costo IA: $0)</h2>
            <input
              required
              placeholder="Nombre (ej: Enviar link del menú)"
              value={newRule.name}
              onChange={(e) => setNewRule({ ...newRule, name: e.target.value })}
              className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
            />
            <div className="grid grid-cols-2 gap-2">
              <select
                value={newRule.trigger_type}
                onChange={(e) =>
                  setNewRule({ ...newRule, trigger_type: e.target.value as WARule["trigger_type"] })
                }
                className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm bg-white"
              >
                <option value="keyword">Cuando escriban palabras clave</option>
                <option value="first_message">Primer mensaje del cliente</option>
              </select>
              <select
                value={newRule.response_type}
                onChange={(e) =>
                  setNewRule({ ...newRule, response_type: e.target.value as WARule["response_type"] })
                }
                className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm bg-white"
              >
                <option value="storefront_cta">Texto + Link a mi tienda</option>
                <option value="text">Solo texto</option>
                <option value="handoff_human">Pasar a humano</option>
              </select>
            </div>
            {newRule.trigger_type === "keyword" && (
              <input
                required
                placeholder="Palabras clave separadas por coma (ej: menu, precio, carta)"
                value={newRule.trigger_value}
                onChange={(e) => setNewRule({ ...newRule, trigger_value: e.target.value })}
                className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
              />
            )}
            <textarea
              required
              rows={3}
              placeholder="Respuesta que enviará WhatsApp..."
              value={newRule.response_text}
              onChange={(e) => setNewRule({ ...newRule, response_text: e.target.value })}
              className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
            />
            <button
              type="submit"
              className="rounded-xl bg-[var(--primary)] px-4 py-2 text-sm font-medium text-white cursor-pointer"
            >
              Crear regla
            </button>
          </form>

          <div className="rounded-2xl border border-[var(--border)] bg-white divide-y divide-[var(--border)]">
            {rules.map((r) => (
              <div key={r.id} className="p-4 flex items-start justify-between gap-3">
                <div>
                  <p className="text-sm font-semibold">{r.name}</p>
                  <p className="text-xs text-[var(--muted-foreground)]">
                    Disparador: <strong>{r.trigger_type}</strong> {r.trigger_value && `(${r.trigger_value})`} · Acción: <strong>{r.response_type}</strong>
                  </p>
                  <p className="mt-1 text-xs">{r.response_text}</p>
                </div>
                <button
                  type="button"
                  onClick={async () => {
                    if (!r.id) return;
                    await apiRequest(`/orgs/${params.orgId}/whatsapp/rules/${r.id}`, { method: "DELETE" });
                    setRules((prev) => prev.filter((item) => item.id !== r.id));
                  }}
                  className="text-red-500 p-1 rounded hover:bg-red-50 cursor-pointer"
                >
                  <Trash2 className="h-4 w-4" />
                </button>
              </div>
            ))}
            {rules.length === 0 && (
              <p className="p-6 text-center text-xs text-[var(--muted-foreground)]">
                Aún no tienes reglas creadas.
              </p>
            )}
          </div>
        </div>
      ) : (
        <form
          onSubmit={handleSaveChannel}
          className="max-w-2xl rounded-2xl border border-[var(--border)] bg-white p-6 space-y-4"
        >
          <h2 className="text-base font-semibold">Credenciales Meta WhatsApp Cloud API</h2>
          <p className="text-xs text-[var(--muted-foreground)]">
            Apunta tu webhook en Meta Developers a{" "}
            <code className="rounded bg-[var(--muted)] px-1.5 py-0.5">
              https://api.{process.env.NEXT_PUBLIC_ROOT_DOMAIN ?? "zerebro.com"}/webhooks/whatsapp
            </code>
          </p>

          <div className="grid sm:grid-cols-2 gap-3">
            <input
              required
              placeholder="Phone Number ID"
              value={channel.phone_number_id}
              onChange={(e) => setChannel({ ...channel, phone_number_id: e.target.value })}
              className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
            />
            <input
              placeholder="Número visible (+57 300...)"
              value={channel.display_phone ?? ""}
              onChange={(e) => setChannel({ ...channel, display_phone: e.target.value })}
              className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
            />
          </div>

          <input
            required
            type="password"
            placeholder="Permanent Access Token de Meta"
            value={channel.access_token}
            onChange={(e) => setChannel({ ...channel, access_token: e.target.value })}
            className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
          />

          <div className="grid sm:grid-cols-2 gap-3">
            <input
              required
              placeholder="Webhook Verify Token"
              value={channel.webhook_verify_token}
              onChange={(e) => setChannel({ ...channel, webhook_verify_token: e.target.value })}
              className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
            />
            <select
              value={channel.mode}
              onChange={(e) => setChannel({ ...channel, mode: e.target.value as WAChannel["mode"] })}
              className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm bg-white"
            >
              <option value="rules_only">Solo Reglas + Link Tienda ($0 IA)</option>
              <option value="hybrid">Híbrido (Reglas + Agente IA)</option>
              <option value="full_ai">Agente IA Vendedor Completo</option>
              <option value="off">Apagado (solo bandeja manual)</option>
            </select>
          </div>

          <textarea
            rows={2}
            placeholder="Mensaje de bienvenida automático"
            value={channel.welcome_message}
            onChange={(e) => setChannel({ ...channel, welcome_message: e.target.value })}
            className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
          />

          <textarea
            rows={2}
            placeholder="Mensaje fuera de horario laboral"
            value={channel.out_of_hours_message}
            onChange={(e) => setChannel({ ...channel, out_of_hours_message: e.target.value })}
            className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
          />

          <button
            type="submit"
            className="rounded-xl bg-[var(--primary)] px-5 py-2.5 text-sm font-medium text-white cursor-pointer"
          >
            Guardar conexión
          </button>
        </form>
      )}
    </div>
  );
}
