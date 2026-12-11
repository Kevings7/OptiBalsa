package riego

import (
	"errors"
	"testing"
)

func crearRegistro(t *testing.T, precipitacion, eto float64) RegistroClimatico {
	t.Helper()
	registro, err := NewRegistroClimatico(30, 40, 2, 25, precipitacion, eto)
	if err != nil {
		t.Fatal(err)
	}
	return registro
}

func TestNewRegistroClimaticoRechazaHumedadFueraDeRango(t *testing.T) {
	for _, humedad := range []float64{-1, 101} {
		_, err := NewRegistroClimatico(30, humedad, 2, 25, 0, 6)
		comprobarError[HumedadFueraDeRangoError](t, err)
	}
}

func TestNewRegistroClimaticoRechazaValoresNegativos(t *testing.T) {
	casos := map[string][4]float64{
		"viento":        {-1, 25, 0, 6},
		"radiación":     {2, -1, 0, 6},
		"precipitación": {2, 25, -1, 6},
		"ETo":           {2, 25, 0, -1},
	}
	for variable, v := range casos {
		_, err := NewRegistroClimatico(30, 40, v[0], v[1], v[2], v[3])
		if !errors.Is(err, ValorNegativoError{Variable: variable, Valor: -1}) {
			t.Errorf("%s negativa: se obtuvo %v", variable, err)
		}
	}
}

func TestNewRegistroClimaticoAceptaValoresValidos(t *testing.T) {
	crearRegistro(t, 0, 6)
}

func TestNecesidadEsLaEToMenosLaPrecipitacionSinSerNegativa(t *testing.T) {
	casos := map[string][3]float64{
		"día seco":                   {0, 6, 6},
		"día con algo de lluvia":     {2, 6, 4},
		"día con más lluvia que ETo": {10, 6, 0},
	}
	for descripcion, c := range casos {
		if necesidad := crearRegistro(t, c[0], c[1]).Necesidad(); necesidad != c[2] {
			t.Errorf("%s: se esperaba %.2f, se obtuvo %.2f", descripcion, c[2], necesidad)
		}
	}
}
