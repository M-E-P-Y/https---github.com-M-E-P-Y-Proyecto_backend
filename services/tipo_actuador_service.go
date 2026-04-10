package services

import (
	"BackentSI/dto"
	"BackentSI/models"
	"BackentSI/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TipoActuadorService struct {
	Repo repository.TipoActuadorRepository
}

func (s TipoActuadorService) Crear(d dto.TipoActuadorDTO) error {
	ta := models.TipoActuador{
		ID:     primitive.NewObjectID(),
		Nombre: d.Nombre,
		Codigo: d.Codigo,
	}
	return s.Repo.Insert(ta)
}

func (s TipoActuadorService) Listar() ([]models.TipoActuador, error) {
	return s.Repo.FindAll()
}
