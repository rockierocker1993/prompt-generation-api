package repository

import "gorm.io/gorm"

// BaseRepository defines common CRUD operations
type BaseRepository interface {
	Create(entity interface{}) error
	FindByID(id uint, entity interface{}) error
	FindAll(entities interface{}) error
	Update(entity interface{}) error
	Delete(id uint, entity interface{}) error
	Count(entity interface{}) (int64, error)
}

// PaginationParams holds pagination parameters
type PaginationParams struct {
	Page    int
	PerPage int
	OrderBy string
	Sort    string // "asc" or "desc"
}

// PaginationResult holds pagination result metadata
type PaginationResult struct {
	TotalItems  int64
	TotalPages  int
	CurrentPage int
	PerPage     int
}

// Repository implements BaseRepository
type Repository struct {
	DB *gorm.DB
}

// NewRepository creates a new repository instance
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

// Create creates a new record
func (r *Repository) Create(entity interface{}) error {
	return r.DB.Create(entity).Error
}

// FindByID finds a record by ID
func (r *Repository) FindByID(id uint, entity interface{}) error {
	return r.DB.First(entity, id).Error
}

// FindAll finds all records
func (r *Repository) FindAll(entities interface{}) error {
	return r.DB.Find(entities).Error
}

// Update updates a record
func (r *Repository) Update(entity interface{}) error {
	return r.DB.Save(entity).Error
}

// Delete soft deletes a record by ID
func (r *Repository) Delete(id uint, entity interface{}) error {
	return r.DB.Delete(entity, id).Error
}

// Count counts total records
func (r *Repository) Count(entity interface{}) (int64, error) {
	var count int64
	err := r.DB.Model(entity).Count(&count).Error
	return count, err
}

// FindWithPagination finds records with pagination
func (r *Repository) FindWithPagination(entities interface{}, params PaginationParams) (*PaginationResult, error) {
	var totalItems int64

	// Count total items
	if err := r.DB.Model(entities).Count(&totalItems).Error; err != nil {
		return nil, err
	}

	// Calculate pagination
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PerPage < 1 {
		params.PerPage = 10
	}
	if params.OrderBy == "" {
		params.OrderBy = "id"
	}
	if params.Sort == "" {
		params.Sort = "desc"
	}

	offset := (params.Page - 1) * params.PerPage
	totalPages := int((totalItems + int64(params.PerPage) - 1) / int64(params.PerPage))

	// Fetch data
	orderClause := params.OrderBy + " " + params.Sort
	if err := r.DB.Order(orderClause).Limit(params.PerPage).Offset(offset).Find(entities).Error; err != nil {
		return nil, err
	}

	result := &PaginationResult{
		TotalItems:  totalItems,
		TotalPages:  totalPages,
		CurrentPage: params.Page,
		PerPage:     params.PerPage,
	}

	return result, nil
}

// FindWhere finds records with conditions
func (r *Repository) FindWhere(entities interface{}, conditions map[string]interface{}) error {
	return r.DB.Where(conditions).Find(entities).Error
}

// FindOneWhere finds one record with conditions
func (r *Repository) FindOneWhere(entity interface{}, conditions map[string]interface{}) error {
	return r.DB.Where(conditions).First(entity).Error
}

// Exists checks if a record exists
func (r *Repository) Exists(entity interface{}, conditions map[string]interface{}) (bool, error) {
	var count int64
	err := r.DB.Model(entity).Where(conditions).Count(&count).Error
	return count > 0, err
}
