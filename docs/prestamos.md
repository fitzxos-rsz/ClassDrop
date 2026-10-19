# Préstamos

```mermaid
stateDiagram-v2
  disponible --> en_uso: escaneo
  en_uso --> pendiente_confirmacion: devolución
  pendiente_confirmacion --> disponible: ambas confirmaciones/cierre forzado
```

`POST /prestamos/escanear` recibe `codigo` y `fin`; ubicación y devolución requieren ser profesor responsable, salvo confirmación administrativa. El cierre forzado requiere `cierre_forzado` y motivo. El índice parcial de préstamo activo impide duplicados; un segundo escaneo del mismo profesor devuelve el préstamo existente.
