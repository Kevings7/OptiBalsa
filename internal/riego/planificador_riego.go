package riego

import (
	"fmt"
	"io"
	"slices"
	"time"
)

const (
	DiasEntreRecargas      = 14
	AniosHistorico         = 5
	ProporcionMaximaDiaria = 0.5
	formatoFecha           = "02/01/2006"
)

type PorcentajeBalsa float64

const (
	MinimoReserva PorcentajeBalsa = 0
	MaximoReserva PorcentajeBalsa = 100
)

type Plan [DiasEntreRecargas]PorcentajeBalsa

type NecesidadesRiego [DiasEntreRecargas]Milimetros

type PorcentajeReservaFueraDeRangoError struct {
	Porcentaje PorcentajeBalsa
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
	reserva   PorcentajeBalsa
	historico map[time.Time]RegistroClimatico
}

func NewPlanificador(reserva PorcentajeBalsa, historico io.Reader) (*Planificador, error) {
	if reserva < MinimoReserva || reserva > MaximoReserva {
		return nil, PorcentajeReservaFueraDeRangoError{Porcentaje: reserva}
	}
	planificador := &Planificador{
		reserva:   reserva,
		historico: make(map[time.Time]RegistroClimatico),
	}
	if err := planificador.cargarHistorico(historico); err != nil {
		return nil, err
	}
	return planificador, nil
}

func (p *Planificador) registrar(fecha time.Time, registro RegistroClimatico) error {
	if _, existe := p.historico[fecha]; existe {
		return FechaRepetidaError{Fecha: fecha}
	}
	p.historico[fecha] = registro
	return nil
}

func (p *Planificador) Planificar(inicio time.Time) (Plan, error) {
	primerDia := soloDia(inicio)
	necesidadesRiego, err := p.necesidadesRiegoDelPeriodo(primerDia)
	if err != nil {
		return Plan{}, err
	}
	return repartir(necesidadesRiego.descontar(p.lluviaSobrante(primerDia)), p.reserva), nil
}

func (p *Planificador) lluviaSobrante(primerDia time.Time) Milimetros {
	var sobrante Milimetros
	for atras := DiasEntreRecargas; atras >= 1; atras-- {
		registro := p.historico[primerDia.AddDate(0, 0, -atras)]
		sobrante = max(sobrante+registro.precipitacion-registro.eto, MinimoMilimetros)
	}
	return sobrante
}

func (n NecesidadesRiego) descontar(lluvia Milimetros) NecesidadesRiego {
	for i, necesidadRiego := range n {
		aprovechada := min(necesidadRiego, lluvia)
		n[i] -= aprovechada
		lluvia -= aprovechada
	}
	return n
}

func (p *Planificador) necesidadesRiegoDelPeriodo(inicio time.Time) (NecesidadesRiego, error) {
	var necesidadesRiego NecesidadesRiego
	for i := range necesidadesRiego {
		necesidadRiego, err := p.necesidadRiegoEsperada(inicio.AddDate(0, 0, i))
		if err != nil {
			return NecesidadesRiego{}, err
		}
		necesidadesRiego[i] = necesidadRiego
	}
	return necesidadesRiego, nil
}

func (p *Planificador) necesidadRiegoEsperada(dia time.Time) (Milimetros, error) {
	var suma Milimetros
	var anios int
	for atras := 1; atras <= AniosHistorico; atras++ { 
		anterior := dia.AddDate(-atras, 0, 0)
		if registro, existe := p.historico[anterior]; existe && anterior.Day() == dia.Day() {
			suma += registro.NecesidadRiego()
			anios++
		}
	}
	if anios == 0 {
		return 0, SinHistoricoError{Fecha: dia}
	}
	return suma / Milimetros(anios), nil
}

func repartir(necesidadesRiego NecesidadesRiego, reserva PorcentajeBalsa) Plan {
	tope := reserva * ProporcionMaximaDiaria
	plan := proporcional(necesidadesRiego, reserva)
	excedido := slices.IndexFunc(plan[:], func(porcentaje PorcentajeBalsa) bool {
		return porcentaje > tope
	})
	if excedido < 0 {
		return plan
	}
	necesidadesRiego[excedido] = 0
	plan = proporcional(necesidadesRiego, reserva-tope)
	plan[excedido] = tope
	return plan
}

func proporcional(necesidadesRiego NecesidadesRiego, cantidad PorcentajeBalsa) Plan {
	var plan Plan
	var total Milimetros
	for _, necesidadRiego := range necesidadesRiego {
		total += necesidadRiego
	}
	if total == 0 {
		return plan
	}
	for i, necesidadRiego := range necesidadesRiego {
		plan[i] = cantidad * PorcentajeBalsa(necesidadRiego/total)
	}
	return plan
}

func soloDia(fecha time.Time) time.Time {
	return time.Date(fecha.Year(), fecha.Month(), fecha.Day(), 0, 0, 0, 0, time.UTC)
}
