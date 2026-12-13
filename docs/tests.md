# Herramientas de test


Respecto a la elección de las herramientas, se muestra ligeramente las ventajas que puede ofrecer cada una. 

Para cada test, uso el mismo criterio, **el tiempo medio de `go test -count=1`** medido con [hyperfine](https://github.com/sharkdp/hyperfine) (`--warmup 3 --runs 30`). Es lo que tarda `make test` cada vez que lo lanzo, e incluye compilar, enlazar y ejecutar el test. 

Si las medias ± σ de dos opciones son iguales, se cuenta como empate, a desempate del criterio  de las ventajas que pueden ofrecer las diferentes opciones.

El test que escribo con cada opción es el de un solo día con necesidad de riego: con una reserva del 80 % y necesidades de 0, 0 y 5 mm, el día 3 tiene que recibir 40. Cada opción va en un módulo aparte, fuera del repositorio, con una copia de `planificador_riego.go` y `registro_climatico.go`.

Las opciones las he sacado de la sección de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing).

## Biblioteca de aserciones

Opciones:

- Ninguna biblioteca: comparar con un `if` y marcar el fallo con `t.Errorf` del paquete `testing`.
- [testify](https://github.com/stretchr/testify), con `assert.InDelta`: cada comprobación cabe en una línea.
- [go-cmp](https://github.com/google/go-cmp), con `cmp.Diff` y `cmpopts.EquateApprox`: muestra qué cambia entre dos valores.
- [shoenig/test](https://github.com/shoenig/test), con `test.InDelta`: es genérica, así que compara con tolerancia los tipos del proyecto, como `PorcentajeBalsa`, sin convertirlos a `float64`.

![Tiempos de las bibliotecas de aserciones](img/aserciones.png)

Sin biblioteca tarda 145,4 ms ± 1,6 ms, shoenig/test 156,2 ms ± 2,2 ms, go-cmp 172,0 ms ± 4,2 ms y testify 249,1 ms ± 3,4 ms. 

Sin biblioteca gana por tiempo, así que gana sin biblioteca. 

## Framework de test

Opciones:

- El paquete [`testing`](https://pkg.go.dev/testing), que viene con Go.
- [Ginkgo](https://github.com/onsi/ginkgo), con bloques `Describe` e `It`.
- [GoConvey](https://github.com/smartystreets/goconvey), con bloques `Convey` y comprobaciones con `So`.
- [goblin](https://github.com/franela/goblin), con bloques `Describe` e `It` al estilo de Mocha.
- [gocheck](https://github.com/go-check/check), con los tests como métodos de una suite.
- [testcase](https://github.com/adamluzsi/testcase), con especificaciones (`NewSpec`).
- La suite de [testify](https://github.com/stretchr/testify), con los tests como métodos de una suite.
- [gosuite](https://github.com/pavlo/gosuite), con suites sobre los subtests de `testing`.
- [biff](https://github.com/fulldump/biff), con caminos alternativos (`Alternative`).
- [Testo](https://github.com/ozontech/testo), con suites y plugins.
- [godog](https://github.com/cucumber/godog), con los tests escritos como escenarios en un fichero `.feature`.
>
![Tiempos de los frameworks de test](img/framework.png)

`testing` tarda 147,1 ms ± 3,2 ms. goblin (153,6 ms ± 2,7 ms) y biff (154,9 ms ± 4,7 ms) quedan muy cerca, y el resto, por detrás. Repito la medida con los tres primeros:

![Desempate entre testing, goblin y biff](img/frameworks-desempate.png)

`testing` (145,0 ms ± 2,5 ms) y goblin (148,6 ms ± 4,6 ms) empatan, y biff (152,3 ms ± 2,4 ms) queda detrás. Con el empate, uso `testing`, que ya viene con Go.

## Ejecutor de tests

Opciones:

- [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages), que viene con Go.
- La orden `ginkgo`, que trae [Ginkgo](https://github.com/onsi/ginkgo) para lanzar los tests desde la terminal.
- [gotestsum](https://github.com/gotestyourself/gotestsum), que lanza `go test` y cambia el formato de la salida.
- [richgo](https://github.com/kyoh86/richgo), que lanza `go test`, coloreando la salida haciendola más agradable a la vista. 

Otra opción es GoConvey, que también trae una orden, pero arranca un servidor web que muestra los resultados en el navegador, en lugar de lanzar los tests.

![Los cuatro ejecutores pasan los tests](img/pasaTest.png)

![Tiempos de los ejecutores](img/testTiempo.png)

`go test` tarda 144,1 ms ± 2,7 ms, gotestsum 152,4 ms ± 2,6 ms, richgo 152,2 ms ± 5,8 ms y `ginkgo` 157,0 ms ± 4,6 ms. Como richgo se solapa con `go test`, se vuelve a repetir  la medida con los tres más rápidos y 150 ejecuciones:

![Desempate entre los ejecutores](img/testRepeticion.png)

`go test` (148,4 ms ± 4,4 ms), richgo (153,1 ms ± 4,1 ms) y gotestsum (153,6 ms ± 2,5 ms) empatan. Uso `go test`, lanzado con `make test`, una salida colorida no aporta nada. 