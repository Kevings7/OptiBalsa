# Herramientas de test

Las opciones de los tres niveles han sido sacadas del conocimiento propio, como es el caso de Shoenig/test [Shoenig](https://github.com/shoenig/test) o por la fuente de [Awesome Go](https://github.com/avelino/awesome-go#testing).

Todo lo he probado con Go 1.26.11 y hyperfine 1.20.0, ejecutando el mismo test. 

## Biblioteca de aserciones

### Criterios

Para la biblioteca se tendrá en cuenta: 

Lo que tarda la media de `go test -count=1`, medida con [hyperfine](https://github.com/sharkdp/hyperfine) (`--warmup 3 --runs 30`). `make test` lanza `go test ./...`; al medir añado `-count=1` para que Go no reutilice el resultado guardado de la ejecución anterior y vuelva a ejecutar el test en cada medida. 

Si las medias ± σ de dos opciones se solapan, es un empate y cualquiera de las dos vale.

### Opciones

- Ninguna biblioteca (solo `testing`) Go 1.26.11 https://pkg.go.dev/testing
- testify v1.12.1 https://github.com/stretchr/testify
- shoenig/test v1.13.2 https://github.com/shoenig/test 

### Pruebas

![Tiempos biblioteca de aserciones](img/aserciones.png)

Sin biblioteca tarda 145,4 ms ± 1,6 ms, shoenig/test 156,2 ms ± 2,2 ms, go-cmp 172ms ± 4,2 ms y testify 249,1 ms ± 3,4 ms. Sin biblioteca no se solapa con ninguna.  

### Decisión

No uso ninguna biblioteca de aserciones, sin biblioteca es más rápido. 

## Framework de test

### Criterios

Los mismos que en las aserciones, para elegir, lo que tarda `go test -count=1`.

### Opciones

- testing Go 1.26.11 https://pkg.go.dev/testing
- Ginkgo v2.37.0 https://github.com/onsi/ginkgo
- GoConvey v1.8.1 https://github.com/smartystreets/goconvey
- goblin https://github.com/franela/goblin
- gocheck  https://github.com/go-check/check
- testcase v0.195.2 https://github.com/adamluzsi/testcase
- Suite de testify v1.12.1 https://github.com/stretchr/testify
- gosuite  https://github.com/pavlo/gosuite
- biff v1.3.0 https://github.com/fulldump/biff
- Testo v1.9.0 https://github.com/ozontech/testo
- godog v0.16.0 https://github.com/cucumber/godog

### Pruebas

![Tiempos de los frameworks de test](img/framework.png)

`testing` tarda 147,1 ms ± 3,2 ms, goblin 153,6 ms ± 2,7 ms y biff 154,9 ms ± 4,7 ms. Los demás tardan más de 160 ms. `testing` (de 143,9 a 150,3 ms) no se solapa con goblin (de 150,9 a 156,3 ms), pero sí con biff (de 150,2 a 159,6 ms), así que `testing` y biff empatan.

### Decisión

Con el empate, cualquiera de los dos vale. Uso `testing`.

## Ejecutor de tests

### Criterios

Se tendrá en cuenta lo que tarda, la media de lo que tarda cada ejecutor en lanzar el test, medida con hyperfine (`-N --warmup 3 --runs 30`). Si las medias ± σ se solapan, es un empate. 

### Opciones

Se han tomado en cuenta las únicas opciones de [Awesome Go](https://github.com/avelino/awesome-go#testing) que son compatibles con Go 1.26, por ende quedan fuera opciones como TinyGo, GopherJS (su traducción a JS no tenía interés igualmente) o Yaegi (su única versión compatible no trae Yaegi test). Tampoco se han tenido en cuenta las que usan go test por debajo, como gingko, GoConvey o RichGo. 

 Por ende, nos quedamos con: 

- `go test` Go 1.26.11 https://pkg.go.dev/cmd/go#hdr-Test_packages

### Decisión

Al ser la única opción, me quedo con go test. 
