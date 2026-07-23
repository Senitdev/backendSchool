package repository

import (
	"backendschool/model"

	"gorm.io/gorm"
)

type GroupeRepository interface {
	Save(classe model.Groupe) (string, error)
	GetAll() []model.Groupe
	GetById(id string) (model.Groupe, error)
	Delete(id string) (string, error)
	Update(id string, classe model.Groupe) (string, error)
}
type groupeRepository struct {
	DB *gorm.DB
}

// Delete implements [GroupeRepository].
func (g *groupeRepository) Delete(id string) (string, error) {
	panic("unimplemented")
}

// GetAll implements [GroupeRepository].
func (g *groupeRepository) GetAll() []model.Groupe {
	panic("unimplemented")
}

// GetById implements [GroupeRepository].
func (g *groupeRepository) GetById(id string) (model.Groupe, error) {
	panic("unimplemented")
}

// Save implements [GroupeRepository].
func (g *groupeRepository) Save(classe model.Groupe) (string, error) {
	panic("unimplemented")
}

// Update implements [GroupeRepository].
func (g *groupeRepository) Update(id string, classe model.Groupe) (string, error) {
	panic("unimplemented")
}

// constrcuteur
func NewGroupeRepository(repo *gorm.DB) GroupeRepository {
	return &groupeRepository{
		DB: repo,
	}
}
