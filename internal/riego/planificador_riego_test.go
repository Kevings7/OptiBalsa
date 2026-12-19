package riego

import (
	"math"
	"testing"
	"time"
)

const (
	reservaDePrueba PorcentajeBalsa = 80
	tolerancia                      = 1e-9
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

func suma(plan Plan) PorcentajeBalsa {
	var total PorcentajeBalsa
	for _, porcentaje := range plan {
		total += porcentaje
	}
	return total
}

func casiIgual(a, b PorcentajeBalsa) bool {
	return math.Abs(float64(a-b)) < tolerancia
}

func TestNecesidadRiegoEsperadaEsLaMediaDeCadaAnio(t *testing.T) {
	planificador, dia := crearPlanificador(t, reservaDePrueba), inicioPeriodo.AddDate(0, 0, 2)
	registrar(t, planificador, dia.AddDate(-1, 0, 0), crearRegistro(t, 0, 6))
	registrar(t, planificador, dia.AddDate(-2, 0, 0), crearRegistro(t, 30, 6))
	registrar(t, planificador, dia.AddDate(-AniosHistorico-1, 0, 0), crearRegistro(t, 0, 100))
	if necesidadRiego, err := planificador.necesidadRiegoEsperada(dia); err != nil || necesidadRiego != 3 {
		t.Errorf("se esperaba una necesidad de riego de 3.00 sin error, se obtuvo %.2f y %v", necesidadRiego, err)
	}
}

func TestRepartirDaElDobleAlDiaConElDobleDeNecesidadRiego(t *testing.T) {
	plan := repartir(NecesidadesRiego{2, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, reservaDePrueba)
	if !casiIgual(plan[0], 2*plan[1]) || plan[2] != 0 || !casiIgual(suma(plan), reservaDePrueba) {
		t.Errorf("se esperaba el doble el día 1 que el día 2, 0 el día 3 y suma %.2f, se obtuvo %v", reservaDePrueba, plan)
	}
}

func TestRepartirNingunDiaSuperaLaMitadDeLaReserva(t *testing.T) {
	tope := reservaDePrueba * ProporcionMaximaDiaria
	plan := repartir(NecesidadesRiego{20, 1, 1}, reservaDePrueba)
	if !casiIgual(plan[0], tope) || !casiIgual(plan[1], plan[2]) || !casiIgual(suma(plan), reservaDePrueba) {
		t.Errorf("se esperaba %.2f el día 1, lo mismo los días 2 y 3 y suma %.2f, se obtuvo %v", tope, reservaDePrueba, plan)
	}
}

func TestRepartirConUnSoloDiaConNecesidadRiegoLeAsignaSoloLaMitad(t *testing.T) {
	tope := reservaDePrueba * ProporcionMaximaDiaria
	plan := repartir(NecesidadesRiego{0, 0, 5}, reservaDePrueba)
	if !casiIgual(plan[2], tope) || !casiIgual(suma(plan), tope) {
		t.Errorf("se esperaba %.2f solo el día 3, se obtuvo %v", tope, plan)
	}
}
