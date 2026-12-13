package riego

import (
	"errors"
	"testing"
)

func crearRegistro(t *testing.T, precipitacion, eto Milimetros) RegistroClimatico {
	t.Helper()
	registro, err := NewRegistroClimatico(precipitacion, eto)
	if err != nil {
		t.Fatal(err)
	}
	return registro
}

func TestNewRegistroClimaticoRechazaPrecipitacionNegativa(t *testing.T) {
	_, err := NewRegistroClimatico(-1, 6)
	if !errors.Is(err, ValorNegativoError{Variable: "precipitación", Valor: -1}) {
		t.Errorf("se esperaba ValorNegativoError de la precipitación, se obtuvo %v", err)
	}
}

func TestNewRegistroClimaticoRechazaEToNegativa(t *testing.T) {
	_, err := NewRegistroClimatico(0, -1)
	if !errors.Is(err, ValorNegativoError{Variable: "ETo", Valor: -1}) {
		t.Errorf("se esperaba ValorNegativoError de la ETo, se obtuvo %v", err)
	}
}

func TestNecesidadRiegoEsLaEToMenosLaPrecipitacionSinSerNegativa(t *testing.T) {
	casos := map[string][3]Milimetros{
		"día seco":                   {0, 6, 6},
		"día con algo de lluvia":     {2, 6, 4},
		"día con más lluvia que ETo": {10, 6, 0},
	}
	for descripcion, c := range casos {
		if necesidadRiego := crearRegistro(t, c[0], c[1]).NecesidadRiego(); necesidadRiego != c[2] {
			t.Errorf("%s: se esperaba %.2f, se obtuvo %.2f", descripcion, c[2], necesidadRiego)
		}
	}
}
