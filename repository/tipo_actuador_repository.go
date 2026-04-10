package repository

import (
	"BackentSI/config"
	"BackentSI/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type TipoActuadorRepository struct{}

func (r TipoActuadorRepository) Insert(ta models.TipoActuador) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := config.DB.Collection("tipos_actuadores").InsertOne(ctx, ta)
	return err
}

func (r TipoActuadorRepository) FindAll() ([]models.TipoActuador, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := config.DB.Collection("tipos_actuadores").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	var tipos []models.TipoActuador
	err = cursor.All(ctx, &tipos)
	return tipos, err
}
