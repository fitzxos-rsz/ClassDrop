# Pendientes y vencimientos

| Endpoint | Permiso | Uso |
| --- | --- | --- |
| `GET /api/v1/pendientes?page=1&limit=20` | `ver_pendientes` | Préstamos vencidos y devoluciones pendientes. |
| `GET /api/v1/pendientes/resumen` | `ver_pendientes` | Contadores para el tablero administrativo. |

Ejemplo de elemento:

```json
{"prestamo_id":"uuid","equipo_codigo":"PROY-01","profesor":"Ana","ubicacion":"Aula 101","fin":"2026-10-19T12:00:00Z","vencido":true,"minutos_retraso":16,"falta_confirmacion":"administrativo"}
```

`VENCIMIENTO_GRACIA_MIN` controla la gracia (15 minutos por defecto). El front pinta prioridad usando `vencido`, `minutos_retraso` y `falta_confirmacion`; no calcula vencimientos por su cuenta.
