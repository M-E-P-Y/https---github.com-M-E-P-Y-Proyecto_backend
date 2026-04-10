package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Alerta struct {
	ID      primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Tipo    string             `bson:"tipo" json:"tipo"`
	Mensaje string             `bson:"mensaje" json:"mensaje"`
	Nivel   string             `bson:"nivel" json:"nivel"`
	Fecha   time.Time          `bson:"fecha" json:"fecha"`
}
