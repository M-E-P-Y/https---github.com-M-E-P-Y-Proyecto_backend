package services

import (
	"BackentSI/dto"
	"BackentSI/models"
	"BackentSI/repository"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SensorService struct {
	Repo repository.SensorRepository
}

func (s SensorService) Crear(d dto.SensorDTO) error {
	// Conversión de strings a ObjectID (Simulando la integridad referencial)
	nodoID, err := primitive.ObjectIDFromHex(d.IDNodo)
	if err != nil {
		return errors.New("id_nodo inválido")
	}

	tipoID, err := primitive.ObjectIDFromHex(d.IDTipoSensor)
	if err != nil {
		return errors.New("id_tipo_sensor inválido")
	}

	nuevoSensor := models.Sensor{
		ID:           primitive.NewObjectID(),
		IDNodo:       nodoID,
		IDTipoSensor: tipoID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	return s.Repo.Insert(nuevoSensor)
}

func (s SensorService) Listar() ([]models.Sensor, error) {
	return s.Repo.FindAll()
}
