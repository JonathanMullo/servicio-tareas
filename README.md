# Servicio Web de Tareas en Go (gorilla/mux)

API REST sencilla para gestionar tareas, hecha en Go con el enrutador `gorilla/mux`.
Las tareas se guardan en memoria (un `map` protegido con `sync.Mutex`).

## Estructura

```
servicio-tareas/
├── go.mod      # Módulo y dependencias (gorilla/mux v1.8.1)
├── main.go     # Código del servicio
└── README.md
```

Modelo de una tarea:

```json
{ "id": 1, "title": "Estudiar Go", "done": false }
```

## Cómo ejecutarlo

```bash
cd servicio-tareas
go mod tidy        # descarga gorilla/mux y genera go.sum
go run main.go     # el servidor queda en http://localhost:8080
```

> El `go.mod` se creó con `go mod init servicio-tareas` y la dependencia se agrega con
> `go get github.com/gorilla/mux` (o `go mod tidy`, que además genera `go.sum`).

## Endpoints

### Parte 1: CRUD básico

| Método | Ruta           | Descripción                   | Respuesta |
|--------|----------------|-------------------------------|-----------|
| POST   | `/tasks`       | Crear una tarea               | 201 Created |
| GET    | `/tasks`       | Obtener todas las tareas      | 200 OK |
| GET    | `/tasks/{id}`  | Obtener una tarea por ID      | 200 / 404 |
| PUT    | `/tasks/{id}`  | Actualizar una tarea por ID   | 200 / 404 |
| DELETE | `/tasks/{id}`  | Eliminar una tarea por ID     | 204 / 404 |

### Parte 2: Reto

| Método | Ruta                              | Descripción |
|--------|-----------------------------------|-------------|
| GET    | `/tasks/search?title=palabraClave` | Tareas cuyo título contiene el texto (no distingue mayúsculas) |
| GET    | `/tasks/filter?done=true`          | Tareas filtradas por estado (`true` o `false`) |

## Pruebas con curl

```bash
# Crear tareas
curl -X POST localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"Estudiar Go","done":false}'
curl -X POST localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"Hacer deber de Go","done":true}'
curl -X POST localhost:8080/tasks -H "Content-Type: application/json" -d '{"title":"Comprar pan","done":false}'

# Listar todas
curl localhost:8080/tasks

# Obtener por ID
curl localhost:8080/tasks/1

# Actualizar
curl -X PUT localhost:8080/tasks/1 -H "Content-Type: application/json" -d '{"title":"Estudiar Go a fondo","done":true}'

# Eliminar
curl -X DELETE localhost:8080/tasks/3

# Reto: buscar por título
curl "localhost:8080/tasks/search?title=go"

# Reto: filtrar por estado
curl "localhost:8080/tasks/filter?done=true"
```

En Windows (PowerShell) se puede usar `curl.exe` con las mismas opciones, o Postman/Thunder Client.

## Decisiones de diseño

- **gorilla/mux** permite definir rutas con variables (`{id}`) y restringirlas por método HTTP con `.Methods("GET")`.
- Las rutas `/tasks/search` y `/tasks/filter` se registran **antes** que `/tasks/{id}`, y además `{id}` usa la
  expresión regular `[0-9]+`, así "search" y "filter" nunca se confunden con un ID.
- `sync.Mutex` evita problemas cuando llegan varias peticiones a la vez (cada petición corre en su propia goroutine).
- Validaciones: JSON inválido o `title` vacío → 400; ID inexistente → 404; `done` que no sea booleano → 400.
- Las respuestas son JSON con el header `Content-Type: application/json`.
