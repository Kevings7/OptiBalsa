# Automatización del proyecto

## Gestor de dependencias

[Go Modules](https://go.dev/ref/mod) es el gestor de dependencias que trae Go, y lo usa cualquier proyecto escrito en este lenguaje.

La tarea `install` ejecuta `go mod download`, que descarga las dependencias que aparecen en `go.mod`.

## Gestor de tareas

### Criterios

- **Tiempo de instalación:** lo que se tarda en tener el gestor listo en un contenedor vacío.
- **Tiempo de ejecución de `check`:** lo que tarda la tarea lanzada con el gestor, comparado con lanzar la misma orden a mano.

Elijo el gestor que menos tarde en instalarse y en ejecutar `check`.

### Opciones

Comparo cuatro gestores. Dejo fuera Just y Task porque en la revisión se pidieron otros menos habituales.

- **[GNU Make](https://www.gnu.org/software/make/):** sirve para cualquier lenguaje.
- **[xc](https://github.com/joerdav/xc):** las tareas se pueden leer como documentación, porque se escriben en Markdown.
- **[goyek](https://github.com/goyek/goyek):** las tareas se escriben en Go, el mismo lenguaje del proyecto.
- **[mise](https://mise.jdx.dev/):** además de lanzar tareas, gestiona las versiones de las herramientas.

### Pruebas

He medido los cuatro gestores en contenedores con la imagen `golang:1.26.10-bookworm`, que trae la versión de Go del proyecto. Para medir la instalación he usado un contenedor nuevo con cada uno.

En las cuatro herramientas, `check` ejecuta `gofmt -e -l .`, que comprueba la sintaxis de los ficheros Go sin modificarlos ni compilar el proyecto.

Tiempo de instalación:

- GNU Make: ya disponible en la imagen, en `/usr/bin/make`.
- xc 0.9.0 (binario de su release oficial): **1,575 s**.
- goyek (descarga de su módulo): **3,504 s**.
- mise: **7,727 s**.

![GNU Make disponible en la imagen](img/makeDisponible.png)
![Instalación de xc](img/preparacionXc.png)
![Instalación de goyek](img/preparacionGoyek.png)
![Instalación de mise](img/preparacionMise.png)

Tiempo de ejecución de `check`, medido con Hyperfine con 3 ejecuciones de calentamiento y 30 mediciones por orden, sin pasar por la shell (opción `-N`) para que su tiempo de arranque no afecte a la medición:

- Sin gestor: **4,3 ms**.
- GNU Make: **6,5 ms** (añade 2,2 ms).
- xc: **7,5 ms** (añade 3,2 ms).
- mise: **17,5 ms** (añade 13,2 ms).
- goyek: **50,3 ms** (añade 46,0 ms, porque `go run` compila el código de las tareas antes de ejecutarlas).

![Tiempo de check con cada gestor](img/hyperfinecomparacion.png)

## Elección

Elijo GNU Make porque es el que menos tarda en los dos criterios:

- **Instalación:** ya viene en la imagen, así que no hay que instalarlo. xc tarda 1,575 s, goyek 3,504 s y mise 7,727 s.
- **Ejecución de `check`:** tarda 2,2 ms más que la orden a mano. xc tarda 3,2 ms más, mise 13,2 ms y goyek 46,0 ms.

Go Modules gestiona las dependencias y GNU Make solo lanza las tareas.
