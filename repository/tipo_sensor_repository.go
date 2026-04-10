package repository

import (
	"BackentSI/config"
	"BackentSI/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type TipoSensorRepository struct{}

func (r TipoSensorRepository) Insert(ts models.TipoSensor) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := config.DB.Collection("tipos_sensores").InsertOne(ctx, ts)
	return err
}

func (r TipoSensorRepository) FindAll() ([]models.TipoSensor, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := config.DB.Collection("tipos_sensores").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	var tipos []models.TipoSensor
	err = cursor.All(ctx, &tipos)
	return tipos, err
}
