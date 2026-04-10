package dto

type UsuarioDTO struct {
	Username      string `json:"username"`
	Password_hash string `json:"password"`
	IDRol         string `json:"id_rol"` // Recibimos el ID del rol como string desde el frontend
}
