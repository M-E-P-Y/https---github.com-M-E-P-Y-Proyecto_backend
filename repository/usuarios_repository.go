package repository

import (
	"context"
	"errors"
	"time"

	"BackentSI/config"
	"BackentSI/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type UsuariosRepository struct{}

// NUEVA FUNCIÓN: FindByUsername
// Permite al servicio buscar un oficial por su matrícula/nombre para validar el acceso
func (r UsuariosRepository) FindByUsername(username string) (*models.Usuarios, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := config.DB.Collection("usuarios")
	var usuario models.Usuarios

	// Buscamos por username y verificamos que no esté borrado (Soft Delete)
	err := collection.FindOne(ctx, bson.M{
		"username": username,
		"$or": []bson.M{
			{"deleted_at": bson.M{"$exists": false}},
			{"deleted_at": nil},
		},
	}).Decode(&usuario)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("oficial no encontrado en el sistema")
		}
		return nil, err
	}

	return &usuario, nil
}

func (r UsuariosRepository) Insert(t models.Usuarios) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := config.DB.Collection("usuarios")

	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()

	_, err := collection.InsertOne(ctx, t)
	return err
}

func (r UsuariosRepository) FindAll() ([]models.Usuarios, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := config.DB.Collection("usuarios")

	filter := bson.M{
		"$or": []bson.M{
			{"deleted_at": bson.M{"$exists": false}},
			{"deleted_at": nil},
		},
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var usuarios []models.Usuarios
	err = cursor.All(ctx, &usuarios)

	return usuarios, err
}

func (r UsuariosRepository) FindByID(id primitive.ObjectID) (*models.Usuarios, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := config.DB.Collection("usuarios")
	var usuario models.Usuarios

	err := collection.FindOne(ctx, bson.M{
		"_id": id,
		"$or": []bson.M{
			{"deleted_at": bson.M{"$exists": false}},
			{"deleted_at": nil},
		},
	}).Decode(&usuario)

	if err != nil {
		return nil, err
	}
	return &usuario, nil
}

func (r UsuariosRepository) Update(id primitive.ObjectID, update bson.M) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := config.DB.Collection("usuarios")
	update["updated_at"] = time.Now()

	result, err := collection.UpdateOne(
		ctx,
		bson.M{"_id": id, "deleted_at": nil},
		bson.M{"$set": update},
	)

	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("usuario no encontrado o ya fue eliminado")
	}
	return nil
}

func (r UsuariosRepository) SoftDelete(id primitive.ObjectID) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	collection := config.DB.Collection("usuarios")
	now := time.Now()

	_, err := collection.UpdateOne(ctx,
		bson.M{"_id": id, "deleted_at": nil},
		bson.M{
			"$set": bson.M{
				"deleted_at": now,
				"updated_at": now,
			},
		},
	)
	return err
}
