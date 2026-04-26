package repository

import (
	"bssuppliers_nursery/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AdminUserRepository interface {
	FindByEmail(email string) (*models.AdminUser, error)
	FindByID(id uint) (*models.AdminUser, error)
	FindByUUID(id uuid.UUID) (*models.AdminUser, error)
	FindAll() ([]models.AdminUser, error)
	UpdateLastLogin(id uuid.UUID, lastLogin time.Time) error
	Update(user *models.AdminUser) error
}

type adminUserRepository struct {
	db *gorm.DB
}

func NewAdminUserRepository(db *gorm.DB) AdminUserRepository {
	return &adminUserRepository{db: db}
}

func (r *adminUserRepository) FindByEmail(email string) (*models.AdminUser, error) {
	var user models.AdminUser
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *adminUserRepository) FindByID(id uint) (*models.AdminUser, error) {
	var user models.AdminUser
	err := r.db.Select("id, email, name, is_superadmin, role_id, is_active, created_at, updated_at, last_login, profile_picture_url, cover_picture_url, profile_picture_key, cover_picture_key").
		First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *adminUserRepository) FindByUUID(id uuid.UUID) (*models.AdminUser, error) {
	var user models.AdminUser
	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *adminUserRepository) FindAll() ([]models.AdminUser, error) {
	var users []models.AdminUser
	err := r.db.Select("id, email, name, is_superadmin, role_id, is_active, created_at, updated_at, last_login, profile_picture_url, cover_picture_url, profile_picture_key, cover_picture_key").
		Find(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *adminUserRepository) UpdateLastLogin(id uuid.UUID, lastLogin time.Time) error {
	return r.db.Model(&models.AdminUser{}).Where("id = ?", id).Update("last_login", lastLogin).Error
}

func (r *adminUserRepository) Update(user *models.AdminUser) error {
	return r.db.Model(user).Updates(user).Error
}
