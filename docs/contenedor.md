# Contenedor para los tests

El contenedor sirve para pasar los tests de OptiBalsa con `make test` sin instalar Go ni make en la máquina donde se prueban.

## Criterios de búsqueda

Busco en Docker Hub, porque es el registro del que se descarga la imagen por defecto y donde se publica la del proyecto. Considero tres tipos de imagen:

- La imagen oficial `golang`, solo con etiquetas que no llevan número de versión, porque son las que siguen a la última versión estable de Go.
- Imágenes de sistema operativo sin Go, en las que instalo yo la última versión estable de Go y make.
- Imágenes de terceros que traen Go, de la primera página de resultados al buscar `golang` en Docker Hub.

Descarto las imágenes cuya etiqueta `latest` no se ha actualizado desde que salió go1.27.5, porque no pueden traer la última versión de Go.

## Criterio de aceptación

La imagen tiene que pasar los tests con la orden con la que se van a probar:

    docker run -u 1001 -t -v `pwd`:/app/test kevings7/optibalsa

Esa orden lanza el contenedor con un usuario distinto al de la imagen y monta el proyecto en `/app/test` sin permiso de escritura, así que la imagen no puede necesitar escribir en ese directorio.

Además, tiene que usar la última versión estable de Go sin fijar ningún número de versión, para que los tests comprueben el proyecto con la versión que se publica. El 16 de diciembre de 2026 es go1.27.5, según `https://go.dev/VERSION?m=text`, y lo compruebo con `go version` dentro del contenedor.

Por la misma razón, el sistema operativo tiene que ser una versión estable y no una en desarrollo.

## Criterio de elección

La imagen se construye una vez y se usa cada vez que se pasan los tests, así que elijo por el tiempo que tarda `docker run` en pasarlos. Lo mido con hyperfine, con 3 ejecuciones de calentamiento y 30 medidas, sobre la imagen ya descargada.

Si las medias ± σ de dos imágenes se solapan, cuenta como empate. Entonces elijo la que menos hay que descargar, porque cada máquina nueva, como la del profesor o la de GitHub Actions, tiene que bajarla antes de ejecutarla. Lo saco de la columna `CONTENT SIZE` de `docker images`, que es el tamaño comprimido.