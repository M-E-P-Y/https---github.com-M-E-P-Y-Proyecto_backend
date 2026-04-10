package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type TipoActuador struct {
	ID     primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Nombre string             `bson:"nombre" json:"nombre"` // Ej: "Sirena"
	Codigo int                `bson:"codigo" json:"codigo"` // Ej: 1, 2, 3
}
