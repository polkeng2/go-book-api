# Frontend (book-app)

Next.js en `../book-app`; llamadas en `app/hooks/useApi.ts`.

Lo que espera de la API (no romper sin tocar el front):
- `GET /books` devuelve todos los libros en un array plano, ordenados por `id`. Filtra, ordena y calcula estadísticas en el cliente.
- Para editar busca el libro por `id` en esa lista; no usa `GET /books/{id}` ni `/books/first`.
- Tras POST/PUT/DELETE ignora la respuesta y vuelve a pedir `GET /books`.
- `POST /books` → 201 con el Llibre guardado, incluido su `id` real.
- `PUT /books/{id}` → 200 con el Llibre guardado; 404 si el id no existe.
- `DELETE /books/{id}` → 200 sin cuerpo; 404 si el id no existe. Los ids borrados no se reutilizan.
- Al crear y editar, los campos de texto se guardan sin espacios al principio ni al final: la respuesta puede diferir de lo enviado.
- `POST /login` → token como string JSON; lo manda luego como `Authorization: <token>` (sin `Bearer`).
- Campos JSON en catalán y minúscula; `prestatge`/`posicio` como strings numéricos.
