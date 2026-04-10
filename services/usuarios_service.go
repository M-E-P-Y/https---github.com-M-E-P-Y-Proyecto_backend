package services

import (
	"BackentSI/dto"
	"BackentSI/models"
	"BackentSI/repository"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UsuarioService struct {
	Repo repository.UsuariosRepository
}

// NUEVA FUNCIÓN: Login
func (s UsuarioService) Login(username string, password string) (*models.Usuarios, error) {
	// 1. Buscamos al usuario por su nombre en la base de datos
	// Nota: Asegúrate de que tu Repo tenga el método FindByUsername
	user, err := s.Repo.FindByUsername(username)
	if err != nil {
		return nil, errors.New("usuario no encontrado")
	}

	// 2. Verificamos la contraseña
	// En esta etapa de práctica comparamos texto plano (en producción usarías bcrypt)
	if user.Password_hash != password {
		return nil, errors.New("contraseña incorrecta")
	}

	return user, nil
}

func (s UsuarioService) Crear(uDto dto.UsuarioDTO) error {
	rolID, err := primitive.ObjectIDFromHex(uDto.IDRol)
	if err != nil {
		return errors.New("el ID de rol proporcionado no es válido")
	}

	t := models.Usuarios{
		ID:            primitive.NewObjectID(),
		Username:      uDto.Username,
		Password_hash: uDto.Password_hash,
		IDRol:         rolID,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	return s.Repo.Insert(t)
}

func (s UsuarioService) Listar() ([]models.Usuarios, error) {
	return s.Repo.FindAll()
}

func (s UsuarioService) ObtenerPorID(id string) (*models.Usuarios, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("id inválido")
	}
	return s.Repo.FindByID(objectID)
}

func (s UsuarioService) Actualizar(id string, uDto dto.UsuarioDTO) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("id de usuario inválido")
	}

	update := bson.M{
		"username":   uDto.Username,
		"updated_at": time.Now(),
	}

	if uDto.IDRol != "" {
		rolID, _ := primitive.ObjectIDFromHex(uDto.IDRol)
		update["id_rol"] = rolID
	}

	return s.Repo.Update(objectID, update)
}

func (s UsuarioService) Eliminar(id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("id inválido")
	}
	return s.Repo.SoftDelete(objectID)
}
