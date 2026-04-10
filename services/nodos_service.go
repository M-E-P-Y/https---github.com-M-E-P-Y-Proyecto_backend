package services

import (
	"BackentSI/dto"
	"BackentSI/models"
	"BackentSI/repository"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NodosService struct {
	Repo repository.NodosRepository
}

func (s NodosService) Crear(d dto.NodosDTO) error {
	nuevoNodo := models.Nodos{
		ID:              primitive.NewObjectID(),
		NombreUbicacion: d.NombreUbicacion,
		IPAsignada:      d.IPAsignada,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	return s.Repo.Insert(nuevoNodo)
}

func (s NodosService) Listar() ([]models.Nodos, error) {
	return s.Repo.FindAll()
}
