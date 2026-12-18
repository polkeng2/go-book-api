# Saneamiento del catálogo (issue #3)

## 1. Generar y revisar (en tu ordenador)

```powershell
python sanejament/generar.py
```

Abre `backups/revisio.csv` (una fila por campo cambiado, valores entre « » para ver los espacios). No sigas sin aprobarlo.

Probarlo contra el Postgres local (`docs/LOCAL.md`):

```powershell
python -m unittest discover -s sanejament
```

## 2. Copiar a la VPS

Estos archivos, a la carpeta donde está el `docker-compose.yml` de producción:
`backups/sanejament.sql`, `sanejament/verificar.sql`, `sanejament/aplicar.sh` y `biblioteca.csv`. Por ejemplo, con `scp`.

## 3. Aplicar (en la VPS, desde esa carpeta)

Todo de una vez (para la API, copia, aplica, verifica y la arranca):

```bash
bash aplicar.sh
```

### O paso a paso

Los comandos leen usuario y base de datos de las variables del contenedor. No escribas credenciales.
Para la API mientras dure, para que nadie edite:

```bash
docker compose stop go-app
DB=$(docker compose ps -q go_db)
```

Copia previa. Comprueba que el archivo no está vacío antes de seguir:

```bash
docker exec "$DB" sh -c 'pg_dump -Fc -U "${POSTGRES_USER:-postgres}" -d "$POSTGRES_DB"' > abans-sanejar.dump
ls -lh abans-sanejar.dump
```

Aplicar (una transacción: si algún libro cambió desde la copia JSON, no se aplica nada):

```bash
docker exec -i "$DB" sh -c 'psql -v ON_ERROR_STOP=1 -U "${POSTGRES_USER:-postgres}" -d "$POSTGRES_DB"' < sanejament.sql
```

Verificar (todas las líneas deben acabar en `|0`; el total será distinto si se han añadido o borrado libros desde la copia):

```bash
docker cp biblioteca.csv "$DB":/tmp/biblioteca.csv
docker exec -i "$DB" sh -c 'psql -qAt -v ON_ERROR_STOP=1 -U "${POSTGRES_USER:-postgres}" -d "$POSTGRES_DB"' < verificar.sql
```

Arrancar la API otra vez:

```bash
docker compose start go-app
```

## Vuelta atrás

Restaura el dump (se pierde lo editado después de hacerlo). Para la API y define `DB` como en el paso 3; al terminar, arráncala:

```bash
docker exec -i "$DB" sh -c 'pg_restore --clean --if-exists --single-transaction -U "${POSTGRES_USER:-postgres}" -d "$POSTGRES_DB"' < abans-sanejar.dump   # o el .dump con fecha que creó aplicar.sh
```

## 4. Excel nuevo (tras verificar)

Guarda `GET /books` de producción en `backups/despres-AAAA-MM-DD.json` (no `books-*.json`: esa es la copia previa que usan el generador y el entorno local) y:

```powershell
python sanejament/excel.py backups/despres-AAAA-MM-DD.json backups/biblioteca-AAAA-MM-DD.xlsx
```

Ábrelo y, si está bien, borra `backups/biblioteca-2026-12-17-abans-sanejar.xlsx`.
