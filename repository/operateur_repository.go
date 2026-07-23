package repository

import (
	"backendschool/model"

	"gorm.io/gorm"
)

type OperateurRepository interface {
	Save(classe model.Operateur) (string, error)
	GetAll() []model.Operateur
	GetById(id string) (model.Operateur, error)
	Delete(id string) (string, error)
	Update(id string, classe model.Operateur) (string, error)
}
type operateurRepository struct {
	DB *gorm.DB
}

// Delete implements [OperateurRepository].
func (o *operateurRepository) Delete(id string) (string, error) {
	panic("unimplemented")
}

// GetAll implements [OperateurRepository].
func (o *operateurRepository) GetAll() []model.Operateur {
	panic("unimplemented")
}

// GetById implements [OperateurRepository].
func (o *operateurRepository) GetById(id string) (model.Operateur, error) {
	panic("unimplemented")
}

// Save implements [OperateurRepository].
func (o *operateurRepository) Save(classe model.Operateur) (string, error) {
	panic("unimplemented")
}

// Update implements [OperateurRepository].
func (o *operateurRepository) Update(id string, classe model.Operateur) (string, error) {
	panic("unimplemented")
}

// constructeur
func NewOperateurRepository(repo *gorm.DB) OperateurRepository {
	return &operateurRepository{
		DB: repo,
	}
}
