package services

import (
	"BackentSI/dto"
	"BackentSI/models"
	"BackentSI/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TipoSensorService struct {
	Repo repository.TipoSensorRepository
}

func (s TipoSensorService) Crear(d dto.TipoSensorDTO) error {
	ts := models.TipoSensor{
		ID:     primitive.NewObjectID(),
		Nombre: d.Nombre,
		Codigo: d.Codigo,
	}
	return s.Repo.Insert(ts)
}

func (s TipoSensorService) Listar() ([]models.TipoSensor, error) {
	return s.Repo.FindAll()
}
