package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Actuador struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// Llaves Foráneas
	IDNodo         primitive.ObjectID `bson:"id_nodo" json:"id_nodo"`
	IDTipoActuador primitive.ObjectID `bson:"id_tipo_actuador" json:"id_tipo_actuador"`

	EstadoSeguro bool `bson:"estado_seguro" json:"estado_seguro"` // Ej: true para encendido, false para apagado

	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
