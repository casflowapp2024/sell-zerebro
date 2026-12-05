from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8", extra="ignore")

    app_env: str = "development"
    database_url: str = "postgresql://zerebro:zerebro_dev_password@localhost:5432/zerebro"
    zerebro_api_url: str = "http://localhost:8080"
    internal_agent_secret: str = "dev-internal-secret"
    openai_api_key: str = ""
    openai_model: str = "gpt-4o-mini"


settings = Settings()
