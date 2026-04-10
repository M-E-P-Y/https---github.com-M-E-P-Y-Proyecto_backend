package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Sensor struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// Llaves Foráneas
	IDNodo       primitive.ObjectID `bson:"id_nodo" json:"id_nodo"`
	IDTipoSensor primitive.ObjectID `bson:"id_tipo_sensor" json:"id_tipo_sensor"`

	CreatedAt time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time  `bson:"updated_at" json:"updated_at"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
