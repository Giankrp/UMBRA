package generator

// Plano es el resultado de la generación: la descripción estructurada que el
// visor ensambla y el mundo simula. El contrato (campos, rangos, semántica)
// vive en docs/API.md — aquí solo la forma.

// Plano habitaciones sobre la retícula + colocaciones derivadas de sus
// bordes/vértices (convención: docs/PROCEDURAL-GENERATION.md) + entidades.
type Plano struct {
	VersionGenerador string       `json:"versionGenerador"`
	Config           Config       `json:"config"`
	Habitaciones     []Habitacion `json:"habitaciones"`
	Colocaciones     []Colocacion `json:"colocaciones"`
	Entidades        []Entidad    `json:"entidades"`
}

// Habitacion rectángulo en planta. BBox = [x0, z0, w, d] en metros, esquina
// sobre la retícula de 4 m; el interior enrasado a la línea (convención).
// DeterioroInicial (0–1) y Danios son datos de partida generados por el PRNG;
// la simulación podrá evolucionarlos más adelante.
type Habitacion struct {
	ID               string     `json:"id"`
	Tipo             string     `json:"tipo"`
	BBox             [4]float64 `json:"bbox"`
	DeterioroInicial float64    `json:"deterioroInicial"`
	Danios           []string   `json:"danios"`
}

// Colocacion una instancia de módulo del catálogo. Posición = centro del
// borde + desplazamiento exterior pactado; Yaw en radianes alrededor de Y
// (pivotes: docs/decisions/0003-asset-conventions.md). Material es la variante
// de superficie (set CC0 por nombre, ADR-0005); Tinte el multiplicador RGB
// de la pieza, generado por el PRNG según deterioro/edad.
type Colocacion struct {
	Modulo     string     `json:"modulo"`
	Habitacion string     `json:"habitacion"`
	Posicion   [3]float64 `json:"posicion"`
	Yaw        float64    `json:"yaw"`
	Material   string     `json:"material,omitempty"`
	Tinte      []float64  `json:"tinte,omitempty"`
}

// Entidad máquina u objeto colocado (generador, bomba, cuadro eléctrico,
// depósito…). El plano solo lleva su colocación; el estado simulado vive en
// `world`/`simulation`.
type Entidad struct {
	ID         string     `json:"id"`
	Tipo       string     `json:"tipo"`
	Habitacion string     `json:"habitacion"`
	Posicion   [3]float64 `json:"posicion"`
	Yaw        float64    `json:"yaw"`
}
