package repository

import (
	"BackentSI/config"
	"BackentSI/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

type RolRepository struct{}

func (r RolRepository) Insert(rol models.Rol) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := config.DB.Collection("roles").InsertOne(ctx, rol)
	return err
}

func (r RolRepository) FindAll() ([]models.Rol, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := config.DB.Collection("roles").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	var roles []models.Rol
	err = cursor.All(ctx, &roles)
	return roles, err
}
