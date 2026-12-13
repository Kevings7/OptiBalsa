package riego

import "fmt"

type Temperatura float64

type HumedadRelativa float64

type VelocidadViento float64

type Radiacion float64

type Milimetros float64

const (
	MinimoHumedad HumedadRelativa = 0
	MaximoHumedad HumedadRelativa = 100
)

type HumedadFueraDeRangoError struct {
	Humedad HumedadRelativa
}

func (e HumedadFueraDeRangoError) Error() string {
	return fmt.Sprintf("humedad relativa %v fuera de rango (%v-%v%%)", e.Humedad, MinimoHumedad, MaximoHumedad)
}

type ValorNegativoError struct {
	Variable string
	Valor    float64
}

func (e ValorNegativoError) Error() string {
	return fmt.Sprintf("la variable %s no puede ser negativa (valor aportado: %.2f)", e.Variable, e.Valor)
}

type RegistroClimatico struct {
	temperatura   Temperatura
	humedad       HumedadRelativa
	viento        VelocidadViento
	radiacion     Radiacion
	precipitacion Milimetros
	eto           Milimetros
}

func NewRegistroClimatico(temperatura Temperatura, humedad HumedadRelativa, viento VelocidadViento, radiacion Radiacion, precipitacion, eto Milimetros) (RegistroClimatico, error) {
	if humedad < MinimoHumedad || humedad > MaximoHumedad {
		return RegistroClimatico{}, HumedadFueraDeRangoError{Humedad: humedad}
	}
	if err := comprobarNoNegativos(viento, radiacion, precipitacion, eto); err != nil {
		return RegistroClimatico{}, err
	}
	return RegistroClimatico{temperatura, humedad, viento, radiacion, precipitacion, eto}, nil
}

func comprobarNoNegativos(viento VelocidadViento, radiacion Radiacion, precipitacion, eto Milimetros) error {
	valores := []ValorNegativoError{
		{"viento", float64(viento)},
		{"radiación", float64(radiacion)},
		{"precipitación", float64(precipitacion)},
		{"ETo", float64(eto)},
	}
	for _, valor := range valores {
		if valor.Valor < 0 {
			return valor
		}
	}
	return nil
}

func (r RegistroClimatico) NecesidadRiego() Milimetros {
	return max(r.eto-r.precipitacion, 0)
}
