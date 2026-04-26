-- Insert default super admin (UUID will be auto-generated)
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM admin_users WHERE email = 'admin@bssuppliers.com') THEN
        INSERT INTO admin_users (
            email, 
            password_hash, 
            name, 
            is_superadmin, 
            is_active
        ) VALUES (
            'admin@bssuppliers.com',
            '$2a$10$wYYx.iVnd79flcUNd49T2uUzNnzRcsBKSms5F/vX4wqf1VcNlzhoS',
            'Super Admin',
            true,
            true
        );
    END IF;
END $$;