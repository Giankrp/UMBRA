// Package events define los acontecimientos del mundo (docs/SIMULATION.md):
// el registro ordenado de transiciones relevantes. Es DATO PURO — quien
// decide cuándo ocurre un acontecimiento es `simulation` (o el límite, para
// las acciones del usuario).
package events

// HistorialMaximo el mundo en memoria guarda como mucho los N
// acontecimientos más recientes (FIFO; docs/SIMULATION.md: historial acotado).
const HistorialMaximo = 120

// Acontecimiento una transición observada, con el tiempo simulado (nunca
// reloj real) en el que ocurrió.
type Acontecimiento struct {
	Tiempo  int64  `json:"tiempo"`
	Codigo  string `json:"codigo"`
	Sala    string `json:"sala,omitempty"`
	Maquina string `json:"maquina,omitempty"`
	Mensaje string `json:"mensaje,omitempty"`
}

// Códigos v0 implementados.
const (
	MaquinaEncendida = "maquina-encendida"
	MaquinaApagada   = "maquina-apagada"
	MaquinaAveriada  = "maquina-averiada"
	SalaAnegada      = "sala-anegada"
	SalaSecada       = "sala-secada"
)

// Registrar añade un acontecimiento al historial recortando a
// HistorialMaximo (descarta lo más viejo). Determinista: el orden de
// registro es el de las transiciones detectadas, nunca de maps.
func Registrar(historial *[]Acontecimiento, a Acontecimiento) {
	*historial = append(*historial, a)
	if len(*historial) > HistorialMaximo {
		recorte := make([]Acontecimiento, HistorialMaximo)
		copy(recorte, (*historial)[len(*historial)-HistorialMaximo:])
		*historial = recorte
	}
}
