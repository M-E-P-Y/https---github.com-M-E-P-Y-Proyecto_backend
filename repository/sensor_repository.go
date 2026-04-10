package repository

import (
	"BackentSI/config"
	"BackentSI/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type SensorRepository struct{}

func (r SensorRepository) Insert(s models.Sensor) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := config.DB.Collection("sensores").InsertOne(ctx, s)
	return err
}

func (r SensorRepository) FindAll() ([]models.Sensor, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := config.DB.Collection("sensores").Find(ctx, bson.M{"deleted_at": nil})
	if err != nil {
		return nil, err
	}
	var sensores []models.Sensor
	err = cursor.All(ctx, &sensores)
	return sensores, err
}
