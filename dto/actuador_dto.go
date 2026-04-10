package dto

type ActuadorDTO struct {
	IDNodo         string `json:"id_nodo"`
	IDTipoActuador string `json:"id_tipo_actuador"`
	EstadoSeguro   bool   `json:"estado_seguro"`
}
