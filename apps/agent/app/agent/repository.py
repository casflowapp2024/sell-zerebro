from __future__ import annotations

from typing import Any

import httpx

from app.config import settings


class ZerebroRepository:
    """HTTP client talking to apps/api over the internal Docker network."""

    def __init__(self, base_url: str | None = None) -> None:
        self._base_url = (base_url or settings.zerebro_api_url).rstrip("/")
        self._client = httpx.AsyncClient(
            base_url=self._base_url,
            timeout=20.0,
            headers={"X-Internal-Secret": settings.internal_agent_secret},
        )

    async def close(self) -> None:
        await self._client.aclose()

    async def get_catalog(self, store_slug: str, query: str = "") -> dict[str, Any]:
        params = {"q": query} if query else None
        resp = await self._client.get(f"/public/stores/{store_slug}/catalog", params=params)
        resp.raise_for_status()
        return resp.json().get("data", {})

    async def get_delivery_zones(self, store_slug: str) -> list[dict[str, Any]]:
        resp = await self._client.get(f"/public/stores/{store_slug}/delivery-zones")
        resp.raise_for_status()
        return resp.json().get("data", [])

    async def quote_order(self, store_slug: str, payload: dict[str, Any]) -> dict[str, Any]:
        resp = await self._client.post(f"/public/stores/{store_slug}/orders/quote", json=payload)
        resp.raise_for_status()
        return resp.json().get("data", {})

    async def create_order(self, store_slug: str, payload: dict[str, Any]) -> dict[str, Any]:
        resp = await self._client.post(f"/public/stores/{store_slug}/orders", json=payload)
        resp.raise_for_status()
        return resp.json().get("data", {})
