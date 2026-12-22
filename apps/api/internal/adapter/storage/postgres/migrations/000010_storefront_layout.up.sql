ALTER TABLE storefront_configs
    ADD COLUMN layout JSONB NOT NULL DEFAULT '{"sections":[]}'::jsonb;

UPDATE storefront_configs
SET layout = '{
    "sections": [
        {"id": "hero", "visible": true, "size": "normal"},
        {"id": "search", "visible": true, "size": "normal"},
        {"id": "featured", "visible": true, "size": "normal"},
        {"id": "categories", "visible": true, "size": "normal"},
        {"id": "catalog", "visible": true, "size": "normal"},
        {"id": "hours", "visible": true, "size": "normal"},
        {"id": "social", "visible": true, "size": "normal"}
    ]
}'::jsonb
WHERE layout = '{"sections":[]}'::jsonb;
