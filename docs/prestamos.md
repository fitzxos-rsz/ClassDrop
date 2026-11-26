# Préstamos

```mermaid
stateDiagram-v2
  disponible --> en_uso: escaneo
  en_uso --> pendiente_confirmacion: devolución
  pendiente_confirmacion --> disponible: ambas confirmaciones/cierre forzado
```

`POST /prestamos/escanear` recibe `codigo` y `fin`; la fecha límite se persiste aun cuando no existe una reserva. La API rechaza equipos fijos de aula y equipos o kits con una reserva vigente de otro profesor. Un kit se bloquea y presta como una sola unidad aunque se escanee uno de sus componentes.

La devolución solo la confirma el profesor responsable; la confirmación administrativa requiere el permiso `confirmar_devolucion`. Ambas confirmaciones cierran el préstamo. El cierre forzado requiere `cierre_forzado`, motivo y que el préstamo activo ya haya excedido su fecha límite más la gracia configurada. Los préstamos cerrados no se vuelven a modificar.
