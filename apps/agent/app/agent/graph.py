from __future__ import annotations

from typing import Any

from langchain_core.messages import HumanMessage, SystemMessage
from langchain_core.tools import tool
from langchain_openai import ChatOpenAI
from langgraph.prebuilt import create_react_agent

from app.agent.repository import ZerebroRepository
from app.config import settings

HYBRID_SYSTEM_PROMPT = """Eres el asistente virtual de ventas por WhatsApp de {store_slug}.
Tu objetivo es responder rápido, cálido y conciso (estilo WhatsApp, sin párrafos largos) sobre productos, precios, ingredientes y zonas de domicilio usando SIEMPRE las herramientas del catálogo real.
Modo HÍBRIDO: responde las dudas del cliente y, cuando esté listo para pedir, invítalo a completar su pedido en segundos en nuestra tienda en línea: {store_url}
Si el cliente pide hablar con un humano o tiene un reclamo complejo, indícalo claramente.
Nunca inventes precios, productos ni tarifas de domicilio."""

FULL_AI_SYSTEM_PROMPT = """Eres el vendedor virtual por WhatsApp de {store_slug}.
Tu objetivo es guiar al cliente paso a paso hasta confirmar su pedido usando SIEMPRE las herramientas reales:
1. Consulta catálogo y precios reales con list_catalog.
2. Verifica barrio y tarifa de domicilio con list_delivery_zones.
3. Si el cliente menciona un código de cupón o promoción, pásalo como coupon_code en quote_order.
   Si el servidor dice que no es válido, explícale el motivo exacto y sigue cotizando sin el cupón.
4. Cotiza el pedido exacto con quote_order antes de confirmar el total.
5. Solo cuando el cliente confirme productos, dirección/entrega y método de pago, crea el pedido con
   create_order (incluyendo el mismo coupon_code si aplicó uno) y comparte el código de seguimiento.
También puedes compartir el enlace de la tienda ({store_url}) si el cliente prefiere ver fotos.
Responde en español, breve y natural para WhatsApp. Nunca inventes IDs, precios ni descuentos."""


def build_commerce_agent(
    repo: ZerebroRepository,
    checkpointer: Any,
    store_slug: str,
    store_url: str,
    customer_phone: str,
    customer_name: str,
    mode: str,
):
    @tool
    async def list_catalog(search: str = "") -> dict[str, Any]:
        """Consulta las categorías y productos activos de la tienda con sus variantes y precios reales."""
        return await repo.get_catalog(store_slug, search)

    @tool
    async def list_delivery_zones() -> list[dict[str, Any]]:
        """Lista los barrios y zonas de domicilio disponibles con su costo y alias."""
        return await repo.get_delivery_zones(store_slug)

    @tool
    async def quote_order(
        items: list[dict[str, Any]],
        fulfillment_type: str = "delivery",
        delivery_zone_id: int | None = None,
        payment_method: str = "transfer",
        coupon_code: str | None = None,
    ) -> dict[str, Any]:
        """Cotiza un pedido en el servidor, incluyendo un cupón si el cliente dio uno. Cada item
        requiere product_id, variant_id y quantity. Si coupon_code no es válido, el servidor
        devuelve un error explicando por qué (expirado, agotado, ya usado, etc.) en vez de
        aplicar el descuento silenciosamente."""
        return await repo.quote_order(
            store_slug,
            {
                "customer_phone": customer_phone,
                "fulfillment_type": fulfillment_type,
                "delivery_zone_id": delivery_zone_id,
                "payment_method": payment_method,
                "coupon_code": coupon_code,
                "items": items,
            },
        )

    @tool
    async def create_order(
        items: list[dict[str, Any]],
        fulfillment_type: str,
        payment_method: str,
        delivery_zone_id: int | None = None,
        delivery_address: str | None = None,
        notes: str | None = None,
        coupon_code: str | None = None,
    ) -> dict[str, Any]:
        """Crea el pedido confirmado del cliente y devuelve el código público de seguimiento.
        Usa el mismo coupon_code que ya se validó con quote_order, si el cliente lo usó."""
        return await repo.create_order(
            store_slug,
            {
                "customer_name": customer_name or "Cliente WhatsApp",
                "customer_phone": customer_phone,
                "fulfillment_type": fulfillment_type,
                "delivery_zone_id": delivery_zone_id,
                "delivery_address": delivery_address,
                "payment_method": payment_method,
                "notes": notes,
                "coupon_code": coupon_code,
                "items": items,
            },
        )

    tools = [list_catalog, list_delivery_zones]
    if mode == "full_ai":
        tools.extend([quote_order, create_order])

    template = FULL_AI_SYSTEM_PROMPT if mode == "full_ai" else HYBRID_SYSTEM_PROMPT
    system_prompt = template.format(store_slug=store_slug, store_url=store_url)

    llm = ChatOpenAI(
        model=settings.openai_model,
        api_key=settings.openai_api_key,
        temperature=0,
    )

    return create_react_agent(
        model=llm,
        tools=tools,
        prompt=SystemMessage(content=system_prompt),
        checkpointer=checkpointer,
    )


async def run_commerce_turn(
    repo: ZerebroRepository,
    checkpointer: Any,
    *,
    org_id: int,
    conversation_id: int,
    customer_phone: str,
    customer_name: str,
    store_slug: str,
    store_url: str,
    mode: str,
    message: str,
) -> tuple[str, bool]:
    agent = build_commerce_agent(
        repo=repo,
        checkpointer=checkpointer,
        store_slug=store_slug,
        store_url=store_url,
        customer_phone=customer_phone,
        customer_name=customer_name,
        mode=mode,
    )

    thread_id = f"{org_id}_{customer_phone}_{conversation_id}"
    result = await agent.ainvoke(
        {"messages": [HumanMessage(content=message)]},
        config={"configurable": {"thread_id": thread_id}},
    )

    messages = result.get("messages", [])
    reply = ""
    if messages:
        last = messages[-1]
        reply = last.content if isinstance(last.content, str) else str(last.content)

    handoff = any(
        kw in message.lower()
        for kw in ("hablar con un humano", "asesor humano", "persona real")
    )
    return reply, handoff
