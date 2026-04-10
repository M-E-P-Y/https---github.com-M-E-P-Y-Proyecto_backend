package main

import (
	"BackentSI/config"
	"BackentSI/dto"
	"BackentSI/repository"
	"BackentSI/services"
	"context" // Añadido para MongoDB
	"log"
	"net/http"
	"time" // Añadido para la fecha de las alertas

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson" // Añadido
)

func main() {

	// 1. Inicializar la conexión a MongoDB
	err := config.Connect()
	if err != nil {
		log.Fatal("No se pudo conectar a la base de datos: ", err)
	}

	// 2. Inicializar Repositorios
	uRepo := repository.UsuariosRepository{}
	nRepo := repository.NodosRepository{}
	tsRepo := repository.TipoSensorRepository{}
	taRepo := repository.TipoActuadorRepository{}

	// 3. Inicializar Servicios
	uService := services.UsuarioService{Repo: uRepo}
	nService := services.NodosService{Repo: nRepo}
	tsService := services.TipoSensorService{Repo: tsRepo}
	taService := services.TipoActuadorService{Repo: taRepo}

	// 4. Configurar el servidor Gin
	r := gin.Default()

	// 5. Configuración de CORS
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 6. Grupo de rutas de la API
	api := r.Group("/api")
	{
		// --- NUEVAS RUTAS DE ALERTAS (HISTORIAL DE EVENTOS) ---

		// POST: Guardar alerta (Se llama desde React cuando hay movimiento o pánico)
		api.POST("/alertas", func(c *gin.Context) {
			var alerta map[string]interface{}
			if err := c.ShouldBindJSON(&alerta); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
				return
			}

			// Añadimos la fecha actual del servidor
			alerta["fecha"] = time.Now()

			collection := config.DB.Collection("historial_eventos")
			_, err := collection.InsertOne(context.TODO(), alerta)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar en Compass"})
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "Evento registrado en historial_eventos"})
		})

		// GET: Ver historial (Se llama desde la página de Historial en React)
		api.GET("/alertas", func(c *gin.Context) {
			collection := config.DB.Collection("historial_eventos")
			cursor, err := collection.Find(context.TODO(), bson.M{})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			var historial []bson.M
			if err = cursor.All(context.TODO(), &historial); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, historial)
		})

		// --- RESTO DE TUS RUTAS ---

		api.POST("/login", func(c *gin.Context) {
			var creds struct {
				Username string `json:"username"`
				Password string `json:"password"`
			}
			if err := c.ShouldBindJSON(&creds); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Formato de datos inválido"})
				return
			}
			user, err := uService.Login(creds.Username, creds.Password)
			if err != nil {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas"})
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "Login exitoso", "user": user})
		})

		api.GET("/usuarios", func(c *gin.Context) {
			res, err := uService.Listar()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})

		api.POST("/usuarios", func(c *gin.Context) {
			var d dto.UsuarioDTO
			if err := c.ShouldBindJSON(&d); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			if err := uService.Crear(d); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusCreated, gin.H{"message": "Usuario creado"})
		})

		api.GET("/nodos", func(c *gin.Context) {
			res, err := nService.Listar()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})

		api.GET("/tipos-sensores", func(c *gin.Context) {
			res, err := tsService.Listar()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})

		api.GET("/tipos-actuadores", func(c *gin.Context) {
			res, err := taService.Listar()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, res)
		})
	}

	// 7. Iniciar el servidor
	log.Println("🚀 Backend corriendo en http://localhost:8080")
	r.Run(":8080")
}
