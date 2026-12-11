package api

import (
	"github.com/Giankrp/umbra/engine/internal/events"
	"github.com/Giankrp/umbra/engine/internal/generator"
	"github.com/Giankrp/umbra/engine/internal/simulation"
	"github.com/Giankrp/umbra/engine/internal/world"
)

// Vistas del mundo para GET /api/world (docs/API.md): el alambre se despega
// de los tipos internos — si el modelo interno cambia, el contrato manda.
type salaVista struct {
	ID               string     `json:"id"`
	Tipo             string     `json:"tipo"`
	BBox             [4]float64 `json:"bbox"`
	NivelAgua        float64    `json:"nivelAgua"`
	Humedad          float64    `json:"humedad"`
	DeterioroInicial float64    `json:"deterioroInicial"`
	Danios           []string   `json:"danios"`
}

type maquinaVista struct {
	Desgaste float64    `json:"desgaste"`
	Estado   string     `json:"estado"`
	ID       string     `json:"id"`
	Posicion [3]float64 `json:"posicion"`
	Sala     string     `json:"sala"`
	Tipo     string     `json:"tipo"`
	Yaw      float64    `json:"yaw"`
}

type respuestaMundo struct {
	Acontecimientos  []events.Acontecimiento `json:"acontecimientos"`
	Corriente        bool                    `json:"corriente"` // red global v0 (regla de simulation)
	Config           generator.Config        `json:"config"`
	Maquinas         []maquinaVista          `json:"maquinas"`
	Salas            []salaVista             `json:"salas"`
	TiempoSimulado   int64                   `json:"tiempoSimulado"`
	VersionGenerador string                  `json:"versionGenerador"`
}

// vista construye la respuesta de GET /api/world (y de los endpoints que la
// devuelven actualizada). Orden por ID: world entrega los IDs ordenados y la
// respuesta NO debe cambiar entre llamadas equivalentes.
// PRECONDITION: con el mutex del motor tomado.
func vista(m *world.Mundo) respuestaMundo {
	resp := respuestaMundo{
		Corriente:        simulation.CorrienteDisponible(m),
		Config:           m.Plano.Config,
		VersionGenerador: m.Plano.VersionGenerador,
		TiempoSimulado:   m.TiempoSimulado,
		Salas:            make([]salaVista, 0, len(m.Salas)),
		Maquinas:         make([]maquinaVista, 0, len(m.Maquinas)),
		Acontecimientos:  append(make([]events.Acontecimiento, 0, len(m.Acontecimientos)), m.Acontecimientos...),
	}
	for _, id := range m.IDsSalas() {
		s := m.Salas[id]
		resp.Salas = append(resp.Salas, salaVista{
			ID: s.ID, Tipo: s.Tipo, BBox: s.BBox,
			NivelAgua: s.NivelAgua, Humedad: s.Humedad,
			DeterioroInicial: s.DeterioroInicial,
			Danios:           append(make([]string, 0, len(s.Danios)), s.Danios...),
		})
	}
	for _, id := range m.IDsMaquinas() {
		e := m.Maquinas[id]
		resp.Maquinas = append(resp.Maquinas, maquinaVista{
			ID: e.ID, Tipo: e.Tipo, Sala: e.SalaID,
			Posicion: e.Posicion, Yaw: e.Yaw, Estado: string(e.Estado),
			Desgaste: e.Desgaste,
		})
	}
	return resp
}
