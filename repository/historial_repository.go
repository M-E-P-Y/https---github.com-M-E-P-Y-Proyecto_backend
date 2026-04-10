package repository

import (
	"BackentSI/config"
	"BackentSI/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type HistorialRepository struct{}

func (r HistorialRepository) Insert(h models.HistorialEventos) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := config.DB.Collection("historial_eventos").InsertOne(ctx, h)
	return err
}

func (r HistorialRepository) FindAll() ([]models.HistorialEventos, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := config.DB.Collection("historial_eventos").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	var historial []models.HistorialEventos
	err = cursor.All(ctx, &historial)
	return historial, err
}
