package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type HistorialEventos struct {
	ID primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	// Llaves Foráneas (Opcionales dependiendo de quién generó el evento)
	IDSensor   *primitive.ObjectID `bson:"id_sensor,omitempty" json:"id_sensor,omitempty"`
	IDActuador *primitive.ObjectID `bson:"id_actuador,omitempty" json:"id_actuador,omitempty"`

	DescripcionEvento string    `bson:"descripcion_evento" json:"descripcion_evento"`
	Timestamp         time.Time `bson:"timestamp" json:"timestamp"`
}
