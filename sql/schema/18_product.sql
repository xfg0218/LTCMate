-- ============================================================
-- 产品服务目录（18_product）
-- products
-- 表数量: 1
-- 由 01_schema.sql 按业务域拆分而来；入口：psql -f sql/01_schema.sql
-- ============================================================


-- ============================================================
-- 产品/服务目录 (Product Catalog)
-- ============================================================

CREATE TABLE IF NOT EXISTS products (
    id              VARCHAR(64) PRIMARY KEY,
    product_code    VARCHAR(64) NOT NULL UNIQUE,
    name            VARCHAR(256) NOT NULL,
    description     TEXT,
    category        VARCHAR(32) NOT NULL DEFAULT 'product',  -- product/service/solution
    sub_category    VARCHAR(64),
    unit            VARCHAR(32) DEFAULT '套',
    unit_price      NUMERIC(15,2) DEFAULT 0,
    cost_price      NUMERIC(15,2) DEFAULT 0,
    currency        VARCHAR(8) DEFAULT 'CNY',
    specifications  JSONB DEFAULT '[]',
    tags            JSONB DEFAULT '[]',
    image_url       VARCHAR(512),
    status          VARCHAR(32) DEFAULT 'active',  -- active/inactive/archived
    min_order_qty   INT DEFAULT 1,
    lead_time       INT DEFAULT 0,   -- 交付周期（天）
    related_products JSONB DEFAULT '[]',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);


CREATE INDEX IF NOT EXISTS idx_products_code ON products(product_code);

CREATE INDEX IF NOT EXISTS idx_products_name ON products(name);

CREATE INDEX IF NOT EXISTS idx_products_category ON products(category);

CREATE INDEX IF NOT EXISTS idx_products_sub_category ON products(sub_category);

CREATE INDEX IF NOT EXISTS idx_products_status ON products(status);

COMMENT ON TABLE products IS '产品/服务目录表（products）';
COMMENT ON COLUMN products.id IS '主键ID';
COMMENT ON COLUMN products.product_code IS '产品编码';
COMMENT ON COLUMN products.name IS '名称';
COMMENT ON COLUMN products.description IS '描述';
COMMENT ON COLUMN products.category IS 'product/service/solution';
COMMENT ON COLUMN products.sub_category IS '子分类';
COMMENT ON COLUMN products.unit IS '单位';
COMMENT ON COLUMN products.unit_price IS '单位单价';
COMMENT ON COLUMN products.cost_price IS '成本单价';
COMMENT ON COLUMN products.currency IS '币种';
COMMENT ON COLUMN products.specifications IS '规格参数(JSON)';
COMMENT ON COLUMN products.tags IS '标签列表(JSON)';
COMMENT ON COLUMN products.image_url IS '图片链接';
COMMENT ON COLUMN products.status IS 'active/inactive/archived';
COMMENT ON COLUMN products.related_products IS '相关产品';
COMMENT ON COLUMN products.created_at IS '创建时间';
COMMENT ON COLUMN products.updated_at IS '更新时间';
COMMENT ON COLUMN products.min_order_qty IS '最小起订量';
COMMENT ON COLUMN products.lead_time IS '交付周期（天）';


