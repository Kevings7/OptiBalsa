# Tests

## Herramientas

En Go, las herramientas de test se reparten en tres niveles:

- **Biblioteca de aserciones:** las funciones que comparan el resultado obtenido con el esperado.
- **Framework de test:** la estructura de los tests (funciones de test, subtests, funciones auxiliares, fallos que detienen el test).
- **Ejecutor de tests de línea de órdenes:** el programa que encuentra los tests, los compila, los ejecuta e informa del resultado.

Las opciones se han buscado en la sección de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing) y en [pkg.go.dev](https://pkg.go.dev/), considerando solo las que funcionan con `go test`.

### Bibliotecas de aserciones

Criterios, que salen de lo que tienen que comprobar los tests de OptiBalsa:

- **Comparar con tolerancia los tipos del dominio, sin convertirlos.** El plan de riego son porcentajes de tipo `PorcentajeBalsa`, y dos repartos correctos pueden diferir en el último decimal por redondeo.
- **Comprobar el tipo de un error.** Los errores del dominio son tipos propios (`PorcentajeReservaFueraDeRangoError`, `SinHistoricoError`…), y hay que comprobar que se devuelve el error correcto, con sus datos, no solo que hay un error.

Opciones:

- **Ninguna, solo la biblioteca estándar.** El paquete `testing` no trae aserciones: se compara con `if` y se informa del fallo con `t.Errorf`. Para el error está [`errors.Is`](https://pkg.go.dev/errors#Is), y la tolerancia se resuelve con `math.Abs` en una función auxiliar de tres líneas, `casiIgual(a, b PorcentajeBalsa)`, que recibe directamente los valores del plan. Cumple los dos criterios.
- **[testify](https://github.com/stretchr/testify) (`assert`):** tiene `ErrorAs` para el tipo de error, pero `InDelta` [solo reconoce los tipos numéricos predeclarados](https://github.com/stretchr/testify/blob/master/assert/assertions.go) (`float64`, `int`…) y `time.Duration`: con un `PorcentajeBalsa` falla con «Parameters must be numerical», y hay que convertir cada valor con `float64()`. No cumple el primer criterio.
- **[gotest.tools](https://pkg.go.dev/gotest.tools/v3/assert) (`assert`):** tiene `ErrorType` para el tipo de error, pero no compara con tolerancia: necesita además las opciones de [go-cmp](https://pkg.go.dev/github.com/google/go-cmp/cmp/cmpopts#EquateApprox). No cumple el primer criterio por sí sola.
- **[quicktest](https://github.com/frankban/quicktest):** tiene `ErrorAs`, pero la tolerancia también depende de go-cmp. No cumple el primer criterio por sí sola.

Solo la biblioteca estándar cumple los dos criterios, así que se usa **la biblioteca estándar, sin biblioteca de aserciones**.

### Framework de test

Criterio: **poder reutilizar las funciones auxiliares de los tests.** Los tests de OptiBalsa preparan los datos con funciones auxiliares (`crearPlanificador`, `registrar`, `planificar`…) que reciben un `*testing.T` y paran el test si algo falla.

- **Paquete [`testing`](https://pkg.go.dev/testing):** forma parte de Go, y cada test recibe un `*testing.T` que se pasa a las funciones auxiliares. Cumple el criterio.
- **[Ginkgo](https://onsi.github.io/ginkgo/):** dentro de cada `It` no hay un `*testing.T`, así que las funciones auxiliares no se pueden reutilizar y cada paso se tiene que repetir con `Expect`. No cumple el criterio.

Se usa **el paquete `testing`**.

### Ejecutor de tests

Criterio: **no escribir en el directorio del proyecto, o poder configurar dónde escribe.** En el siguiente objetivo los tests se ejecutarán en un contenedor con el directorio del proyecto montado en solo lectura. Este criterio solo afecta al ejecutor, porque es el que compila y guarda ficheros; una función que compara dos valores no escribe en ningún sitio.

- **`go test`:** forma parte de Go. No escribe en el directorio de los fuentes: compila los tests en un directorio temporal y guarda su caché en `GOCACHE`, y los dos lugares se pueden configurar con las variables `GOTMPDIR` y `GOCACHE`.
- **[gotestsum](https://github.com/gotestyourself/gotestsum):** ejecuta `go test` por debajo y cambia el formato de la salida; solo escribe un fichero si se le pide un informe JUnit. Como el que compila y ejecuta es `go test`, cumple el criterio igual que este, sin aportar nada más.

Se usa **`go test`**, lanzado con `make test`.