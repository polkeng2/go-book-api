#!/usr/bin/env bash
# Para la API, hace la copia, aplica sanejament.sql, verifica y vuelve a arrancar la API.
# Ejecutar en la carpeta del docker-compose.yml de producción, con sanejament.sql,
# verificar.sql y biblioteca.csv al lado:   bash aplicar.sh
set -euo pipefail

for f in sanejament.sql verificar.sql biblioteca.csv; do
    [ -s "$f" ] || { echo "Falta $f en $(pwd). No se ha tocado nada."; exit 1; }
done

DB=$(docker compose ps -q go_db)
[ -n "$DB" ] || { echo "El contenedor go_db no está en marcha. No se ha tocado nada."; exit 1; }

# Usuario y base de datos salen de las variables del contenedor.
CONN='-U "${POSTGRES_USER:-postgres}" -d "$POSTGRES_DB"'
in_db() { docker exec -i "$DB" sh -c "$1 $CONN"; }

trap 'echo "Arrancando la API..."; docker compose start go-app' EXIT
docker compose stop go-app

# Nombre con fecha y hora: repetir el script nunca pisa una copia anterior.
DUMP="abans-sanejar-$(date +%Y%m%d-%H%M%S).dump"
in_db "pg_dump -Fc" > "$DUMP"
[ -s "$DUMP" ] || { echo "La copia $DUMP está vacía. No se ha aplicado nada."; exit 1; }
echo "Copia guardada: $DUMP"

in_db "psql -q -v ON_ERROR_STOP=1" < sanejament.sql || { echo "No se ha aplicado nada."; exit 1; }

docker cp biblioteca.csv "$DB":/tmp/biblioteca.csv
RESULT=$(in_db "psql -qAt -v ON_ERROR_STOP=1" < verificar.sql)
echo "$RESULT"

if echo "$RESULT" | grep -qv '|0$'; then
    echo "APLICADO, pero hay comprobaciones distintas de 0. Para deshacerlo: ver 'Vuelta atrás' en el README, con $DUMP."
    exit 1
fi
echo "Aplicado y verificado."
