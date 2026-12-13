package riego

import (
	"errors"
	"math"
	"testing"
	"time"
)

var inicioPeriodo = time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)

func crearPlanificador(t *testing.T, reserva PorcentajeBalsa) *Planificador {
	t.Helper()
	planificador, err := NewPlanificador(reserva)
	if err != nil {
		t.Fatal(err)
	}
	return planificador
}

func registrar(t *testing.T, planificador *Planificador, fecha time.Time, registro RegistroClimatico) {
	t.Helper()
	if err := planificador.RegistrarClima(fecha, registro); err != nil {
		t.Fatal(err)
	}
}

func planificadorConNecesidadesRiego(t *testing.T, necesidadesRiego NecesidadesRiego) *Planificador {
	t.Helper()
	planificador := crearPlanificador(t, 80)
	for atras := 1; atras <= AniosHistorico; atras++ {
		for i, necesidadRiego := range necesidadesRiego {
			registrar(t, planificador, inicioPeriodo.AddDate(-atras, 0, i), crearRegistro(t, 0, necesidadRiego))
		}
	}
	return planificador
}

func planificar(t *testing.T, necesidadesRiego NecesidadesRiego) Plan {
	t.Helper()
	plan, err := planificadorConNecesidadesRiego(t, necesidadesRiego).Planificar(inicioPeriodo)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func comprobarError[E error](t *testing.T, err error) {
	t.Helper()
	var esperado E
	if !errors.As(err, &esperado) {
		t.Fatalf("se esperaba %T, se obtuvo %v", esperado, err)
	}
}

func suma(plan Plan) PorcentajeBalsa {
	var total PorcentajeBalsa
	for _, porcentaje := range plan {
		total += porcentaje
	}
	return total
}

func casiIgual(a, b PorcentajeBalsa) bool {
	return math.Abs(float64(a-b)) < 1e-9
}

func TestNewPlanificadorRechazaReservaFueraDeRango(t *testing.T) {
	for _, reserva := range []PorcentajeBalsa{MinimoReserva - 1, MaximoReserva + 0.1} {
		_, err := NewPlanificador(reserva)
		comprobarError[PorcentajeReservaFueraDeRangoError](t, err)
	}
}

func TestNewPlanificadorAceptaReservaEnLosLimites(t *testing.T) {
	for _, reserva := range []PorcentajeBalsa{MinimoReserva, MaximoReserva} {
		crearPlanificador(t, reserva)
	}
}

func TestRegistrarClimaRechazaFechaRepetida(t *testing.T) {
	planificador, fecha := crearPlanificador(t, 80), time.Date(2015, time.December, 29, 0, 0, 0, 0, time.UTC)
	registrar(t, planificador, fecha, crearRegistro(t, 0, 6))
	comprobarError[FechaRepetidaError](t, planificador.RegistrarClima(fecha.Add(12*time.Hour), crearRegistro(t, 0, 6)))
}

func TestNecesidadRiegoEsperadaEsLaMediaDeCadaAnio(t *testing.T) {
	planificador, dia := crearPlanificador(t, 80), inicioPeriodo.AddDate(0, 0, 2)
	registrar(t, planificador, dia.AddDate(-1, 0, 0), crearRegistro(t, 0, 6))
	registrar(t, planificador, dia.AddDate(-2, 0, 0), crearRegistro(t, 30, 6))
	registrar(t, planificador, dia.AddDate(-AniosHistorico-1, 0, 0), crearRegistro(t, 0, 100))
	if necesidadRiego, err := planificador.necesidadRiegoEsperada(dia); err != nil || necesidadRiego != 3 {
		t.Errorf("se esperaba una necesidad de riego de 3.00 sin error, se obtuvo %.2f y %v", necesidadRiego, err)
	}
}

func TestNecesidadRiegoEsperadaFallaSinHistoricoDelDia(t *testing.T) {
	_, err := crearPlanificador(t, 80).necesidadRiegoEsperada(inicioPeriodo)
	comprobarError[SinHistoricoError](t, err)
}

func TestPlanificarSinHistoricoIndicaElPrimerDia(t *testing.T) {
	_, err := crearPlanificador(t, 80).Planificar(inicioPeriodo)
	if !errors.Is(err, SinHistoricoError{Fecha: inicioPeriodo}) {
		t.Errorf("se esperaba SinHistoricoError para el %v, se obtuvo %v", inicioPeriodo, err)
	}
}

func TestPlanificarConHistoricoSoloDelPrimerDiaIndicaElSegundo(t *testing.T) {
	planificador, segundoDia := crearPlanificador(t, 80), inicioPeriodo.AddDate(0, 0, 1)
	registrar(t, planificador, inicioPeriodo.AddDate(-1, 0, 0), crearRegistro(t, 0, 6))
	_, err := planificador.Planificar(inicioPeriodo)
	if !errors.Is(err, SinHistoricoError{Fecha: segundoDia}) {
		t.Errorf("se esperaba SinHistoricoError para el %v, se obtuvo %v", segundoDia, err)
	}
}

func TestPlanificarRepartePorNecesidadRiegoSinSuperarLaReserva(t *testing.T) {
	plan := planificar(t, NecesidadesRiego{8, 4, 0, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6})
	if !casiIgual(suma(plan), 80) || plan[0] <= plan[1] || plan[2] != 0 {
		t.Errorf("se esperaba suma 80, día 1 mayor que día 2 y día 3 a 0, se obtuvo %v", plan)
	}
}

func TestPlanificarSinNecesidadRiegoNoAsignaAgua(t *testing.T) {
	if plan := planificar(t, NecesidadesRiego{}); suma(plan) != 0 {
		t.Errorf("se esperaba un plan vacío, se obtuvo %v", plan)
	}
}

func TestPlanificarNingunDiaSuperaLaMitadDeLaReserva(t *testing.T) {
	plan := planificar(t, NecesidadesRiego{20, 1, 1})
	if !casiIgual(plan[0], 40) || !casiIgual(plan[1], 20) || !casiIgual(suma(plan), 80) {
		t.Errorf("se esperaba 40 para el día 1, 20 para el día 2 y suma 80, se obtuvo %v", plan)
	}
}

func TestPlanificarConUnSoloDiaConNecesidadRiegoLeAsignaSoloLaMitad(t *testing.T) {
	plan := planificar(t, NecesidadesRiego{0, 0, 5})
	if !casiIgual(plan[2], 40) || !casiIgual(suma(plan), 40) {
		t.Errorf("se esperaba 40 solo para el día 3 y suma 40, se obtuvo %v", plan)
	}
}
