from __future__ import annotations

import hmac
import logging
from contextlib import asynccontextmanager

import psycopg
from fastapi import Depends, FastAPI, Header, HTTPException, Request, status
from langgraph.checkpoint.postgres.aio import AsyncPostgresSaver
from psycopg_pool import AsyncConnectionPool
from pydantic import BaseModel

from app.agent.graph import run_commerce_turn
from app.agent.repository import ZerebroRepository
from app.config import settings

logger = logging.getLogger("zerebro-agent")


@asynccontextmanager
async def lifespan(app: FastAPI):
    repo = ZerebroRepository()
    pool = AsyncConnectionPool(
        conninfo=settings.database_url,
        max_size=10,
        open=False,
        kwargs={"autocommit": True, "prepare_threshold": 0},
    )
    checkpointer = None
    try:
        await pool.open()
        checkpointer = AsyncPostgresSaver(pool)
        await checkpointer.setup()
        logger.info("PostgreSQL LangGraph checkpointer initialized (zero Redis)")
    except psycopg.Error as exc:
        # Covers pool-level failures too (PoolTimeout, PoolClosed, TooManyRequests
        # all subclass psycopg.OperationalError), so a Postgres hiccup at boot just
        # disables the checkpointer instead of crashing the whole agent service.
        logger.warning("Postgres checkpointer unavailable at startup: %s", exc)

    app.state.repo = repo
    app.state.pool = pool
    app.state.checkpointer = checkpointer
    try:
        yield
    finally:
        await repo.close()
        await pool.close()


app = FastAPI(title="Zerebro Agent", version="0.2.0", lifespan=lifespan)


def verify_internal_secret(x_internal_secret: str = Header(default="")) -> None:
    if not x_internal_secret or not hmac.compare_digest(
        x_internal_secret, settings.internal_agent_secret
    ):
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="invalid internal secret",
        )


class ChatRequest(BaseModel):
    org_id: int
    conversation_id: int
    customer_phone: str
    customer_name: str = ""
    store_slug: str
    store_url: str
    mode: str = "hybrid"
    message: str


class ChatResponse(BaseModel):
    reply: str
    handoff_to_human: bool = False


@app.get("/health")
async def health() -> dict[str, str]:
    return {"status": "ok", "service": "zerebro-agent"}


@app.post("/v1/chat", response_model=ChatResponse, dependencies=[Depends(verify_internal_secret)])
async def chat(payload: ChatRequest, request: Request) -> ChatResponse:
    if not settings.openai_api_key:
        raise HTTPException(
            status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
            detail="OPENAI_API_KEY is not configured",
        )

    reply, handoff = await run_commerce_turn(
        request.app.state.repo,
        request.app.state.checkpointer,
        org_id=payload.org_id,
        conversation_id=payload.conversation_id,
        customer_phone=payload.customer_phone,
        customer_name=payload.customer_name,
        store_slug=payload.store_slug,
        store_url=payload.store_url,
        mode=payload.mode,
        message=payload.message,
    )
    return ChatResponse(reply=reply, handoff_to_human=handoff)
