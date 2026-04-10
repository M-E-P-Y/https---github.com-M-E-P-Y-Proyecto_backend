package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Nodos struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	NombreUbicacion string             `bson:"nombre_ubicacion" json:"nombre_ubicacion"` // Ej: "Pabellón C - Aula 1"
	IPAsignada      string             `bson:"ip_asignada" json:"ip_asignada"`           // Ej: "192.168.1.50"

	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
