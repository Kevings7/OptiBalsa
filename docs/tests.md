# Herramientas de test

Las opciones de los tres niveles han sido sacadas del conocimiento propio, como es el caso de Shoenig/test [Shoenig](https://github.com/shoenig/test) o por la fuente de [Awesome Go](https://github.com/avelino/awesome-go#testing).

Todo lo he probado con Go 1.26.11 y hyperfine 1.20.0, ejecutando el mismo test. 

## Biblioteca de aserciones

### Criterios

1. **Autovalidable (la S de FIRST):** cuando un test falla, se ve de manera sencilla qué ha fallado.
2. **Tiempo de ejecución** como desempate. 

### Opciones

- Ninguna biblioteca, solo [testing](https://pkg.go.dev/testing)
- [testify](https://github.com/stretchr/testify) v1.12.1
- [shoenig/test](https://github.com/shoenig/test) v1.13.2

### Pruebas

Para comparar las opciones uso un test de ejemplo. Comprueba que el plan de riego a 14 días nunca gasta más de la reserva.

He hecho fallar el mismo test con cada opción, cambiando un día del plan:

![Fallo del mismo test con cada opción](img/aserciones_s.png)

Con un ejemplo del proyecto actual, `testing` muestra los dos planes enteros y hay que comparar los 14 días a mano. testify y shoenig/test marcan el día que cambia.

![Tiempos de las bibliotecas de aserciones](img/aserciones.png)

shoenig/test tarda 156,0 ms ± 3,1 ms y testify 249,5 ms ± 4,0 ms.

### Decisión

Uso shoenig/test ya que cumple el primer criterio y muestra un mejor tiempo de ejecución. 

## Framework de test

### Criterios

Los mismos que en las aserciones, para elegir, lo que tarda `go test -count=1`.

### Opciones

- testing Go 1.26.11 https://pkg.go.dev/testing
- Ginkgo v2.37.0 https://github.com/onsi/ginkgo
- GoConvey v1.8.1 https://github.com/smartystreets/goconvey
- goblin sin versión publicada (commit `0a4f594`, octubre de 2021) https://github.com/franela/goblin
- gocheck sin versión publicada (commit `10cb982`, noviembre de 2020) https://github.com/go-check/check
- testcase v0.195.2 https://github.com/adamluzsi/testcase
- Suite de testify v1.12.1 https://github.com/stretchr/testify
- gosuite sin versión publicada (commit `d5a3671`, octubre de 2016) https://github.com/pavlo/gosuite
- biff v1.3.0 https://github.com/fulldump/biff
- Testo v1.9.0 https://github.com/ozontech/testo
- godog v0.16.0 https://github.com/cucumber/godog

### Pruebas

![Tiempos de los frameworks de test](img/framework.png)

`testing` tarda 147,1 ms ± 3,2 ms, goblin 153,6 ms ± 2,7 ms y biff 154,9 ms ± 4,7 ms. Los demás tardan más de 160 ms. `testing` (de 143,9 a 150,3 ms) no se solapa con goblin (de 150,9 a 156,3 ms), pero sí con biff (de 150,2 a 159,6 ms), así que `testing` y biff empatan.

### Decisión

Con el empate, cualquiera de los dos vale. Uso `testing`.

## Ejecutor de tests

### Opciones

He buscado en Awesome Go las órdenes que lanzan tests: ginkgo y GoConvey en la sección de testing, y richgo y gotestdox en Go Tools. Todas usan go test por debajo y solo cambian cómo se muestran los resultados, así que no son una alternativa a go test.

 Por ende, nos quedamos con: 

- `go test` Go 1.26.11 https://pkg.go.dev/cmd/go#hdr-Test_packages

### Decisión

Al ser la única opción, me quedo con go test. 
