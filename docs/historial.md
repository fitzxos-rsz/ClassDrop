# Historial

`GET /api/v1/equipos/{id}/historial?page=1&limit=20&accion=cambio_estado&desde=2026-01-01T00:00:00Z` requiere `ver_historial` y devuelve orden inverso:

```json
{"items":[{"id":"uuid","accion":"cambio_estado","estado_anterior":"disponible","estado_nuevo":"mantenimiento","nota":"Lámpara dañada","fecha":"2026-01-01T10:00:00Z"}],"page":1,"limit":20}
```

Uso dentro de la misma transacción del cambio:

```go
database.WithTx(ctx, pool, func(tx pgx.Tx) error {
  // UPDATE equipos ... usando tx
  return service.RegistrarMovimiento(ctx, tx, service.MovimientoInput{EquipoID: equipoID, UsuarioID: actorID, Accion: domain.MovimientoCambioEstado, EstadoAnterior: "disponible", EstadoNuevo: "mantenimiento"})
})
```

La migración bloquea `UPDATE` y `DELETE` con trigger y revoca ambos privilegios para `PUBLIC`; la aplicación solo inserta y consulta.
