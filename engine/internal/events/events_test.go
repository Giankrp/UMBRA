package events

import "testing"

// El historial es FIFO acotado: al desbordar se descarta lo más viejo y el
// orden relativo de los recientes se preserva.
func TestRegistrarRecortaMasViejo(t *testing.T) {
	var h []Acontecimiento
	for i := range HistorialMaximo + 50 {
		Registrar(&h, Acontecimiento{Tiempo: int64(i), Codigo: SalaAnegada, Sala: itoa(i)})
	}
	if len(h) != HistorialMaximo {
		t.Fatalf("historial %d, want %d", len(h), HistorialMaximo)
	}
	if h[0].Tiempo != 50 || h[len(h)-1].Tiempo != int64(HistorialMaximo+49) {
		t.Errorf("recorte incorrecto: primeros %d, últimos %d", h[0].Tiempo, h[len(h)-1].Tiempo)
	}
	for i := 1; i < len(h); i++ {
		if h[i].Tiempo <= h[i-1].Tiempo {
			t.Fatal("el historial perdió el orden cronológico")
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
