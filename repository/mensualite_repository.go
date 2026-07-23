package repository

import (
	"backendschool/model"

	"gorm.io/gorm"
)

type MensualiteRepository interface {
	Save(classe model.Mensualite) (string, error)
	GetAll() []model.Depense
	GetById(id string) (model.Mensualite, error)
	Delete(id string) (string, error)
	Update(id string, classe model.Mensualite) (string, error)
}

type mensualiteRepository struct {
	DB *gorm.DB
}

// Delete implements [MensualiteRepository].
func (m *mensualiteRepository) Delete(id string) (string, error) {
	panic("unimplemented")
}

// GetAll implements [MensualiteRepository].
func (m *mensualiteRepository) GetAll() []model.Depense {
	panic("unimplemented")
}

// GetById implements [MensualiteRepository].
func (m *mensualiteRepository) GetById(id string) (model.Mensualite, error) {
	panic("unimplemented")
}

// Save implements [MensualiteRepository].
func (m *mensualiteRepository) Save(classe model.Mensualite) (string, error) {
	panic("unimplemented")
}

// Update implements [MensualiteRepository].
func (m *mensualiteRepository) Update(id string, classe model.Mensualite) (string, error) {
	panic("unimplemented")
}

//constructeur

func NewMensualiteRepository(repo *gorm.DB) MensualiteRepository {
	return &mensualiteRepository{
		DB: repo,
	}
}
