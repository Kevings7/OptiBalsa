# Herramientas de test

Para cada test, uso el mismo criterio, **el tiempo medio de `go test -count=1`** medido con [hyperfine](https://github.com/sharkdp/hyperfine) (`--warmup 3 --runs 30`). Es lo que tarda `make test` cada vez que lo lanzo, e incluye compilar, enlazar y ejecutar el test. 

Si las medias ± σ de dos opciones son prácticamente iguales (se solapan ), se cuenta como empate, cualquiera vale.

El test que escribo con cada opción es el de un solo día con necesidad de riego: con una reserva del 80 % y necesidades de 0, 0 y 5 mm, el día 3 tiene que recibir 40. Cada opción va en un módulo aparte, fuera del repositorio, con una copia de `planificador_riego.go` y `registro_climatico.go`.

Las opciones las he sacado de la sección de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing).

## Biblioteca de aserciones

### Criterios

De aceptación, si una opción no lo cumple la descarto:

- **Que el test sea auto-testeable** (la S de F.I.R.S.T.): si el resultado no es el esperado, el test tiene que fallar por sí solo, sin que haga falta mirar la salida. Lo compruebo cambiando en una copia el 40 esperado por 41: cumple si `go test` marca el test como `FAIL` y termina con código de salida 1.

Para elegir entre las que lo cumplen:

- **Lo que tarda** (la F de F.I.R.S.T.): la media de `go test -count=1`, medida con [hyperfine](https://github.com/sharkdp/hyperfine) (`--warmup 3 --runs 30`). Es lo que lanzo con `make test` cada vez, e incluye compilar, enlazar y ejecutar el test. Si las medias ± σ de dos opciones se solapan, es un empate y cualquiera de las dos vale.

### Opciones

- Ninguna biblioteca, solo el paquete `testing`.
- [testify](https://github.com/stretchr/testify).
- [go-cmp](https://github.com/google/go-cmp).
- [shoenig/test](https://github.com/shoenig/test).

### Pruebas

![El test falla con cada opción al esperar 41](img/auto-testeable.png)

Con las cuatro, el test falla y `go test` termina con código 1, así que todas cumplen el criterio de aceptación.

![Tiempos de las bibliotecas de aserciones](img/aserciones.png)

Sin biblioteca tarda 145,4 ms ± 1,6 ms, shoenig/test 156,2 ms ± 2,2 ms, go-cmp 172,0 ms ± 4,2 ms y testify 249,1 ms ± 3,4 ms. Sin biblioteca no se solapa con ninguna.

### Decisión

No uso ninguna biblioteca de aserciones: las cuatro hacen el test auto-testeable y sin biblioteca es la más rápida.

## Framework de test

Opciones:

- El paquete [`testing`](https://pkg.go.dev/testing), que viene con Go.
- [Ginkgo](https://github.com/onsi/ginkgo).
- [GoConvey](https://github.com/smartystreets/goconvey). 
- [goblin](https://github.com/franela/goblin).
- [gocheck](https://github.com/go-check/check).
- [testcase](https://github.com/adamluzsi/testcase).
- La suite de [testify](https://github.com/stretchr/testify).
- [gosuite](https://github.com/pavlo/gosuite).
- [biff](https://github.com/fulldump/biff).
- [Testo](https://github.com/ozontech/testo).
- [godog](https://github.com/cucumber/godog).

Todos pasan el test y detectan el fallo cuando espero 41 en lugar de 40.

![Tiempos de los frameworks de test](img/framework.png)

`testing` tarda 147,1 ms ± 3,2 ms. goblin (153,6 ms ± 2,7 ms) y biff (154,9 ms ± 4,7 ms) quedan muy cerca, y el resto, por detrás. Repito la medida con los tres primeros:

![Desempate entre testing, goblin y biff](img/frameworks-desempate.png)

`testing` (145,0 ms ± 2,5 ms) y goblin (148,6 ms ± 4,6 ms) empatan, y biff (152,3 ms ± 2,4 ms) queda detrás. Con el empate, uso `testing`, que ya viene con Go.

## Ejecutor de tests

### Criterios

1. **Lanzar los tests sin escribir en el directorio de los fuentes, o poder configurar dónde escribe.** En el objetivo 5 los tests se lanzarán en un contenedor en el que ese directorio no tiene permiso de escritura. Lo compruebo quitándole a una copia de los fuentes el permiso de escritura (chmod -R a-w) y lanzando el test: cumple si termina con código de salida 0. Si una opción no lo cumple, la descarto.

2. **Lo que tarda su orden**: la media de lo que tarda cada ejecutor en lanzar el test, medida con hyperfine (`-N --warmup 3 --runs 30`). Si las medias ± σ se solapan, es un empate.

### Opciones

- [`go test`](https://pkg.go.dev/cmd/go#hdr-Test_packages), que viene con Go.
- La orden `ginkgo`, de [Ginkgo](https://github.com/onsi/ginkgo), que también lanza tests escritos con `testing`.

No incluyo los que lanzan `go test` por debajo, como gotestsum o richgo, porque `go test` ya está entre las opciones. GoConvey también trae una orden, pero arranca un servidor web que muestra los resultados en el navegador, en lugar de lanzar los tests.

Mido con el mismo test que en los otros dos niveles, el de un solo día con necesidad de riego, escrito con `testing`.

### Pruebas

Copio el módulo del test a `/tmp/solo-lectura`, le quito el permiso de escritura con `chmod -R a-w` y lanzo los dos:

![go test y ginkgo sin permiso de escritura](img/ejecutores-solo-lectura.png)

`go test` pasa el test. `ginkgo` falla: compila el test y después intenta copiar el binario (`solo-lectura.test`) dentro del directorio. `--output-dir` solo cambia dónde deja los informes y `-o` solo existe en `ginkgo build`, de modo que con `ginkgo run` no hay forma de evitarlo.

![Tiempos de los ejecutores](img/ejecutores-tiempo.png)

`go test` tarda 248,9 ms ± 2,6 ms y `ginkgo` 213,1 ms ± 45,8 ms. Se solapan, así que empatan.

### Decisión

`ginkgo` queda descartado por el primer criterio. Me quedo con `go test`, lanzado con `make test`.
