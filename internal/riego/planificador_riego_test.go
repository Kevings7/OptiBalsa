package riego

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	"github.com/shoenig/test"
)

const reservaDePrueba PorcentajeReserva = 80

func planificadorDeBaza(t testing.TB) *Planificador {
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

var _ = Describe("Juan planifica sin saber qué tiempo hará", func() {
	When("hay datos de los cinco años anteriores", func() {
		It("espera para cada día la media de lo que hizo falta esos años", func() {
			dia := time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)

			necesidadRiego, err := planificadorDeBaza(GinkgoTB()).necesidadRiegoEsperada(dia)

			test.NoError(GinkgoT(), err)
			test.InDelta(GinkgoT(), 2.62, necesidadRiego, 0.001)
		})
	})
})

var _ = Describe("Juan reparte la reserva entre dos recargas", func() {
	When("el periodo necesita más agua que ninguno del histórico", func() {
		It("gasta la reserva sin pasarse y da más al día que más necesita", func() {
			plan := repartir(NecesidadesRiego{30, 5, 5}, 20, reservaDePrueba)

			test.Eq(GinkgoT(), Plan{60, 10, 10}, plan)
		})
	})
})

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
