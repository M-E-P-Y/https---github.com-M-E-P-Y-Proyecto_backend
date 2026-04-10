package services

import (
	"BackentSI/dto"
	"BackentSI/models"
	"BackentSI/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RolService struct {
	Repo repository.RolRepository
}

func (s RolService) Crear(d dto.RolDTO) error {
	nuevoRol := models.Rol{
		ID:     primitive.NewObjectID(),
		Nombre: d.Nombre,
		Codigo: d.Codigo,
	}
	return s.Repo.Insert(nuevoRol)
}

func (s RolService) Listar() ([]models.Rol, error) {
	return s.Repo.FindAll()
}
