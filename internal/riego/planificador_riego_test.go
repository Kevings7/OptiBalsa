package riego

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	reservaDePrueba PorcentajeBalsa = 80
	tolerancia                      = 1e-9
)

var inicioPeriodo = time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)

func crearPlanificador(t *testing.T, historico string) *Planificador {
	t.Helper()
	planificador, err := NewPlanificador(reservaDePrueba, strings.NewReader(historico))
	if err != nil {
		t.Fatal(err)
	}
	return planificador
}

func planificadorDeBaza(t *testing.T) *Planificador {
	t.Helper()
	historico, err := os.Open(filepath.Join("..", "..", "data", "baza.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer historico.Close()
	planificador, err := NewPlanificador(reservaDePrueba, historico)
	if err != nil {
		t.Fatal(err)
	}
	return planificador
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

func TestNecesidadRiegoEsperadaEsLaMediaDeLosCincoAniosAnteriores(t *testing.T) {
	planificador := crearPlanificador(t, `FECHA;Gr01Precip;Gr01ETo
03/08/26;0.0;50.0
03/08/25;0.0;6.0
03/08/24;30.0;6.0
03/08/23;n/d;n/d
03/08/21;0.0;9.0
03/08/20;0.0;100.0
29/02/24;0.0;4.0
01/03/27;0.0;10.0
`)
	esperadas := map[time.Time]Milimetros{
		inicioPeriodo.AddDate(0, 0, 2):                           5,
		time.Date(2028, time.February, 29, 0, 0, 0, 0, time.UTC): 4,
	}
	for dia, esperada := range esperadas {
		if necesidadRiego, err := planificador.necesidadRiegoEsperada(dia); err != nil || necesidadRiego != esperada {
			t.Errorf("%s: se esperaba una necesidad de riego de %.2f sin error, se obtuvo %.2f y %v", dia.Format(formatoFecha), esperada, necesidadRiego, err)
		}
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

func TestPlanificarConElHistoricoDeBazaReparteLaReservaSinPasarDelTope(t *testing.T) {
	plan, err := planificadorDeBaza(t).Planificar(inicioPeriodo)
	if err != nil {
		t.Fatal(err)
	}
	tope := reservaDePrueba * ProporcionMaximaDiaria
	if !casiIgual(suma(plan), reservaDePrueba) || slices.Max(plan[:]) > tope {
		t.Errorf("se esperaba repartir %.2f sin pasar de %.2f en un día, se obtuvo %v", reservaDePrueba, tope, plan)
	}
}

func TestPlanificarSinHistoricoDelPeriodoDevuelveElDiaQueFalta(t *testing.T) {
	inicio := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	_, err := planificadorDeBaza(t).Planificar(inicio)
	var sinHistorico SinHistoricoError
	if !errors.As(err, &sinHistorico) || !sinHistorico.Fecha.Equal(inicio) {
		t.Errorf("se esperaba SinHistoricoError para el %v, se obtuvo %v", inicio, err)
	}
}

func TestNewPlanificadorRechazaReservaFueraDeRango(t *testing.T) {
	for _, reserva := range []PorcentajeBalsa{MinimoReserva - 1, MaximoReserva + 1} {
		_, err := NewPlanificador(reserva, strings.NewReader(""))
		var fueraDeRango PorcentajeReservaFueraDeRangoError
		if !errors.As(err, &fueraDeRango) {
			t.Errorf("reserva %.2f: se esperaba PorcentajeReservaFueraDeRangoError, se obtuvo %v", reserva, err)
		}
	}
}

func TestNewPlanificadorRechazaDosRegistrosDelMismoDia(t *testing.T) {
	_, err := NewPlanificador(reservaDePrueba, strings.NewReader(`FECHA;Gr01Precip;Gr01ETo
29/12/15;0.0;0.9
29/12/15;0.2;1.2
`))
	var fechaRepetida FechaRepetidaError
	if !errors.As(err, &fechaRepetida) {
		t.Errorf("se esperaba FechaRepetidaError, se obtuvo %v", err)
	}
}

func TestPlanificarTrasUnaTormentaNoRiegaHastaQueSeGastaElAguaDeLluvia(t *testing.T) {
	diaSiguienteALaTormenta := time.Date(2026, time.September, 18, 0, 0, 0, 0, time.UTC)
	plan, err := planificadorDeBaza(t).Planificar(diaSiguienteALaTormenta)
	if err != nil {
		t.Fatal(err)
	}
	if plan[0] != 0 || plan[DiasEntreRecargas-1] == 0 {
		t.Errorf("se esperaba no regar el día siguiente a la tormenta y sí el último del periodo, se obtuvo %.2f", plan)
	}
}
