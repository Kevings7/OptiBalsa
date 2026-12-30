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

1. **Autovalidable (la S de FIRST):** cuando un test falla, se ve de manera sencilla qué ha fallado.
2. **Estilo:** al leer el test se ve qué espera Juan, como en la HU.
3. **Tiempo de ejecución**: Usado como posible desempate. 

### Opciones

- [testing](https://pkg.go.dev/testing), de Go 1.26.11
- [Ginkgo](https://github.com/onsi/ginkgo) v2.41.1
- [GoConvey](https://github.com/smartystreets/goconvey) v1.8.1
- [goblin](https://github.com/franela/goblin), sin versión publicada (commit `0a4f594`)

### Pruebas

He escrito con cada opción un test que comprueba que Juan no riega el día siguiente a una tormenta, usando shoenig/test, y lo he hecho fallar:

![Fallo del mismo test con cada framework](img/framework_s.png)

`testing` y Ginkgo dicen qué comportamiento ha fallado. GoConvey solo muestra la línea, y goblin marca como correcta la comprobación que falla.

Con `testing` cada test es una función. Ginkgo describe primero la situación, "Juan planifica tras una tormenta", y después lo que se espera, "no riega el primer día".

![Tiempos de los frameworks de test](img/framework.png)

`testing` tarda 147,1 ms ± 3,2 ms, goblin 153,6 ms ± 2,7 ms, GoConvey 163,8 ms ± 2,6 ms y Ginkgo 377,8 ms ± 8,2 ms.

### Decisión

Gingko muestra un mejor entendimiento del código, cumpliendo los dos primeros criterios. Por ende, es elegido. 

## Ejecutor de tests

### Opciones

He buscado en Awesome Go las órdenes que lanzan tests: ginkgo y GoConvey en la sección de testing, y richgo y gotestdox en Go Tools. Todas usan go test por debajo y solo cambian cómo se muestran los resultados, así que no son una alternativa a go test.

 Por ende, nos quedamos con: 

- `go test` Go 1.26.11 https://pkg.go.dev/cmd/go#hdr-Test_packages

### Decisión

Al ser la única opción, me quedo con go test. 
