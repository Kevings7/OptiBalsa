package riego

import (
	"errors"
	"testing"
)

func crearRegistro(t *testing.T, precipitacion, eto Milimetros) RegistroClimatico {
	t.Helper()
	registro, err := NewRegistroClimatico(30, 40, 2, 25, precipitacion, eto)
	if err != nil {
		t.Fatal(err)
	}
	return registro
}

func TestNewRegistroClimaticoRechazaHumedadFueraDeRango(t *testing.T) {
	for _, humedad := range []HumedadRelativa{MinimoHumedad - 1, MaximoHumedad + 1} {
		_, err := NewRegistroClimatico(30, humedad, 2, 25, 0, 6)
		comprobarError[HumedadFueraDeRangoError](t, err)
	}
}

func TestNewRegistroClimaticoRechazaValoresNegativos(t *testing.T) {
	casos := map[string]func() (RegistroClimatico, error){
		"viento":        func() (RegistroClimatico, error) { return NewRegistroClimatico(30, 40, -1, 25, 0, 6) },
		"radiación":     func() (RegistroClimatico, error) { return NewRegistroClimatico(30, 40, 2, -1, 0, 6) },
		"precipitación": func() (RegistroClimatico, error) { return NewRegistroClimatico(30, 40, 2, 25, -1, 6) },
		"ETo":           func() (RegistroClimatico, error) { return NewRegistroClimatico(30, 40, 2, 25, 0, -1) },
	}
	for variable, crear := range casos {
		_, err := crear()
		if !errors.Is(err, ValorNegativoError{Variable: variable, Valor: -1}) {
			t.Errorf("%s negativa: se obtuvo %v", variable, err)
		}
	}
}

func TestNewRegistroClimaticoAceptaValoresValidos(t *testing.T) {
	crearRegistro(t, 0, 6)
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
