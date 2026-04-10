package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Usuarios struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username      string             `bson:"username" json:"username"`
	Password_hash string             `bson:"password_hash" json:"-"`

	// Esta es la FK que conecta con el ID de la colección roles
	IDRol primitive.ObjectID `bson:"id_rol" json:"id_rol"`

	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
