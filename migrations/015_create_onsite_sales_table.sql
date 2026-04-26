-- 015_create_onsite_sales_table.sql
-- Migration to create onsite sales tables for offline botanical sales

-- Main onsite sales table
CREATE TABLE IF NOT EXISTS onsite_sales (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_name TEXT NOT NULL,
    customer_contact TEXT,
    customer_email TEXT,
    company TEXT,
    service_address TEXT,
    sale_datetime TIMESTAMPTZ NOT NULL DEFAULT now(),
    subtotal NUMERIC(12,2) NOT NULL DEFAULT 0.00,
    discount_percent NUMERIC(5,2) NOT NULL DEFAULT 0.00,
    discount_amount NUMERIC(12,2) NOT NULL DEFAULT 0.00,
    total NUMERIC(12,2) NOT NULL DEFAULT 0.00,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Line items for onsite sales (multiple items per sale)
CREATE TABLE IF NOT EXISTS onsite_sale_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    onsite_sale_id UUID NOT NULL REFERENCES onsite_sales(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES items(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL DEFAULT 1,
    unit_price NUMERIC(12,2) NOT NULL DEFAULT 0.00,
    line_total NUMERIC(12,2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_onsite_sales_datetime ON onsite_sales(sale_datetime);
CREATE INDEX IF NOT EXISTS idx_onsite_sales_total ON onsite_sales(total);
CREATE INDEX IF NOT EXISTS idx_onsite_sale_items_sale_id ON onsite_sale_items(onsite_sale_id);
CREATE INDEX IF NOT EXISTS idx_onsite_sale_items_item_id ON onsite_sale_items(item_id);

-- Trigger for updated_at column on onsite_sales
DROP TRIGGER IF EXISTS trigger_onsite_sales_updated_at ON onsite_sales;
CREATE TRIGGER trigger_onsite_sales_updated_at
    BEFORE UPDATE ON onsite_sales
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();