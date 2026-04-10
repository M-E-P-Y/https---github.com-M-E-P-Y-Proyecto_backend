package repository

import (
	"BackentSI/config"
	"BackentSI/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type NodosRepository struct{}

func (r NodosRepository) Insert(n models.Nodos) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := config.DB.Collection("nodos").InsertOne(ctx, n)
	return err
}

func (r NodosRepository) FindAll() ([]models.Nodos, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := config.DB.Collection("nodos").Find(ctx, bson.M{"deleted_at": nil})
	if err != nil {
		return nil, err
	}
	var nodos []models.Nodos
	err = cursor.All(ctx, &nodos)
	return nodos, err
}
