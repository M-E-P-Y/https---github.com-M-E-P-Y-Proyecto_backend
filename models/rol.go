package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Rol struct {
	ID     primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Nombre string             `bson:"nombre" json:"nombre"` // "Administrador" o "Usuario"
	Codigo int                `bson:"codigo" json:"codigo"` // 1 o 2
}
