// rbac.go - Role-Based Access Control logic for BSSuppliers backend
package config

import (
	"bssuppliers_nursery/models" // Add this line
	"errors"
	"gorm.io/gorm"
)

// CheckUserPermission returns true if user has a permission (superadmin always true)
func CheckUserPermission(userID int64, permissionName string) (bool, error) {
	var isSuperAdmin bool

	// Check if user is superadmin
	err := DB.Model(&models.AdminUser{}).
		Select("is_superadmin").
		Where("id = ?", userID).
		Scan(&isSuperAdmin).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}

	if isSuperAdmin {
		return true, nil
	}

	// Check permission through role_permissions join table
	var count int64
	err = DB.Table("admin_users").
		Joins("JOIN role_permissions ON admin_users.role_id = role_permissions.role_id").
		Joins("JOIN permissions ON role_permissions.permission_id = permissions.id").
		Where("admin_users.id = ? AND permissions.name = ?", userID, permissionName).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// CheckUserRole returns true if user has exactly the given role name (superadmin bypass)
func CheckUserRole(userID int64, roleName string) (bool, error) {
	var isSuperAdmin bool

	// Check if user is superadmin
	err := DB.Model(&models.AdminUser{}).
		Select("is_superadmin").
		Where("id = ?", userID).
		Scan(&isSuperAdmin).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}

	if isSuperAdmin {
		return true, nil
	}

	// Get user with role
	var roleID *int64
	err = DB.Model(&models.AdminUser{}).
		Select("role_id").
		Where("id = ?", userID).
		Scan(&roleID).Error

	if err != nil {
		return false, err
	}

	if roleID == nil {
		return false, nil
	}

	// Check role name
	var name string
	err = DB.Model(&models.Role{}).
		Select("name").
		Where("id = ?", roleID).
		Scan(&name).Error

	if err != nil {
		return false, err
	}

	return name == roleName, nil
}
