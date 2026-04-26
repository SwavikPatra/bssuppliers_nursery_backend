-- Add supplier_id column to tasks table if it doesn't exist
DO $$ BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns 
        WHERE table_name = 'tasks' AND column_name = 'supplier_id'
    ) THEN
        ALTER TABLE tasks
        ADD COLUMN supplier_id UUID REFERENCES suppliers(id) ON DELETE SET NULL;
        
        CREATE INDEX idx_tasks_supplier_id ON tasks(supplier_id);
    END IF;
END $$;
