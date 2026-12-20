package riego

import (
	"encoding/csv"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"
)

const (
	formatoFechaRIA = "02/01/06"
	sinDatoRIA      = "n/d"
)

func (p *Planificador) cargarHistorico(historico io.Reader) error {
	lector := csv.NewReader(historico)
	lector.Comma = ';'
	cabecera, err := lector.Read()
	if err != nil {
		return err
	}
	columnas := columnasDe(cabecera)
	for {
		fila, err := lector.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if columnas.sinDato(fila) {
			continue
		}
		fecha, registro, err := columnas.leer(fila)
		if err != nil {
			return err
		}
		if err := p.registrar(fecha, registro); err != nil {
			return err
		}
	}
}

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

func (c columnasRIA) sinDato(fila []string) bool {
	return fila[c.precipitacion] == sinDatoRIA || fila[c.eto] == sinDatoRIA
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
