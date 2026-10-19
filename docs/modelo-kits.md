# Modelo normalizado de kits

Un equipo tiene cero o un `kit_id`. Esa columna es la única relación de pertenencia; `kit_equipo` queda retirada. Un kit es la unidad de préstamo y es la fuente de verdad de `estado` y `ubicacion_id`: al actualizarlo se sincronizan todos sus componentes. Un trigger rechaza cambios directos que hagan divergir a un componente.

Al crear un kit nuevo, la primera asignación de un equipo inicializa su ubicación y estado; todas las posteriores deben coincidir. Para mover o cambiar el estado de un kit se actualiza el kit, nunca un componente individual.
