package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type TipoSensor struct {
	ID     primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Nombre string             `bson:"nombre" json:"nombre"` // Ejemplo: "Ultrasonico"
	Codigo int                `bson:"codigo" json:"codigo"` // Ejemplo: 1, 2, 3
}
