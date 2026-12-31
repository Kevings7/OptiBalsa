package riego

type Milimetros float64

const MinimoMilimetros Milimetros = 0

type RegistroClimatico struct {
	precipitacion Milimetros
	eto           Milimetros
}

func NewRegistroClimatico(precipitacion, eto Milimetros) RegistroClimatico {
	return RegistroClimatico{precipitacion: precipitacion, eto: eto}
}

func (r RegistroClimatico) NecesidadRiego() Milimetros {
	return max(r.eto-r.precipitacion, MinimoMilimetros)
}
