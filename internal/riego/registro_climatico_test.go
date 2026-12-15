package riego

import "testing"

func crearRegistro(t *testing.T, precipitacion, eto Milimetros) RegistroClimatico {
	t.Helper()
	registro, err := NewRegistroClimatico(precipitacion, eto)
	if err != nil {
		t.Fatal(err)
	}
	return registro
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
