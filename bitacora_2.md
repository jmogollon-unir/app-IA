Prompt 1: Auditoría de tests actuales y configuración del entorno:
Actúa como ingeniero de QA en Go. Revisa el proyecto completo.
Necesito que:
Analices qué casos de prueba ya están cubiertos y qué huecos críticos faltan (casos límite, errores HTTP, filtros, siembra de datos).
Me indiques los comandos exactos de terminal para ejecutar las pruebas, medir cobertura (-coverprofile) y detectar condiciones de carrera (-race), además de un script o comando limpio para correr toda la suite de pruebas.
No modifiques todavía archivos de código ni de test; dame primero el diagnóstico y la estrategia de pruebas.
Resultado:
Diagnóstico
No modifiqué archivos de código ni de pruebas. Revisé db_test.go, handlers_test.go, db.go, handlers.go y main.go.
La suite actual pasa con go test ./... y go test -race ./.... La cobertura medida es 55,8 % de sentencias. El perfil señala que las funciones de formularios HTML no tienen cobertura; run y main tampoco están cubiertas.
Casos ya cubiertos
La prueba de base de datos crea y vuelve a abrir SQLite, carga los tres datos del fixture data/tasks.json, verifica que la siembra repetida no duplique tareas y prueba el CRUD, un cambio de estado y los errores de tarea inexistente.
La prueba HTTP verifica una combinación de filtros (pending y high), rechazo de título vacío al crear y editar, operaciones básicas del API, el 404 al borrar una tarea inexistente, y respuestas correctas de /app y /.
La prueba de carrera finaliza sin reportar condiciones de carrera.
Huecos importantes
Filtros: falta probar estado completado, aliases true/false, estado inválido, prioridad sin filtro de estado, combinación inversa, coincidencia de mayúsculas y resultados vacíos. El código acepta cualquier valor de priority y devuelve una lista vacía si no coincide; conviene decidir si ese comportamiento es intencional.
Errores HTTP: faltan pruebas de JSON malformado, campos desconocidos, cuerpo mayor a 1 MiB, objetos JSON adicionales, IDs inválidos, métodos no permitidos y errores al actualizar o alternar una tarea inexistente. También conviene comprobar el formato JSON y el Content-Type de las respuestas de error.
Datos de entrada: se valida título vacío, pero no se prueban título ausente, prioridad inválida o vacía, fecha límite, valores de completed, ni los campos devueltos tras crear y actualizar. Actualmente no parece haber validación de prioridad o fecha en el handler.
Siembra: la repetición está cubierta, pero faltan errores de archivo inexistente o JSON inválido, entrada vacía, duplicados/IDs conflictivos y confirmar que un error a mitad del archivo revierte toda la transacción.
Base de datos y contexto: faltan lecturas con tabla vacía, orden de resultados, cambios repetidos de estado, contextos cancelados y caminos de fallo de apertura/consulta.
Panel y arranque: los handlers de formulario (POST /app/tasks, toggle y delete) no se prueban. Tampoco se ejercitan las rutas de error de renderizado, archivo estático ausente ni el arranque/configuración del servidor.
Interfaz: las pruebas Go no cubren el JavaScript del navegador ni el flujo completo de edición, confirmación y visualización de errores.
El detector de carreras pasó, pero no hay pruebas concurrentes: esa ejecución no comprueba por sí sola el comportamiento bajo solicitudes simultáneas. Recomiendo añadir casos concurrentes de lectura y escritura, además de siembras simultáneas si se espera ese uso.
Comandos para ejecutar
Desde el directorio del módulo:
cd "/Users/jcmb/Documents/U-UNIR/Cursos/IA/GENIA/Code"

Suite completa, sin reutilizar resultados en caché:
go test -count=1 ./...

Para correr la suite y el análisis estático en una sola secuencia:
set -e
go test -count=1 ./...
go vet ./...

Medir cobertura y consultar el porcentaje por función; el perfil queda fuera del repositorio:
go test -coverprofile=/tmp/gestor-tareas.cover ./...
go tool cover -func=/tmp/gestor-tareas.cover

Para abrir un informe HTML de cobertura:
go tool cover -html=/tmp/gestor-tareas.cover

Detectar condiciones de carrera:
go test -race -count=1 ./...

En el entorno actual, CGO_ENABLED=1, y ese último comando ya pasó. El driver SQLite usado por la aplicación sigue siendo modernc.org/sqlite; el uso de -race corresponde a la instrumentación de pruebas.

Estrategia recomendada: primero completar las pruebas de filtros, validación HTTP y siembra transaccional; después cubrir formularios y persistencia bajo errores; finalmente añadir pruebas concurrentes y usar -race. Conservaría /tmp/gestor-tareas.cover solo si se quiere comparar el nuevo porcentaje; no fijaría un umbral de cobertura hasta completar primero esos casos críticos.

Prompt 2: Pruebas unitarias de persistencia y carga de datos:
Con base en db.go y data/tasks.json, amplía o refactoriza db_test.go (código completo y compilable, sin TODO ni pseudocódigo) para cubrir con pruebas unitarias bien estructuradas:
Creación, lectura, actualización, toggle y borrado de tareas. Comportamiento ante IDs inexistentes (ErrTaskNotFound en update, toggle y delete). Carga inicial desde data/tasks.json cuando la tabla está vacía y no duplicación al reintentar sembrar cuando ya existen registros. Uso de bases de datos temporales aisladas por test para que nunca afecten a la base de datos local del proyecto.
Resultado:
Refactoricé db_test.go con pruebas separadas para crear, leer, actualizar, alternar estado y borrar tareas; también verifica ErrTaskNotFound en actualización, toggle y borrado.
Las pruebas de siembra comparan los registros con data/tasks.json y comprueban que repetirla no cambia los datos. Cada test abre su propia base en t.TempDir() y la cierra al finalizar, por lo que no usa ni altera tasks.db.
Validación: go test -count=1 ./... y go test -race -count=1 ./... pasan.

Prompt 3: Pruebas de integración de la API HTTP y rutas:
Con base en handlers.go y main.go, amplía o actualiza handlers_test.go usando net/http/httptest (código completo y compilable, sin TODO ni pseudocódigo) para probar:
GET /api/v1/tasks (listado completo y filtros por status y priority, incluyendo combinaciones).
POST /api/v1/tasks con datos válidos (HTTP 201/200 y persistencia) y con título vacío o JSON inválido (HTTP 400).
PUT /api/v1/tasks/{id}, PATCH /api/v1/tasks/{id}/toggle y DELETE /api/v1/tasks/{id} en escenarios exitosos, ID inexistente (HTTP 404) e ID inválido.
Respuesta de / (static/index.html) y /app (panel renderizado).
Resultado:
Actualicé handlers_test.go con pruebas httptest para:
GET /api/v1/tasks: listado, filtros por estado y prioridad, combinaciones y estado inválido.
POST: creación con respuesta 201 y verificación de persistencia; título vacío y JSON inválido con respuesta 400.
PUT, PATCH /toggle y DELETE: éxito y verificación del cambio persistido; ID inexistente con 404 e ID inválido con 400.
GET / y GET /app: contenido HTML y datos del panel.
Las pruebas usan el helper compartido que crea bases SQLite temporales aisladas por test. No cambié archivos de producción.
Verificación: go test -count=1 ./..., go test -race -count=1 ./... y go vet ./... pasan.
