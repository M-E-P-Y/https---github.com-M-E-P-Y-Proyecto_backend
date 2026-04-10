package services

import (
	"BackentSI/dto"
	"BackentSI/models"
	"BackentSI/repository"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ActuadorService struct {
	Repo repository.ActuadorRepository
}

func (s ActuadorService) Crear(d dto.ActuadorDTO) error {
	// Convertimos los strings de las FK a ObjectID
	nodoID, err := primitive.ObjectIDFromHex(d.IDNodo)
	if err != nil {
		return errors.New("id_nodo inválido")
	}

	tipoID, err := primitive.ObjectIDFromHex(d.IDTipoActuador)
	if err != nil {
		return errors.New("id_tipo_actuador inválido")
	}

	nuevoActuador := models.Actuador{
		ID:             primitive.NewObjectID(),
		IDNodo:         nodoID,
		IDTipoActuador: tipoID,
		EstadoSeguro:   d.EstadoSeguro,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	return s.Repo.Insert(nuevoActuador)
}

func (s ActuadorService) Listar() ([]models.Actuador, error) {
	return s.Repo.FindAll()
}
