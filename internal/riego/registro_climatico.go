package riego

import "fmt"

type Milimetros float64

type ValorNegativoError struct {
	Variable string
	Valor    Milimetros
}

func (e ValorNegativoError) Error() string {
	return fmt.Sprintf("la variable %s no puede ser negativa (valor aportado: %.2f)", e.Variable, e.Valor)
}

type RegistroClimatico struct {
	precipitacion Milimetros
	eto           Milimetros
}

func NewRegistroClimatico(precipitacion, eto Milimetros) (RegistroClimatico, error) {
	if precipitacion < 0 {
		return RegistroClimatico{}, ValorNegativoError{Variable: "precipitación", Valor: precipitacion}
	}
	if eto < 0 {
		return RegistroClimatico{}, ValorNegativoError{Variable: "ETo", Valor: eto}
	}
	return RegistroClimatico{precipitacion: precipitacion, eto: eto}, nil
}

func (r RegistroClimatico) NecesidadRiego() Milimetros {
	return max(r.eto-r.precipitacion, 0)
}
