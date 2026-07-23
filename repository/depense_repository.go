package repository

import (
	"backendschool/model"

	"gorm.io/gorm"
)

type DepenseRepository interface {
	Save(classe model.Depense) (string, error)
	GetAll() []model.Depense
	GetById(id string) (model.Depense, error)
	Delete(id string) (string, error)
	Update(id string, classe model.Depense) (string, error)
}
type depenseRepository struct {
	DB *gorm.DB
}

// Delete implements [DepenseRepository].
func (d *depenseRepository) Delete(id string) (string, error) {
	panic("unimplemented")
}

// GetAll implements [DepenseRepository].
func (d *depenseRepository) GetAll() []model.Depense {
	panic("unimplemented")
}

// GetById implements [DepenseRepository].
func (d *depenseRepository) GetById(id string) (model.Depense, error) {
	panic("unimplemented")
}

// Save implements [DepenseRepository].
func (d *depenseRepository) Save(classe model.Depense) (string, error) {
	panic("unimplemented")
}

// Update implements [DepenseRepository].
func (d *depenseRepository) Update(id string, classe model.Depense) (string, error) {
	panic("unimplemented")
}

// constrcuteur
func NewDepenseRepository(repo *gorm.DB) DepenseRepository {
	return &depenseRepository{
		DB: repo,
	}
}
