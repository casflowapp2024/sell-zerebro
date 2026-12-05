-- Initial schema bootstrap for Zerebro.
-- Separate schema for LangGraph Postgres checkpoints (no Redis required).
CREATE SCHEMA IF NOT EXISTS agent_checkpoints;
