package riego

import (
	"errors"
	"math"
	"testing"
	"time"
)

var inicioPeriodo = time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)

func nuevoPlanificador(t *testing.T, reserva float64) *PlanificadorRiego {
	t.Helper()
	planificador, err := NuevoPlanificadorRiego(reserva)
	if err != nil {
		t.Fatal(err)
	}
	return planificador
}

func registrar(t *testing.T, planificador *PlanificadorRiego, fecha time.Time, registro RegistroClimatico) {
	t.Helper()
	if err := planificador.RegistrarClima(fecha, registro); err != nil {
		t.Fatal(err)
	}
}

func planificadorConNecesidades(t *testing.T, necesidades [DiasEntreRecargas]float64) *PlanificadorRiego {
	t.Helper()
	planificador := nuevoPlanificador(t, 80)
	for atras := 1; atras <= AniosHistorico; atras++ {
		for i, necesidad := range necesidades {
			registrar(t, planificador, inicioPeriodo.AddDate(-atras, 0, i), nuevoRegistro(t, 0, necesidad))
		}
	}
	return planificador
}

func planificar(t *testing.T, necesidades [DiasEntreRecargas]float64) [DiasEntreRecargas]PorcentajeRiego {
	t.Helper()
	plan, err := planificadorConNecesidades(t, necesidades).Planificar(inicioPeriodo)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func esperarError[E error](t *testing.T, err error) E {
	t.Helper()
	var esperado E
	if !errors.As(err, &esperado) {
		t.Fatalf("se esperaba %T, se obtuvo %v", esperado, err)
	}
	return esperado
}

func suma(plan [DiasEntreRecargas]PorcentajeRiego) float64 {
	var total float64
	for _, porcentaje := range plan {
		total += float64(porcentaje)
	}
	return total
}

func casiIgual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestNuevoPlanificadorRechazaReservaFueraDeRango(t *testing.T) {
	for _, reserva := range []float64{-1, 100.1} {
		_, err := NuevoPlanificadorRiego(reserva)
		esperarError[ErrorPorcentajeReserva](t, err)
	}
}

func TestNuevoPlanificadorAceptaReservaEnLosLimites(t *testing.T) {
	for _, reserva := range []float64{0, 100} {
		nuevoPlanificador(t, reserva)
	}
}

func TestRegistrarClimaRechazaFechaRepetida(t *testing.T) {
	planificador, fecha := nuevoPlanificador(t, 80), time.Date(2015, time.December, 29, 0, 0, 0, 0, time.UTC)
	registrar(t, planificador, fecha, nuevoRegistro(t, 0, 6))
	esperarError[ErrorFechaRepetida](t, planificador.RegistrarClima(fecha.Add(12*time.Hour), nuevoRegistro(t, 0, 6)))
}

func TestNecesidadEsperadaEsLaMediaDeLaNecesidadDeCadaAnio(t *testing.T) {
	planificador, dia := nuevoPlanificador(t, 80), inicioPeriodo.AddDate(0, 0, 2)
	registrar(t, planificador, dia.AddDate(-1, 0, 0), nuevoRegistro(t, 0, 6))
	registrar(t, planificador, dia.AddDate(-2, 0, 0), nuevoRegistro(t, 30, 6))
	registrar(t, planificador, dia.AddDate(-AniosHistorico-1, 0, 0), nuevoRegistro(t, 0, 100))
	if necesidad, err := planificador.necesidadEsperada(dia); err != nil || necesidad != 3 {
		t.Errorf("se esperaba una necesidad de 3.00 sin error, se obtuvo %.2f y %v", necesidad, err)
	}
}

func TestNecesidadEsperadaFallaSinHistoricoDelDia(t *testing.T) {
	_, err := nuevoPlanificador(t, 80).necesidadEsperada(inicioPeriodo)
	esperarError[ErrorSinHistorico](t, err)
}

func TestPlanificarIndicaElPrimerDiaSinHistorico(t *testing.T) {
	for diasConHistorico := range 2 {
		planificador := nuevoPlanificador(t, 80)
		for i := range diasConHistorico {
			registrar(t, planificador, inicioPeriodo.AddDate(-1, 0, i), nuevoRegistro(t, 0, 6))
		}
		_, err := planificador.Planificar(inicioPeriodo)
		if dia := inicioPeriodo.AddDate(0, 0, diasConHistorico); !esperarError[ErrorSinHistorico](t, err).Fecha.Equal(dia) {
			t.Errorf("se esperaba ErrorSinHistorico para el %v, se obtuvo %v", dia, err)
		}
	}
}

func TestPlanificarRepartePorNecesidadSinSuperarLaReserva(t *testing.T) {
	plan := planificar(t, [DiasEntreRecargas]float64{8, 4, 0, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6})
	if !casiIgual(suma(plan), 80) || plan[0] <= plan[1] || plan[2] != 0 {
		t.Errorf("se esperaba suma 80, día 1 mayor que día 2 y día 3 a 0, se obtuvo %v", plan)
	}
}

func TestPlanificarSinNecesidadNoAsignaRiego(t *testing.T) {
	if plan := planificar(t, [DiasEntreRecargas]float64{}); suma(plan) != 0 {
		t.Errorf("se esperaba un plan vacío, se obtuvo %v", plan)
	}
}

func TestPlanificarNingunDiaSuperaLaMitadDeLaReserva(t *testing.T) {
	plan := planificar(t, [DiasEntreRecargas]float64{20, 1, 1})
	if !casiIgual(float64(plan[0]), 40) || !casiIgual(float64(plan[1]), 20) || !casiIgual(suma(plan), 80) {
		t.Errorf("se esperaba 40 para el día 1, 20 para el día 2 y suma 80, se obtuvo %v", plan)
	}
}

func TestPlanificarConUnSoloDiaConNecesidadLeAsignaSoloLaMitad(t *testing.T) {
	plan := planificar(t, [DiasEntreRecargas]float64{0, 0, 5})
	if !casiIgual(float64(plan[2]), 40) || !casiIgual(suma(plan), 40) {
		t.Errorf("se esperaba 40 solo para el día 3 y suma 40, se obtuvo %v", plan)
	}
}
