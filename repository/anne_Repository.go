package repository

import (
	"backendschool/model"

	"gorm.io/gorm"
)

type AnneRepository interface {
	Save(classe model.Anne) (string, error)
	GetAll() []model.Anne
	GetById(id string) (model.Anne, error)
	Delete(id string) (string, error)
	Update(id string, classe model.Anne) (string, error)
}
type anneRepository struct {
	DB *gorm.DB
}

// Delete implements [AnneRepository].
func (a *anneRepository) Delete(id string) (string, error) {
	panic("unimplemented")
}

// GetAll implements [AnneRepository].
func (a *anneRepository) GetAll() []model.Anne {
	panic("unimplemented")
}

// GetById implements [AnneRepository].
func (a *anneRepository) GetById(id string) (model.Anne, error) {
	panic("unimplemented")
}

// Save implements [AnneRepository].
func (a *anneRepository) Save(classe model.Anne) (string, error) {
	panic("unimplemented")
}

// Update implements [AnneRepository].
func (a *anneRepository) Update(id string, classe model.Anne) (string, error) {
	panic("unimplemented")
}

// constrcuteur
func NewAnneRepository(repo *gorm.DB) AnneRepository {
	return &anneRepository{
		DB: repo,
	}
}
