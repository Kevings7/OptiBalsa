package riego

import (
	"strconv"
	"strings"
	"time"
)

const formatoFechaRIA = "02/01/06"

type columnasRIA struct {
	fecha, precipitacion, eto int
}

func columnasDe(cabecera []string) columnasRIA {
	var columnas columnasRIA
	for i, nombre := range cabecera {
		switch {
		case nombre == "FECHA":
			columnas.fecha = i
		case strings.HasSuffix(nombre, "Precip"):
			columnas.precipitacion = i
		case strings.HasSuffix(nombre, "ETo"):
			columnas.eto = i
		}
	}
	return columnas
}

func (c columnasRIA) leer(fila []string) (time.Time, RegistroClimatico, error) {
	fecha, err := time.Parse(formatoFechaRIA, fila[c.fecha])
	if err != nil {
		return time.Time{}, RegistroClimatico{}, err
	}
	precipitacion, err := strconv.ParseFloat(fila[c.precipitacion], 64)
	if err != nil {
		return time.Time{}, RegistroClimatico{}, err
	}
	eto, err := strconv.ParseFloat(fila[c.eto], 64)
	if err != nil {
		return time.Time{}, RegistroClimatico{}, err
	}
	registro, err := NewRegistroClimatico(Milimetros(precipitacion), Milimetros(eto))
	return fecha, registro, err
}
