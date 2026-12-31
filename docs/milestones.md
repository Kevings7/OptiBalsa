A continuación se plantean los Milestones requeridos para el desarrollo;

## Milestone 0: Modelización inicial.

Se realizará un modelizado usando DDD a raíz de la HU001 con el objetivo de tener un modelado inicial codificado.

Será válido si se ha seguido la metodología DDD de manera acorde a la misma, dando lugar a un modelo mínimo del problema a partir de la historia de usuario. 

Con ello tendremos un PMV , manifestado como código, donde tendremos una representación lógica de los elementos del dominio y las relaciones existentes entre ellos.


## Milestone 1: Lógica de negocio de la HU001

Se implementa el reparto de la reserva de la balsa entre los 14 días que hay entre dos recargas, a partir del histórico climatológico de los últimos 5 años.

Será viable si pasan los tests que comprueban que:

- No se admite una reserva fuera de 0–100 %.
- La necesidad de agua de un día es su ETo menos su precipitación, y nunca es negativa.
- La necesidad esperada de cada día es la media de los 5 años anteriores, y si no hay datos se avisa del día que falta.
- El plan nunca gasta más de la reserva y da más a los días que más necesitan.
- Se gasta menos reserva en los periodos que necesitan menos agua.
- Tras una tormenta no se riega hasta que se gasta el agua de lluvia.

## Milestone 2: Replanificación y diferenciación entre fincas

Con medias de varios años, el reparto dentro de un periodo sale casi uniforme. En este hito se replanifica cada día con la reserva restante y la lluvia real del día anterior, y se aplica el reparto a las fincas de Bácor-Olivar y Pozo Alcón con el histórico de cada una (HU002).