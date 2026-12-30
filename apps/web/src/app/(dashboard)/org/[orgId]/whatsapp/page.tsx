"use client";

import { useParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import {
  Check,
  CheckCircle2,
  Copy,
  MessageSquare,
  Plug,
  RefreshCw,
  Sparkles,
  Trash2,
  Wifi,
  WifiOff,
  XCircle,
} from "lucide-react";
import { ApiError } from "@/lib/api/client";
import { inboxApi } from "@/lib/api/inbox";
import { useInboxStore } from "@/store/inboxStore";
import { ConversationList } from "@/components/inbox/ConversationList";
import { MessageThread } from "@/components/inbox/MessageThread";
import { MessageComposer } from "@/components/inbox/MessageComposer";
import { CustomerContextPanel } from "@/components/inbox/CustomerContextPanel";
import type {
  WAChannelCheckResult,
  WAChannelConfig,
  WARule,
} from "@/types/inbox";

type ViewMode = "inbox" | "rules" | "connection";

export default function WhatsAppAdminPage() {
  const params = useParams<{ orgId: string }>();
  const [view, setView] = useState<ViewMode>("inbox");

  const conversations = useInboxStore((s) => s.conversations);
  const activeConvId = useInboxStore((s) => s.activeConvId);
  const messages = useInboxStore((s) => s.messages);
  const activeContext = useInboxStore((s) => s.activeContext);
  const statusFilter = useInboxStore((s) => s.statusFilter);
  const channelFilter = useInboxStore((s) => s.channelFilter);
  const searchQuery = useInboxStore((s) => s.searchQuery);

  const filteredConversations = useMemo(() => {
    const q = searchQuery.trim().toLowerCase();
    return conversations.filter((c) => {
      if (statusFilter !== "all" && c.status !== statusFilter) return false;
      if (channelFilter !== "all" && c.channel_type !== channelFilter) return false;
      if (q) {
        const hay = `${c.customer_name} ${c.customer_phone} ${c.last_message_preview}`.toLowerCase();
        if (!hay.includes(q)) return false;
      }
      return true;
    });
  }, [conversations, statusFilter, channelFilter, searchQuery]);

  const loadingMessages = useInboxStore((s) => s.loadingMessages);
  const sending = useInboxStore((s) => s.sending);
  const wsConnected = useInboxStore((s) => s.wsConnected);
  const storeError = useInboxStore((s) => s.error);

  const setStatusFilter = useInboxStore((s) => s.setStatusFilter);
  const setChannelFilter = useInboxStore((s) => s.setChannelFilter);
  const setSearchQuery = useInboxStore((s) => s.setSearchQuery);
  const setActiveConvId = useInboxStore((s) => s.setActiveConvId);
  const loadConversations = useInboxStore((s) => s.loadConversations);
  const loadThread = useInboxStore((s) => s.loadThread);
  const sendText = useInboxStore((s) => s.sendText);
  const sendMedia = useInboxStore((s) => s.sendMedia);
  const toggleTakeover = useInboxStore((s) => s.toggleTakeover);
  const changeStatus = useInboxStore((s) => s.changeStatus);
  const clearStoreError = useInboxStore((s) => s.clearError);

  const [rules, setRules] = useState<WARule[]>([]);
  const [newRule, setNewRule] = useState<WARule>({
    name: "",
    trigger_type: "keyword",
    trigger_value: "menu, carta, catalogo",
    response_type: "storefront_cta",
    response_text:
      "¡Hola! Aquí puedes ver nuestro catálogo completo y hacer tu pedido:",
    priority: 0,
    is_active: true,
  });

  const [channel, setChannel] = useState<WAChannelConfig>({
    phone_number_id: "",
    waba_id: "",
    display_phone: "",
    access_token: "",
    app_secret: "",
    webhook_verify_token: "",
    mode: "rules_only",
    welcome_message:
      "¡Hola! Bienvenido a nuestra tienda. Aquí puedes ver nuestro menú y pedir en línea:",
    out_of_hours_message:
      "¡Hola! En este momento estamos cerrados. Te responderemos apenas abramos.",
    is_active: true,
  });

  const [savingChannel, setSavingChannel] = useState(false);
  const [verifying, setVerifying] = useState(false);
  const [checkResult, setCheckResult] = useState<WAChannelCheckResult | null>(
    null
  );
  const [copiedField, setCopiedField] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const webhookURL = `${(
    process.env.NEXT_PUBLIC_API_URL ??
    `https://api.${process.env.NEXT_PUBLIC_ROOT_DOMAIN ?? "zerebro.app"}`
  ).replace(/\/+$/, "")}/webhooks/whatsapp`;

  useEffect(() => {
    if (!params.orgId) return;
    let active = true;
    void loadConversations(params.orgId);
    Promise.all([
      inboxApi.listRules(params.orgId).catch(() => []),
      inboxApi.getChannel(params.orgId).catch(() => null),
    ]).then(([rls, ch]) => {
      if (!active) return;
      setRules(rls);
      if (ch) {
        setChannel({
          ...ch,
          access_token: "",
          app_secret: "",
        });
      }
    });
    return () => {
      active = false;
    };
  }, [params.orgId, loadConversations]);

  useEffect(() => {
    if (!params.orgId || !activeConvId) return;
    void loadThread(params.orgId, activeConvId);
  }, [params.orgId, activeConvId, loadThread]);

  const activeConv = conversations.find((c) => c.id === activeConvId) ?? null;

  async function copyToClipboard(field: string, value: string) {
    if (!value) return;
    try {
      await navigator.clipboard.writeText(value);
      setCopiedField(field);
      setTimeout(() => setCopiedField(null), 2000);
    } catch {
      // ignore clipboard errors
    }
  }

  async function handleSaveChannel(e: React.FormEvent, successMsg: string) {
    e.preventDefault();
    setError(null);
    setNotice(null);
    setSavingChannel(true);
    try {
      const saved = await inboxApi.saveChannel(params.orgId, channel);
      setChannel({ ...saved, access_token: "", app_secret: "" });
      setNotice(successMsg);
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "No se pudo guardar el canal."
      );
    } finally {
      setSavingChannel(false);
    }
  }

  async function handleVerifyConnection() {
    setError(null);
    setNotice(null);
    setVerifying(true);
    try {
      const res = await inboxApi.verifyConnection(params.orgId);
      setCheckResult(res);
    } catch (err) {
      setCheckResult({
        connected: false,
        error:
          err instanceof ApiError
            ? err.message
            : "No se pudo comprobar la conexión con Meta.",
      });
    } finally {
      setVerifying(false);
    }
  }

  async function handleCreateRule(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      const created = await inboxApi.createRule(params.orgId, newRule);
      setRules((prev) => [...prev, created]);
      setNewRule({ ...newRule, name: "", trigger_value: "" });
    } catch (err) {
      setError(
        err instanceof ApiError ? err.message : "No se pudo crear la regla."
      );
    }
  }

  const displayError = error || storeError;

  return (
    <div className="max-w-7xl mx-auto">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">
            Chat Multi-Canal (WhatsApp Business)
          </h1>
          <p className="text-sm text-[var(--muted-foreground)]">
            Conectado directo a Meta Cloud API en tiempo real. Listo para Instagram DM.
          </p>
        </div>

        <div
          className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-medium ${
            wsConnected
              ? "bg-emerald-50 text-emerald-700"
              : "bg-amber-50 text-amber-800"
          }`}
        >
          {wsConnected ? (
            <>
              <Wifi className="h-3.5 w-3.5" /> En vivo
            </>
          ) : (
            <>
              <WifiOff className="h-3.5 w-3.5" /> Reconectando...
            </>
          )}
        </div>
      </div>

      {/* View tabs */}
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
              onClick={() => {
                setView(id);
                setNotice(null);
                setError(null);
              }}
              className={`flex items-center gap-1.5 text-sm transition cursor-pointer ${
                active
                  ? "text-[var(--foreground)] font-medium"
                  : "text-[var(--muted-foreground)] hover:opacity-80"
              }`}
            >
              <Icon
                className={`h-4 w-4 ${active ? "text-[var(--primary)]" : "opacity-60"}`}
              />
              {label}
            </button>
          );
        })}
      </div>

      {notice && (
        <div className="mb-4 rounded-xl bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
          {notice}
        </div>
      )}
      {displayError && (
        <div className="mb-4 flex items-center justify-between rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">
          <span>{displayError}</span>
          <button
            type="button"
            onClick={() => {
              setError(null);
              clearStoreError();
            }}
            className="text-xs underline cursor-pointer"
          >
            Cerrar
          </button>
        </div>
      )}

      {view === "inbox" ? (
        <div className="grid md:grid-cols-[300px_1fr] xl:grid-cols-[300px_1fr_290px] rounded-2xl border border-[var(--border)] bg-white overflow-hidden h-[calc(100vh-210px)] min-h-[540px]">
          <ConversationList
            conversations={filteredConversations}
            activeConvId={activeConvId}
            statusFilter={statusFilter}
            channelFilter={channelFilter}
            searchQuery={searchQuery}
            onSelect={(id) => setActiveConvId(id)}
            onStatusFilter={setStatusFilter}
            onChannelFilter={setChannelFilter}
            onSearch={setSearchQuery}
          />

          <div className="flex flex-col min-h-0">
            {!activeConv ? (
              <div className="flex-1 flex items-center justify-center text-sm text-[var(--muted-foreground)]">
                Selecciona una conversación para ver el historial y responder.
              </div>
            ) : (
              <>
                <div className="flex items-center justify-between border-b border-[var(--border)] px-5 py-3 bg-white">
                  <div>
                    <p className="text-sm font-semibold">
                      {activeConv.customer_name || activeConv.customer_phone}
                    </p>
                    <p className="text-xs text-[var(--muted-foreground)]">
                      {activeConv.customer_phone} ·{" "}
                      <span className="capitalize">{activeConv.channel_type}</span>
                    </p>
                  </div>
                  <div className="flex items-center gap-2 xl:hidden">
                    <button
                      type="button"
                      onClick={() =>
                        void toggleTakeover(
                          params.orgId,
                          activeConv.id,
                          !activeConv.is_human_takeover
                        )
                      }
                      className="rounded-lg border border-[var(--border)] px-3 py-1.5 text-xs font-medium hover:bg-[var(--muted)] cursor-pointer"
                    >
                      {activeConv.is_human_takeover
                        ? "Reactivar bot"
                        : "Control humano"}
                    </button>
                  </div>
                </div>

                <MessageThread messages={messages} loading={loadingMessages} />

                <MessageComposer
                  conversation={activeConv}
                  sending={sending}
                  onSendText={(body) => sendText(params.orgId, activeConv.id, body)}
                  onSendMedia={(file, caption) =>
                    sendMedia(params.orgId, activeConv.id, file, caption)
                  }
                />
              </>
            )}
          </div>

          {activeConv ? (
            <CustomerContextPanel
              orgId={params.orgId}
              conversation={activeConv}
              context={activeContext}
              onToggleTakeover={(next) =>
                void toggleTakeover(params.orgId, activeConv.id, next)
              }
              onChangeStatus={(st) =>
                void changeStatus(params.orgId, activeConv.id, st)
              }
            />
          ) : (
            <div className="hidden xl:flex items-center justify-center border-l border-[var(--border)] bg-white p-6 text-center text-xs text-[var(--muted-foreground)]">
              Aquí verás los pedidos recientes y el estado del cliente seleccionado.
            </div>
          )}
        </div>
      ) : view === "rules" ? (
        <div className="space-y-6">
          {/* General Bot Behavior Card (moved from Connection tab) */}
          <form
            onSubmit={(e) =>
              void handleSaveChannel(
                e,
                "Comportamiento automático y mensajes del canal guardados."
              )
            }
            className="rounded-2xl border border-[var(--border)] bg-white p-5 space-y-4"
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 className="text-base font-semibold">
                  Comportamiento general del bot
                </h2>
                <p className="text-xs text-[var(--muted-foreground)]">
                  Define el modo de respuesta automática, el saludo inicial y el mensaje fuera de horario.
                </p>
              </div>
              <select
                value={channel.mode}
                onChange={(e) =>
                  setChannel({
                    ...channel,
                    mode: e.target.value as WAChannelConfig["mode"],
                  })
                }
                className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm bg-white font-medium"
              >
                <option value="rules_only">Solo Reglas + Link Tienda ($0 IA)</option>
                <option value="hybrid">Híbrido (Reglas + Agente IA)</option>
                <option value="full_ai">Agente IA Vendedor Completo</option>
                <option value="off">Apagado (solo bandeja manual)</option>
              </select>
            </div>

            <div className="grid gap-3 md:grid-cols-2">
              <div className="space-y-1">
                <label className="text-xs font-medium text-[var(--muted-foreground)]">
                  Mensaje de bienvenida (al iniciar o reabrir un chat resuelto)
                </label>
                <textarea
                  rows={2}
                  placeholder="Mensaje de bienvenida automático"
                  value={channel.welcome_message}
                  onChange={(e) =>
                    setChannel({ ...channel, welcome_message: e.target.value })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>
              <div className="space-y-1">
                <label className="text-xs font-medium text-[var(--muted-foreground)]">
                  Mensaje fuera de horario laboral
                </label>
                <textarea
                  rows={2}
                  placeholder="Mensaje fuera de horario laboral"
                  value={channel.out_of_hours_message}
                  onChange={(e) =>
                    setChannel({
                      ...channel,
                      out_of_hours_message: e.target.value,
                    })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>
            </div>

            <div className="flex items-center justify-between">
              {!channel.phone_number_id ? (
                <p className="text-xs text-amber-700">
                  Primero configura tu número en <strong>Conexión Meta Cloud API</strong> para guardar estos ajustes.
                </p>
              ) : (
                <span />
              )}
              <button
                type="submit"
                disabled={savingChannel || !channel.phone_number_id}
                className="rounded-xl bg-[var(--primary)] px-4 py-2 text-sm font-medium text-white disabled:opacity-40 cursor-pointer"
              >
                {savingChannel ? "Guardando..." : "Guardar comportamiento"}
              </button>
            </div>
          </form>

          {/* Keyword / First Message Rules */}
          <div className="grid gap-6 lg:grid-cols-2 items-start">
            <form
              onSubmit={handleCreateRule}
              className="rounded-2xl border border-[var(--border)] bg-white p-5 space-y-3"
            >
              <h2 className="text-base font-semibold">
                Nueva regla automática (Costo IA: $0)
              </h2>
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
                    setNewRule({
                      ...newRule,
                      trigger_type: e.target.value as WARule["trigger_type"],
                    })
                  }
                  className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm bg-white"
                >
                  <option value="keyword">Cuando escriban palabras clave</option>
                  <option value="first_message">Primer mensaje del cliente</option>
                </select>
                <select
                  value={newRule.response_type}
                  onChange={(e) =>
                    setNewRule({
                      ...newRule,
                      response_type: e.target.value as WARule["response_type"],
                    })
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
                  onChange={(e) =>
                    setNewRule({ ...newRule, trigger_value: e.target.value })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              )}
              <textarea
                required
                rows={3}
                placeholder="Respuesta que enviará WhatsApp..."
                value={newRule.response_text}
                onChange={(e) =>
                  setNewRule({ ...newRule, response_text: e.target.value })
                }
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
                <div
                  key={r.id}
                  className="p-4 flex items-start justify-between gap-3"
                >
                  <div>
                    <p className="text-sm font-semibold">{r.name}</p>
                    <p className="text-xs text-[var(--muted-foreground)]">
                      Disparador: <strong>{r.trigger_type}</strong>{" "}
                      {r.trigger_value && `(${r.trigger_value})`} · Acción:{" "}
                      <strong>{r.response_type}</strong>
                    </p>
                    <p className="mt-1 text-xs">{r.response_text}</p>
                  </div>
                  <button
                    type="button"
                    onClick={async () => {
                      if (!r.id) return;
                      await inboxApi.deleteRule(params.orgId, r.id);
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
        </div>
      ) : (
        /* 3-Step Meta Cloud API Connection Wizard */
        <div className="max-w-3xl space-y-5">
          {/* Step 1: Meta Credentials */}
          <form
            onSubmit={(e) =>
              void handleSaveChannel(
                e,
                "Paso 1 guardado. Token cifrado con AES-256-GCM y Verify Token listo para el Paso 2."
              )
            }
            className="rounded-2xl border border-[var(--border)] bg-white p-6 space-y-4"
          >
            <div className="flex items-center gap-2.5">
              <span className="inline-flex h-6 w-6 items-center justify-center rounded-full bg-[var(--primary)] text-xs font-semibold text-white">
                1
              </span>
              <div>
                <h2 className="text-base font-semibold">
                  Credenciales de tu número en Meta
                </h2>
                <p className="text-xs text-[var(--muted-foreground)]">
                  Copia estos datos desde Meta for Developers → WhatsApp → API Setup / Configuración.
                </p>
              </div>
            </div>

            <div className="grid sm:grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-[var(--muted-foreground)]">
                  Phone Number ID *
                </label>
                <input
                  required
                  placeholder="Ej: 1142522888942065"
                  value={channel.phone_number_id}
                  onChange={(e) =>
                    setChannel({ ...channel, phone_number_id: e.target.value })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>

              <div className="space-y-1">
                <label className="text-xs font-medium text-[var(--muted-foreground)]">
                  WABA ID / Messaging Account ID
                </label>
                <input
                  placeholder="Ej: 945806038342523"
                  value={channel.waba_id ?? ""}
                  onChange={(e) =>
                    setChannel({ ...channel, waba_id: e.target.value })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>
            </div>

            <div className="grid sm:grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-[var(--muted-foreground)]">
                  Número visible
                </label>
                <input
                  placeholder="Ej: +57 305 4609995"
                  value={channel.display_phone ?? ""}
                  onChange={(e) =>
                    setChannel({ ...channel, display_phone: e.target.value })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>

              <div className="space-y-1">
                <label className="text-xs font-medium text-[var(--muted-foreground)]">
                  Permanent Access Token *
                </label>
                <input
                  required={!channel.has_access_token}
                  type="password"
                  placeholder={
                    channel.has_access_token
                      ? `Guardado (${channel.access_token_masked}) — vacío para mantener`
                      : "Pega tu System User Token de Meta"
                  }
                  value={channel.access_token ?? ""}
                  onChange={(e) =>
                    setChannel({ ...channel, access_token: e.target.value })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>
            </div>

            <div className="flex items-center justify-between pt-1">
              <p className="text-[11px] text-[var(--muted-foreground)]">
                Cifrado con AES-256-GCM en base de datos. Al guardar se genera tu Verify Token automáticamente.
              </p>
              <button
                type="submit"
                disabled={savingChannel}
                className="rounded-xl bg-[var(--primary)] px-4 py-2 text-sm font-medium text-white disabled:opacity-50 cursor-pointer shrink-0"
              >
                {savingChannel ? "Guardando..." : "Guardar Paso 1"}
              </button>
            </div>
          </form>

          {/* Step 2: Webhook Configuration (auto-generated token) */}
          <div className="rounded-2xl border border-[var(--border)] bg-white p-6 space-y-4">
            <div className="flex items-center gap-2.5">
              <span className="inline-flex h-6 w-6 items-center justify-center rounded-full bg-[var(--primary)] text-xs font-semibold text-white">
                2
              </span>
              <div>
                <h2 className="text-base font-semibold">
                  Configurar Webhook en Meta Developers
                </h2>
                <p className="text-xs text-[var(--muted-foreground)]">
                  Pega estos dos valores en <strong>WhatsApp → Configuration → Webhook</strong>, suscríbete al campo <strong>messages</strong> y activa el switch <strong>Suscribir webhooks</strong> en tu cuenta.
                </p>
              </div>
            </div>

            <div className="grid sm:grid-cols-2 gap-3">
              <div className="space-y-1">
                <label className="text-xs font-medium text-[var(--muted-foreground)]">
                  Callback URL
                </label>
                <div className="flex items-center gap-1.5">
                  <code className="flex-1 truncate rounded-xl border border-[var(--border)] bg-[var(--muted)]/50 px-3 py-2 text-xs">
                    {webhookURL}
                  </code>
                  <button
                    type="button"
                    onClick={() => void copyToClipboard("url", webhookURL)}
                    className="rounded-xl border border-[var(--border)] p-2 hover:bg-[var(--muted)] cursor-pointer"
                    title="Copiar URL"
                  >
                    {copiedField === "url" ? (
                      <Check className="h-4 w-4 text-emerald-600" />
                    ) : (
                      <Copy className="h-4 w-4" />
                    )}
                  </button>
                </div>
              </div>

              <div className="space-y-1">
                <label className="text-xs font-medium text-[var(--muted-foreground)]">
                  Webhook Verify Token (generado por Zerebro)
                </label>
                <div className="flex items-center gap-1.5">
                  <code className="flex-1 truncate rounded-xl border border-[var(--border)] bg-[var(--muted)]/50 px-3 py-2 text-xs">
                    {channel.webhook_verify_token || "Guarda el Paso 1 para generarlo"}
                  </code>
                  <button
                    type="button"
                    disabled={!channel.webhook_verify_token}
                    onClick={() =>
                      void copyToClipboard("token", channel.webhook_verify_token)
                    }
                    className="rounded-xl border border-[var(--border)] p-2 hover:bg-[var(--muted)] disabled:opacity-40 cursor-pointer"
                    title="Copiar Verify Token"
                  >
                    {copiedField === "token" ? (
                      <Check className="h-4 w-4 text-emerald-600" />
                    ) : (
                      <Copy className="h-4 w-4" />
                    )}
                  </button>
                </div>
              </div>
            </div>
          </div>

          {/* Step 3: Live Connection Verification */}
          <div className="rounded-2xl border border-[var(--border)] bg-white p-6 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <span className="inline-flex h-6 w-6 items-center justify-center rounded-full bg-[var(--primary)] text-xs font-semibold text-white">
                  3
                </span>
                <div>
                  <h2 className="text-base font-semibold">
                    Comprobar conexión con Meta
                  </h2>
                  <p className="text-xs text-[var(--muted-foreground)]">
                    Valida en vivo que el token, el número y la suscripción de webhooks estén activos.
                  </p>
                </div>
              </div>

              <button
                type="button"
                disabled={verifying || !channel.has_access_token}
                onClick={() => void handleVerifyConnection()}
                className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--primary)] bg-emerald-50 px-4 py-2 text-sm font-medium text-[var(--primary)] hover:bg-emerald-100 disabled:opacity-40 cursor-pointer"
              >
                <RefreshCw
                  className={`h-4 w-4 ${verifying ? "animate-spin" : ""}`}
                />
                {verifying ? "Comprobando..." : "Comprobar conexión"}
              </button>
            </div>

            {checkResult && (
              <div
                className={`rounded-xl p-4 text-sm flex items-start gap-3 ${
                  checkResult.connected
                    ? "bg-emerald-50 text-emerald-900 border border-emerald-200"
                    : "bg-red-50 text-red-900 border border-red-200"
                }`}
              >
                {checkResult.connected ? (
                  <CheckCircle2 className="h-5 w-5 text-emerald-600 shrink-0 mt-0.5" />
                ) : (
                  <XCircle className="h-5 w-5 text-red-600 shrink-0 mt-0.5" />
                )}
                <div className="space-y-1 text-xs">
                  {checkResult.connected ? (
                    <>
                      <p className="font-semibold text-sm">
                        Conexión verificada con Meta Cloud API
                      </p>
                      <p>
                        <strong>Número:</strong> {checkResult.display_phone || channel.display_phone}{" "}
                        {checkResult.verified_name && `(${checkResult.verified_name})`}
                      </p>
                      <p>
                        <strong>Estado:</strong> {checkResult.phone_status || "CONNECTED"}{" "}
                        {checkResult.quality_rating && `· Calidad: ${checkResult.quality_rating}`}
                      </p>
                      {typeof checkResult.webhook_subscribed === "boolean" && (
                        <p>
                          <strong>Webhooks en WABA:</strong>{" "}
                          {checkResult.webhook_subscribed
                            ? "Suscritos correctamente ✓"
                            : "NO suscritos — activa el switch 'Suscribir webhooks' en Meta Developers"}
                        </p>
                      )}
                    </>
                  ) : (
                    <>
                      <p className="font-semibold text-sm">
                        No se pudo verificar la conexión
                      </p>
                      <p>{checkResult.error}</p>
                    </>
                  )}
                </div>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
