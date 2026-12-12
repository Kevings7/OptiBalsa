# Automatización del proyecto

## Gestor de dependencias

Se utiliza [Go Modules](https://go.dev/ref/mod), integrado en Go, para gestionar las dependencias del proyecto.

Actualmente el proyecto no tiene dependencias externas, por lo que `go mod download` no descarga ningún módulo adicional. Esta orden se utiliza en la tarea `install` para que siga siendo válida cuando se incorporen dependencias.

### Criterios

- **Tiempo de instalación:** en un entorno vacío, como un contenedor o un workflow, hay que preparar el gestor antes de lanzar ninguna tarea. Se considerará mejor el que menos tiempo tarde en estar listo. 

- **Tiempo que añade a `check`:** las tareas se lanzarán en cada cambio. Se compara con lo que tarda la misma orden sin ningún gestor, y se considera la que menos tiempo sume.



## Gestor de tareas

Se han considerado cuatro herramientas. No se han incluido Just y Task porque en la revisión se pidió utilizar herramientas distintas de las habituales.

- **[GNU Make](https://www.gnu.org/software/make/):** las tareas se definen en un `Makefile`. Resulta interesante porque es una herramienta de propósito general que no depende del lenguaje del proyecto.
- **[xc](https://github.com/joerdav/xc):** las tareas se definen en un fichero Markdown. Resulta interesante porque las tareas quedan documentadas en el mismo fichero en el que se definen, sin añadir un formato de configuración específico.
- **[goyek](https://github.com/goyek/goyek):** las tareas se escriben en Go, en un módulo del propio proyecto. Resulta interesante porque en un proyecto escrito en Go permite definir las tareas con el mismo lenguaje y sus herramientas.
- **[mise](https://mise.jdx.dev/):** las tareas se definen en un `mise.toml`. Resulta interesante porque, además de ejecutar tareas, puede gestionar las versiones de las herramientas que necesita el proyecto.



### Pruebas


En las cuatro herramientas, `check` ejecuta `gofmt -e -l .`, que comprueba la sintaxis de los ficheros Go sin modificarlos ni compilar el proyecto.

Tiempo de preparación:

- GNU Make: ya disponible en la imagen, en `/usr/bin/make`.
- xc 0.9.0 (binario de su release oficial): **1,575 s**.
- goyek (descarga de su módulo): **3,504 s**.
- mise: **7,727 s**.

![GNU Make disponible en la imagen](img/makeDisponible.png)
![Preparación de xc](img/preparacionXc.png)
![Preparación de goyek](img/preparacionGoyek.png)
![Preparación de mise](img/preparacionMise.png)

Tiempo de `check`, medido con Hyperfine con 3 ejecuciones de calentamiento y 30 mediciones por orden, sin pasar por la shell (opción `-N`) para que su tiempo de arranque no afecte a la medición:

- Sin gestor: **4,3 ms**.
- GNU Make: **6,5 ms** (añade 2,2 ms).
- xc: **7,5 ms** (añade 3,2 ms).
- mise: **17,5 ms** (añade 13,2 ms).
- goyek: **50,3 ms** (añade 46,0 ms, porque `go run` compila el código de las tareas antes de ejecutarlas).

![Tiempo de check con cada gestor](img/hyperfinecomparacion.png)

## Elección

Se ha elegido GNU Make como gestor de tareas de OptiBalsa.

GNU Make ya está disponible en la imagen utilizada, por lo que no añade tiempo de preparación, frente a los 1,575 s de xc, los 3,504 s de goyek y los 7,727 s de mise. Al ejecutar `check` añade 2,2 ms respecto a la orden sin gestor, frente a los 3,2 ms de xc, los 13,2 ms de mise y los 46,0 ms de goyek.

Las cuatro herramientas cumplen los dos criterios, y GNU Make es la que obtiene el mejor resultado en ambos.

Go Modules seguirá siendo el encargado de gestionar las dependencias, y GNU Make se utilizará únicamente para lanzar las tareas del proyecto: `install`, `check` y `test`.