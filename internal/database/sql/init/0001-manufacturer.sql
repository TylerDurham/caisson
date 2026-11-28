-- What a manufacturer produces. One manufacturer can cover several categories
-- (e.g. a company that makes both rifles and ammunition).
CREATE TYPE product_category AS ENUM (
    'firearm',
    'ammunition',
    'optic',          -- scopes, red dots, prisms, magnifiers
    'suppressor',
    'magazine',
    'mount',          -- rings, bases, cantilever mounts
    'light', 'laser',
    'stock', 'chassis',
    'trigger',
    'barrel',
    'holster',
    'reloading',      -- components, presses, dies
    'cleaning',
    'storage',        -- safes, cases
    'accessory'       -- catch-all
);

CREATE TABLE manufacturer (
    manufacturer_id     BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    -- Identity
    name                TEXT NOT NULL,                 -- brand / trade name, e.g. 'Leupold'
    legal_name          TEXT,                          -- e.g. 'Leupold & Stevens, Inc.'
    slug                TEXT NOT NULL,                 -- url-safe key, e.g. 'leupold'
    parent_id           BIGINT REFERENCES manufacturer (manufacturer_id)
                            ON DELETE SET NULL,        -- brand owned by a parent company

    -- What they make
    product_categories  product_category[] NOT NULL DEFAULT '{}',

    -- Location
    country_code        CHAR(2),                       -- ISO 3166-1 alpha-2, e.g. 'US', 'DE'
    region              TEXT,                          -- state / province
    city                TEXT,

    -- Details
    founded_year        SMALLINT,
    website_url         TEXT,
    logo_url            TEXT,
    description         TEXT,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE, -- FALSE for defunct brands

    -- Audit
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Constraints
    CONSTRAINT manufacturer_slug_format
        CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT manufacturer_country_code_format
        CHECK (country_code ~ '^[A-Z]{2}$'),
    CONSTRAINT manufacturer_founded_year_range
        CHECK (founded_year BETWEEN 1500 AND EXTRACT(YEAR FROM now())::SMALLINT + 1),
    CONSTRAINT manufacturer_website_format
        CHECK (website_url ~* '^https?://'),
    CONSTRAINT manufacturer_not_own_parent
        CHECK (parent_id IS DISTINCT FROM manufacturer_id)
);

COMMENT ON TABLE  manufacturer                    IS 'Makers of firearms, ammunition, optics, and related accessories.';
COMMENT ON COLUMN manufacturer.parent_id          IS 'Owning company, if this is a subsidiary brand.';
COMMENT ON COLUMN manufacturer.product_categories IS 'Categories of products this manufacturer produces.';

-- Indexes
CREATE UNIQUE INDEX manufacturer_slug_uq       ON manufacturer (slug);
CREATE UNIQUE INDEX manufacturer_name_ci_uq    ON manufacturer (lower(name));
CREATE INDEX        manufacturer_parent_idx    ON manufacturer (parent_id);
CREATE INDEX        manufacturer_country_idx   ON manufacturer (country_code);
CREATE INDEX        manufacturer_categories_gin ON manufacturer USING GIN (product_categories);

-- Keep updated_at current
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at := now();
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER manufacturer_set_updated_at
    BEFORE UPDATE ON manufacturer
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
