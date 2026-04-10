package repository

import (
	"BackentSI/config"
	"BackentSI/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type ActuadorRepository struct{}

func (r ActuadorRepository) Insert(a models.Actuador) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := config.DB.Collection("actuadores").InsertOne(ctx, a)
	return err
}

func (r ActuadorRepository) FindAll() ([]models.Actuador, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := config.DB.Collection("actuadores").Find(ctx, bson.M{"deleted_at": nil})
	if err != nil {
		return nil, err
	}
	var actuadores []models.Actuador
	err = cursor.All(ctx, &actuadores)
	return actuadores, err
}
