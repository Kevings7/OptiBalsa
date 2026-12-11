# Tests

## Herramientas

En Go, las herramientas de test se reparten en tres niveles:

- **Biblioteca de aserciones:** las funciones que comparan el resultado obtenido con el esperado.
- **Framework de test:** la estructura de los tests (funciones de test, subtests, funciones auxiliares, fallos que detienen el test).
- **Ejecutor de tests de línea de órdenes:** el programa que encuentra los tests, los compila, los ejecuta e informa del resultado.

Las opciones se han buscado en la sección de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing) y en [pkg.go.dev](https://pkg.go.dev/), considerando solo las que funcionan con `go test`.

### Bibliotecas de aserciones

Criterios, que salen de lo que tienen que comprobar los tests de OptiBalsa:

- **Comparar con tolerancia los tipos del dominio, sin convertirlos.** El plan de riego son porcentajes de tipo `PorcentajeDiario`, y dos repartos correctos pueden diferir en el último decimal por redondeo.
- **Comprobar el tipo de un error.** Los errores del dominio son tipos propios (`HumedadFueraDeRangoError`, `PorcentajeReservaFueraDeRangoError`…), y hay que comprobar que se devuelve el tipo correcto, no solo que hay un error.

Opciones:

- **Ninguna, solo la biblioteca estándar.** El paquete `testing` no trae aserciones: se compara con `if` y se informa del fallo con `t.Errorf`. Para el tipo de error está [`errors.As`](https://pkg.go.dev/errors#As), y la tolerancia se resuelve con `math.Abs` en una función auxiliar de tres líneas, `casiIgual(a, b PorcentajeDiario)`, que recibe directamente los valores del plan. Cumple los dos criterios.
- **[testify](https://github.com/stretchr/testify) (`assert`):** tiene `ErrorAs` para el tipo de error, pero `InDelta` [solo reconoce los tipos numéricos predeclarados](https://github.com/stretchr/testify/blob/master/assert/assertions.go) (`float64`, `int`…) y `time.Duration`: con un `PorcentajeDiario` falla con «Parameters must be numerical», y hay que convertir cada valor con `float64()`. No cumple el primer criterio.
- **[gotest.tools](https://pkg.go.dev/gotest.tools/v3/assert) (`assert`):** tiene `ErrorType` para el tipo de error, pero no compara con tolerancia: necesita además las opciones de [go-cmp](https://pkg.go.dev/github.com/google/go-cmp/cmp/cmpopts#EquateApprox). No cumple el primer criterio por sí sola.
- **[quicktest](https://github.com/frankban/quicktest):** tiene `ErrorAs`, pero la tolerancia también depende de go-cmp. No cumple el primer criterio por sí sola.

Solo la biblioteca estándar cumple los dos criterios, así que se usa **la biblioteca estándar, sin biblioteca de aserciones**.

### Framework de test

Criterio: **cuánto hay que escribir para el mismo test.** Se compara `TestPlanificarConUnSoloDiaConNecesidadLeAsignaSoloLaMitad` escrito con cada opción.

Con el paquete [`testing`](https://pkg.go.dev/testing), que forma parte de Go:

```go
func TestPlanificarConUnSoloDiaConNecesidadLeAsignaSoloLaMitad(t *testing.T) {
	plan := planificar(t, Necesidades{0, 0, 5})
	if !casiIgual(plan[2], 40) || !casiIgual(suma(plan), 40) {
		t.Errorf("se esperaba 40 solo para el día 3 y suma 40, se obtuvo %v", plan)
	}
}
```

Con [Ginkgo](https://onsi.github.io/ginkgo/) y Gomega:

```go
var _ = Describe("Planificar", func() {
	It("asigna solo la mitad de la reserva cuando un único día tiene necesidad", func() {
		planificador, err := NewPlanificador(80)
		Expect(err).NotTo(HaveOccurred())
		for atras := 1; atras <= AniosHistorico; atras++ {
			for i, necesidad := range Necesidades{0, 0, 5} {
				registro, err := NewRegistroClimatico(30, 40, 2, 25, 0, necesidad)
				Expect(err).NotTo(HaveOccurred())
				Expect(planificador.RegistrarClima(inicioPeriodo.AddDate(-atras, 0, i), registro)).To(Succeed())
			}
		}
		plan, err := planificador.Planificar(inicioPeriodo)
		Expect(err).NotTo(HaveOccurred())
		Expect(float64(plan[2])).To(BeNumerically("~", 40, 1e-9))
		Expect(suma(plan)).To(BeNumerically("~", 40, 1e-9))
	})
})
```

Ginkgo además necesita una función `TestXxx` que llame a `RunSpecs` para lanzar la suite.

Las funciones auxiliares de los tests (`planificar`, `crearRegistro`…) reciben un `*testing.T`, y dentro de `It` Ginkgo no lo proporciona, así que no se pueden reutilizar y cada paso se repite con `Expect`. Se usa **el paquete `testing`**.

### Ejecutor de tests

Criterio: **no escribir en el directorio del proyecto, o poder configurar dónde escribe.** En el siguiente objetivo los tests se ejecutarán en un contenedor con el directorio del proyecto montado en solo lectura. Este criterio solo afecta al ejecutor, porque es el que compila y guarda ficheros; una función que compara dos valores no escribe en ningún sitio.

- **`go test`:** forma parte de Go. No escribe en el directorio de los fuentes: compila los tests en un directorio temporal y guarda su caché en `GOCACHE`, y los dos lugares se pueden configurar con las variables `GOTMPDIR` y `GOCACHE`.
- **[gotestsum](https://github.com/gotestyourself/gotestsum):** ejecuta `go test` por debajo y cambia el formato de la salida; solo escribe un fichero si se le pide un informe JUnit. Como el que compila y ejecuta es `go test`, cumple el criterio igual que este, sin aportar nada más.

Se usa **`go test`**, lanzado con `make test`.