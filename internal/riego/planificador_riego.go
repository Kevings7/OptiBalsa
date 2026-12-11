package riego

import (
	"fmt"
	"slices"
	"time"
)

const (
	DiasEntreRecargas      = 14
	AniosHistorico         = 5
	ProporcionMaximaDiaria = 0.5
	formatoFecha           = "02/01/2006"
)

type PorcentajeReservaFueraDeRangoError struct {
	Porcentaje float64
}

func (e PorcentajeReservaFueraDeRangoError) Error() string {
	return fmt.Sprintf("el porcentaje actual de la reserva (%.2f) debe estar entre 0 y 100", e.Porcentaje)
}

type FechaRepetidaError struct {
	Fecha time.Time
}

func (e FechaRepetidaError) Error() string {
	return fmt.Sprintf("ya existe un registro climático para el %s", e.Fecha.Format(formatoFecha))
}

type SinHistoricoError struct {
	Fecha time.Time
}

func (e SinHistoricoError) Error() string {
	return fmt.Sprintf("no hay registros de los últimos %d años para el %s", AniosHistorico, e.Fecha.Format(formatoFecha))
}

type PorcentajeDiario float64

type Planificador struct {
	porcentajeReserva float64
	historicoClima    map[time.Time]RegistroClimatico
	planDistribucion  [DiasEntreRecargas]PorcentajeDiario
}

func NewPlanificador(porcentajeReserva float64) (*Planificador, error) {
	if porcentajeReserva < 0 || porcentajeReserva > 100 {
		return nil, PorcentajeReservaFueraDeRangoError{Porcentaje: porcentajeReserva}
	}
	return &Planificador{
		porcentajeReserva: porcentajeReserva,
		historicoClima:    map[time.Time]RegistroClimatico{},
	}, nil
}

func (p *Planificador) RegistrarClima(fecha time.Time, registro RegistroClimatico) error {
	dia := soloDia(fecha)
	if _, existe := p.historicoClima[dia]; existe {
		return FechaRepetidaError{Fecha: dia}
	}
	p.historicoClima[dia] = registro
	return nil
}

func (p *Planificador) Planificar(inicio time.Time) ([DiasEntreRecargas]PorcentajeDiario, error) {
	var necesidades [DiasEntreRecargas]float64
	for i := range necesidades {
		necesidad, err := p.necesidadEsperada(soloDia(inicio).AddDate(0, 0, i))
		if err != nil {
			return [DiasEntreRecargas]PorcentajeDiario{}, err
		}
		necesidades[i] = necesidad
	}
	p.planDistribucion = repartir(necesidades, p.porcentajeReserva)
	return p.planDistribucion, nil
}

func (p *Planificador) necesidadEsperada(dia time.Time) (float64, error) {
	var suma float64
	var anios int
	for atras := 1; atras <= AniosHistorico; atras++ {
		anterior := mismoDiaAnios(dia, atras)
		registro, existe := p.historicoClima[anterior]
		if existe && anterior.Month() == dia.Month() {
			suma += registro.Necesidad()
			anios++
		}
	}
	if anios == 0 {
		return 0, SinHistoricoError{Fecha: dia}
	}
	return suma / float64(anios), nil
}

func repartir(necesidades [DiasEntreRecargas]float64, reserva float64) [DiasEntreRecargas]PorcentajeDiario {
	tope := reserva * ProporcionMaximaDiaria
	plan := proporcional(necesidades, reserva)
	excedido := slices.IndexFunc(plan[:], func(porcentaje PorcentajeDiario) bool {
		return float64(porcentaje) > tope
	})
	if excedido < 0 {
		return plan
	}
	resto := necesidades
	resto[excedido] = 0
	plan = proporcional(resto, reserva-tope)
	plan[excedido] = PorcentajeDiario(tope)
	return plan
}

func proporcional(necesidades [DiasEntreRecargas]float64, cantidad float64) [DiasEntreRecargas]PorcentajeDiario {
	var plan [DiasEntreRecargas]PorcentajeDiario
	var total float64
	for _, necesidad := range necesidades {
		total += necesidad
	}
	if total == 0 {
		return plan
	}
	for i, necesidad := range necesidades {
		plan[i] = PorcentajeDiario(cantidad * necesidad / total)
	}
	return plan
}

func soloDia(fecha time.Time) time.Time {
	return time.Date(fecha.Year(), fecha.Month(), fecha.Day(), 0, 0, 0, 0, time.UTC)
}

func mismoDiaAnios(dia time.Time, atras int) time.Time {
	return time.Date(dia.Year()-atras, dia.Month(), dia.Day(), 0, 0, 0, 0, time.UTC)
}
