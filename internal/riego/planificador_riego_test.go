package riego

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	"github.com/shoenig/test"
)

const reservaDePrueba PorcentajeReserva = 80

func planificadorDeBaza() *Planificador {
	historico, err := os.Open(filepath.Join("..", "..", "data", "baza.csv"))
	test.NoError(GinkgoT(), err)
	defer historico.Close()
	planificador, err := NewPlanificador(reservaDePrueba, historico)
	test.NoError(GinkgoT(), err)
	return planificador
}

var _ = Describe("Juan planifica sin saber qué tiempo hará", func() {
	When("hay datos de los cinco años anteriores", func() {
		It("espera para cada día la media de lo que hizo falta esos años", func() {
			dia := time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC)

			necesidadRiego, err := planificadorDeBaza().necesidadRiegoEsperada(dia)

			test.NoError(GinkgoT(), err)
			test.InDelta(GinkgoT(), 2.62, necesidadRiego, 0.001)
		})
	})

	When("no hay datos de ninguno de los cinco años anteriores", func() {
		It("avisa del día que falta en lugar de dar un plan", func() {
			inicio := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

			_, err := planificadorDeBaza().Planificar(inicio)

			test.ErrorIs(GinkgoT(), err, SinHistoricoError{Fecha: inicio})
		})
	})
})

var _ = Describe("Juan indica qué porcentaje de la reserva puede usar", func() {
	It("no admite menos del 0 %", func() {
		_, err := NewPlanificador(-1, strings.NewReader(""))

		test.ErrorIs(GinkgoT(), err, PorcentajeReservaFueraDeRangoError{Porcentaje: -1})
	})

	It("no admite más del 100 %", func() {
		_, err := NewPlanificador(101, strings.NewReader(""))

		test.ErrorIs(GinkgoT(), err, PorcentajeReservaFueraDeRangoError{Porcentaje: 101})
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

var _ = Describe("Juan planifica en distintas épocas del año", func() {
	gastoDesdeElDiaUnoDe := func(mes time.Month) PorcentajeReserva {
		plan, err := planificadorDeBaza().Planificar(time.Date(2026, mes, 1, 0, 0, 0, 0, time.UTC))
		test.NoError(GinkgoT(), err)
		var gasto PorcentajeReserva
		for _, porcentaje := range plan {
			gasto += porcentaje
		}
		return gasto
	}

	It("gasta menos reserva en enero que en abril", func() {
		test.Less(GinkgoT(), gastoDesdeElDiaUnoDe(time.April), gastoDesdeElDiaUnoDe(time.January))
	})

	It("gasta menos reserva en abril que en julio", func() {
		test.Less(GinkgoT(), gastoDesdeElDiaUnoDe(time.July), gastoDesdeElDiaUnoDe(time.April))
	})
})

var _ = Describe("Juan planifica el día siguiente a una tormenta", func() {
	It("no riega hasta que se gasta el agua de lluvia", func() {
		diaSiguienteALaTormenta := time.Date(2026, time.September, 18, 0, 0, 0, 0, time.UTC)

		plan, err := planificadorDeBaza().Planificar(diaSiguienteALaTormenta)

		test.NoError(GinkgoT(), err)
		test.Eq(GinkgoT(), 0, plan[0])
		test.Positive(GinkgoT(), plan[DiasEntreRecargas-1])
	})
})
