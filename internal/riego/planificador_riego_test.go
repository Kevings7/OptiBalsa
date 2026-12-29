package riego

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const reservaDePrueba PorcentajeReserva = 80

var inicioPeriodo = time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)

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

func TestNecesidadRiegoEsperadaEsLaMediaDeLosCincoAniosAnteriores(t *testing.T) {
	planificador, err := NewPlanificador(reservaDePrueba, strings.NewReader(`FECHA;Gr01Precip;Gr01ETo
03/08/26;0.0;50.0
03/08/25;0.0;6.0
03/08/24;30.0;6.0
03/08/23;n/d;n/d
03/08/21;0.0;9.0
03/08/20;0.0;100.0
29/02/24;0.0;4.0
01/03/27;0.0;10.0
`))
	if err != nil {
		t.Fatal(err)
	}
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
	plan := repartir(NecesidadesRiego{2, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, 28, reservaDePrueba)
	if plan[1] == 0 || plan[0] != 2*plan[1] || plan[2] != 0 {
		t.Errorf("se esperaba el doble el día 1 que el día 2 y 0 el día 3, se obtuvo %v", plan)
	}
}

func TestRepartirNingunDiaSuperaLaMitadDeLaReserva(t *testing.T) {
	esperado := Plan{40, 10, 10}
	if plan := repartir(NecesidadesRiego{30, 5, 5}, 20, reservaDePrueba); plan != esperado {
		t.Errorf("se esperaba %v, se obtuvo %v", esperado, plan)
	}
}

func TestPlanificarGastaMenosReservaCuandoElPeriodoNecesitaMenosAgua(t *testing.T) {
	planificador := planificadorDeBaza(t)
	gastado := map[time.Month]PorcentajeReserva{}
	for _, mes := range []time.Month{time.January, time.April, time.July} {
		plan, err := planificador.Planificar(time.Date(2026, mes, 1, 0, 0, 0, 0, time.UTC))
		if err != nil {
			t.Fatal(err)
		}
		for _, porcentaje := range plan {
			gastado[mes] += porcentaje
		}
	}
	if gastado[time.January] >= gastado[time.April] || gastado[time.April] >= gastado[time.July] || gastado[time.July] > reservaDePrueba {
		t.Errorf("se esperaba gastar menos en enero que en abril, menos en abril que en julio y nunca más de %v, se obtuvo %v", reservaDePrueba, gastado)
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
