package repository

import (
	"backendschool/model"

	"gorm.io/gorm"
)

type InscriptionRepository interface {
	Save(classe model.Operateur) (string, error)
	GetAll() []model.Operateur
	GetById(id string) (model.Operateur, error)
	Delete(id string) (string, error)
	Update(id string, classe model.Operateur) (string, error)
}
type inscriptionRepository struct {
	DB *gorm.DB
}

// Delete implements [InscriptionRepository].
func (i *inscriptionRepository) Delete(id string) (string, error) {
	panic("unimplemented")
}

// GetAll implements [InscriptionRepository].
func (i *inscriptionRepository) GetAll() []model.Operateur {
	panic("unimplemented")
}

// GetById implements [InscriptionRepository].
func (i *inscriptionRepository) GetById(id string) (model.Operateur, error) {
	panic("unimplemented")
}

// Save implements [InscriptionRepository].
func (i *inscriptionRepository) Save(classe model.Operateur) (string, error) {
	panic("unimplemented")
}

// Update implements [InscriptionRepository].
func (i *inscriptionRepository) Update(id string, classe model.Operateur) (string, error) {
	panic("unimplemented")
}

// constructeur
func NewInscriptionRepository(repo *gorm.DB) InscriptionRepository {
	return &inscriptionRepository{
		DB: repo,
	}
}
