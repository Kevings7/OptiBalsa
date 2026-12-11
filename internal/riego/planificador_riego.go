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

type PorcentajeReserva float64

const (
	MinimoReserva PorcentajeReserva = 0
	MaximoReserva PorcentajeReserva = 100
)

type PorcentajeDiario float64

type Plan [DiasEntreRecargas]PorcentajeDiario

type Necesidades [DiasEntreRecargas]Milimetros

type PorcentajeReservaFueraDeRangoError struct {
	Porcentaje PorcentajeReserva
}

func (e PorcentajeReservaFueraDeRangoError) Error() string {
	return fmt.Sprintf("porcentaje de reserva %v fuera de rango (%v-%v%%)", e.Porcentaje, MinimoReserva, MaximoReserva)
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

type Planificador struct {
	reserva   PorcentajeReserva
	historico map[time.Time]RegistroClimatico
	plan      Plan
}

func NewPlanificador(reserva PorcentajeReserva) (*Planificador, error) {
	if reserva < MinimoReserva || reserva > MaximoReserva {
		return nil, PorcentajeReservaFueraDeRangoError{Porcentaje: reserva}
	}
	return &Planificador{reserva: reserva, historico: map[time.Time]RegistroClimatico{}}, nil
}

func (p *Planificador) RegistrarClima(fecha time.Time, registro RegistroClimatico) error {
	dia := soloDia(fecha)
	if _, existe := p.historico[dia]; existe {
		return FechaRepetidaError{Fecha: dia}
	}
	p.historico[dia] = registro
	return nil
}

func (p *Planificador) Planificar(inicio time.Time) (Plan, error) {
	necesidades, err := p.necesidadesDelPeriodo(soloDia(inicio))
	if err != nil {
		return Plan{}, err
	}
	p.plan = repartir(necesidades, p.reserva)
	return p.plan, nil
}

func (p *Planificador) necesidadesDelPeriodo(inicio time.Time) (Necesidades, error) {
	var necesidades Necesidades
	for i := range necesidades {
		necesidad, err := p.necesidadEsperada(inicio.AddDate(0, 0, i))
		if err != nil {
			return Necesidades{}, err
		}
		necesidades[i] = necesidad
	}
	return necesidades, nil
}

func (p *Planificador) necesidadEsperada(dia time.Time) (Milimetros, error) {
	var suma Milimetros
	var anios int
	for atras := 1; atras <= AniosHistorico; atras++ {
		anterior := mismoDiaAnios(dia, atras)
		registro, existe := p.historico[anterior]
		if existe && anterior.Month() == dia.Month() {
			suma += registro.Necesidad()
			anios++
		}
	}
	if anios == 0 {
		return 0, SinHistoricoError{Fecha: dia}
	}
	return suma / Milimetros(anios), nil
}

func repartir(necesidades Necesidades, reserva PorcentajeReserva) Plan {
	tope := PorcentajeDiario(reserva * ProporcionMaximaDiaria)
	plan := proporcional(necesidades, PorcentajeDiario(reserva))
	excedido := slices.IndexFunc(plan[:], func(porcentaje PorcentajeDiario) bool {
		return porcentaje > tope
	})
	if excedido < 0 {
		return plan
	}
	necesidades[excedido] = 0
	plan = proporcional(necesidades, PorcentajeDiario(reserva)-tope)
	plan[excedido] = tope
	return plan
}

func proporcional(necesidades Necesidades, cantidad PorcentajeDiario) Plan {
	var plan Plan
	total := necesidades.total()
	if total == 0 {
		return plan
	}
	for i, necesidad := range necesidades {
		plan[i] = cantidad * PorcentajeDiario(necesidad/total)
	}
	return plan
}

func (n Necesidades) total() Milimetros {
	var total Milimetros
	for _, necesidad := range n {
		total += necesidad
	}
	return total
}

func soloDia(fecha time.Time) time.Time {
	return time.Date(fecha.Year(), fecha.Month(), fecha.Day(), 0, 0, 0, 0, time.UTC)
}

func mismoDiaAnios(dia time.Time, atras int) time.Time {
	return time.Date(dia.Year()-atras, dia.Month(), dia.Day(), 0, 0, 0, 0, time.UTC)
}
