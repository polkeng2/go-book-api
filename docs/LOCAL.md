# Entorno local de pruebas

Requiere Docker y una copia JSON de producción (salida de `GET /books`) en `backups/books-*.json` (fuera de git).

Levantar Postgres en `127.0.0.1:5433` con la copia cargada (sin contraseña, solo local):

```powershell
docker compose -f compose.dev.yml up -d --wait
```

Tests (escriben en esa base de datos y limpian lo que crean):

```powershell
go test ./...
```

Volver a la copia original (los datos viven en memoria):

```powershell
docker compose -f compose.dev.yml down
```
