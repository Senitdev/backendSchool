package repository

import (
	"backendschool/model"

	"gorm.io/gorm"
)

type MoisRepository interface {
	Save(classe model.Mois) (string, error)
	GetAll() []model.Mois
	GetById(id string) (model.Mois, error)
	Delete(id string) (string, error)
	Update(id string, classe model.Mois) (string, error)
}

type moisRepository struct {
	DB *gorm.DB
}

// Delete implements [MoisRepository].
func (m *moisRepository) Delete(id string) (string, error) {
	panic("unimplemented")
}

// GetAll implements [MoisRepository].
func (m *moisRepository) GetAll() []model.Mois {
	panic("unimplemented")
}

// GetById implements [MoisRepository].
func (m *moisRepository) GetById(id string) (model.Mois, error) {
	panic("unimplemented")
}

// Save implements [MoisRepository].
func (m *moisRepository) Save(classe model.Mois) (string, error) {
	panic("unimplemented")
}

// Update implements [MoisRepository].
func (m *moisRepository) Update(id string, classe model.Mois) (string, error) {
	panic("unimplemented")
}

// constructeur
func NewMoisRepository(repo *gorm.DB) MoisRepository {
	return &moisRepository{
		DB: repo,
	}
}
