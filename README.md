# Gestor de Tareas Web en Go (SQLite)

Aplicación web local para la gestión de tareas personales desarrollada mediante asistentes de programación basados en IA, acompañada de su suite de pruebas automatizadas (unitarias y de integración).

Permite crear, listar, filtrar (por estado y prioridad), actualizar, marcar como completadas y eliminar tareas, manteniendo los datos almacenados de forma persistente en una base de datos local SQLite sin depender de servicios externos.

---

## Pila tecnológica y justificación de dependencias

* **Lenguaje:** Go 1.27.5.
* **Biblioteca estándar:**
  * `net/http`: servidor web y enrutamiento nativo por método HTTP y parámetros de ruta (Go 1.22+), evitando frameworks web de terceros.
  * `html/template`: renderizado seguro en servidor del panel web (`/app`).
  * `database/sql`: interfaz estándar de acceso a datos relacionales.
  * `testing` y `net/http/httptest`: pruebas unitarias y de integración HTTP sin frameworks externos.
* **Dependencia externa única:**
  * `modernc.org/sqlite`: driver SQLite implementado en Go puro. Permite persistencia local en archivo (`tasks.db`) sin requerir compilador de C ni `CGO_ENABLED=1` para compilar o ejecutar la aplicación.

---

## Estructura del proyecto

```text
gestor-tareas/
├── go.mod                 # Definición del módulo y dependencia modernc.org/sqlite
├── go.sum                 # Checksums de dependencias
├── main.go                # Inicialización de DB, carga de fixtures y arranque del servidor (:8080)
├── db.go                  # Modelo Task, esquema SQLite, CRUD y siembra transaccional
├── db_test.go             # Pruebas unitarias de persistencia, CRUD y carga de datos
├── handlers.go            # Controladores de API REST (/api/v1/tasks) y panel (/app)
├── handlers_test.go       # Pruebas de integración HTTP (filtros, validaciones y rutas)
├── data/
│   └── tasks.json         # Datos iniciales de prueba cargados si la tabla está vacía
└── static/
    └── index.html         # Interfaz web interactiva (HTML, CSS y JavaScript)
```

## Instalación

Requisitos: **Go 1.27.5 o posterior** (<https://go.dev/dl/>).

```sh
git clone git@github.com:jmogollon-unir/app-IA.git
cd 
go mod download
go build ./...
```

## Ejecución

```sh
go run ./...
```

Abre <http://localhost:8080>.

http://localhost:8080/api/v1/tasks — API REST JSON (GET, POST, PUT, PATCH /toggle, DELETE).

## Pruebas

Las pruebas no necesitan arrancar el servidor:

```sh
go vet ./...                        # Análisis estático del código
go test -count=1 ./...              # Suite completa de pruebas sin caché
go test -race -count=1 ./...        # Pruebas con detector de condiciones de carrera
go test -cover -count=1 ./...       # Porcentaje de cobertura por paquete
```

Variantes útiles:

```sh
# Ejecutar pruebas en orden aleatorio para verificar independencia entre tests
go test -shuffle=on -count=1 ./...

# Generar reporte detallado de cobertura por función fuera del repositorio
go test -coverprofile=/tmp/gestor-tareas.cover ./...
go tool cover -func=/tmp/gestor-tareas.cover
```
