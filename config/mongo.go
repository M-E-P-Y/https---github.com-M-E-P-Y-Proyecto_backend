package config

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson" // Añadido para la verificación
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func Connect() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// URI conectada a tu Cluster en Atlas
	clientOptions := options.Client().ApplyURI("mongodb+srv://admineduard:mkueiPN2WiiKiE%40@clustertest.2qeksdd.mongodb.net/?appName=ClusterTest")

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return err
	}

	// Ping para asegurar que el túnel está abierto
	err = client.Ping(ctx, nil)
	if err != nil {
		fmt.Println("❌ Error crítico: No se pudo conectar a MongoDB")
		return err
	}

	fmt.Println("✅ Conectado a MongoDB Atlas exitosamente")

	// Seleccionamos la base de datos SIMAP
	DB = client.Database("SIMAP")

	// --- BLOQUE DE VERIFICACIÓN ---
	// Esto te dirá en la terminal si Go realmente ve tus usuarios de Compass
	count, _ := DB.Collection("usuarios").CountDocuments(ctx, bson.M{})
	if count == 0 {
		fmt.Println("⚠️  ALERTA: Go está conectado, pero la colección 'usuarios' está VACÍA en Compass.")
	} else {
		fmt.Printf("👥 ÉXITO: Go detectó %d usuarios registrados.\n", count)
	}
	// ------------------------------

	return nil
}
