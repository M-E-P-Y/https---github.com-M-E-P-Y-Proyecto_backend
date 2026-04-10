package dto

type HistorialDTO struct {
	IDSensor          *string `json:"id_sensor"`
	IDActuador        *string `json:"id_actuador"`
	DescripcionEvento string  `json:"descripcion_evento"`
}
