package services

import (
	"BackentSI/dto"
	"BackentSI/models"
	"BackentSI/repository"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type HistorialService struct {
	Repo repository.HistorialRepository
}

func (s HistorialService) Crear(d dto.HistorialDTO) error {
	nuevoLog := models.HistorialEventos{
		ID:                primitive.NewObjectID(),
		DescripcionEvento: d.DescripcionEvento,
		Timestamp:         time.Now(),
	}

	// Si viene ID de Sensor, lo convertimos
	if d.IDSensor != nil && *d.IDSensor != "" {
		id, _ := primitive.ObjectIDFromHex(*d.IDSensor)
		nuevoLog.IDSensor = &id
	}

	// Si viene ID de Actuador, lo convertimos
	if d.IDActuador != nil && *d.IDActuador != "" {
		id, _ := primitive.ObjectIDFromHex(*d.IDActuador)
		nuevoLog.IDActuador = &id
	}

	return s.Repo.Insert(nuevoLog)
}

func (s HistorialService) Listar() ([]models.HistorialEventos, error) {
	return s.Repo.FindAll()
}
