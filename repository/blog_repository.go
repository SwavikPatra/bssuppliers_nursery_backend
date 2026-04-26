package repository

import (
	"bssuppliers_nursery/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BlogRepository interface {
	Create(blog *models.Blog) error
	List(status string, limit, offset int) ([]models.Blog, error)
	Delete(id uuid.UUID) error
	GetByID(id uuid.UUID) (*models.Blog, error)
	Update(blog *models.Blog) error
}

type blogRepository struct {
	db *gorm.DB
}

func NewBlogRepository(db *gorm.DB) BlogRepository {
	return &blogRepository{db: db}
}

func (r *blogRepository) Create(blog *models.Blog) error {
	return r.db.Create(blog).Error
}

func (r *blogRepository) List(status string, limit, offset int) ([]models.Blog, error) {
	var blogs []models.Blog

	query := r.db.Model(&models.Blog{}).Order("created_at DESC")

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&blogs).Error; err != nil {
		return nil, err
	}

	return blogs, nil
}

func (r *blogRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Blog{}, "id = ?", id).Error
}

func (r *blogRepository) GetByID(id uuid.UUID) (*models.Blog, error) {
	var blog models.Blog
	if err := r.db.First(&blog, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *blogRepository) Update(blog *models.Blog) error {
	return r.db.Save(blog).Error
}
