package riego

import (
	. "github.com/onsi/ginkgo/v2"
	"github.com/shoenig/test"
)

var _ = Describe("Juan quiere saber cuánta agua necesita un día", func() {
	When("la lluvia no cubre toda la ETo", func() {
		It("necesita la parte que falta", func() {
			test.Eq(GinkgoT(), 4, NewRegistroClimatico(2, 6).NecesidadRiego())
		})
	})

	When("llueve más que la ETo", func() {
		It("no necesita riego", func() {
			test.Eq(GinkgoT(), 0, NewRegistroClimatico(10, 6).NecesidadRiego())
		})
	})
})
