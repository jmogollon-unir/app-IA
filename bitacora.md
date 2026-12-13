Prompt 1: Inicialización y capa de base de datos:
Voy a hacer una aplicación web en Go para gestionar tareas con persistencia local en SQLite. 
Reglas y stack: Go 1.27.5, biblioteca estándar net/http (enrutado de Go 1.22 en adelante), html/template para el panel web, database/sql con el driver modernc.org/sqlite (sin CGO). Usa solo las dependencias necesarias. No uses ningún servicio externo. La base de datos se crea al arrancar la aplicación si no existe y se carga con datos de prueba desde archivos JSON, que también debes crear. Entregables de cada paso: código completo y compilable, sin pseudocódigo ni comentarios del tipo TODO.
Qué necesito en este paso: Comandos exactos de terminal para inicializar el módulo gestor-tareas e instalar modernc.org/sqlite. Código completo de db.go (paquete main) con el struct Task (id, title, description, priority, completed, due_date, created_at en JSON), creación de la tabla tasks si no existe y las funciones GetTasks, CreateTask, UpdateTask, ToggleTask y DeleteTask. No escribas todavía el servidor HTTP ni la interfaz web.
Resultado:
El código completo está en db.go. Incluye Task, creación de la tabla, apertura de la base de datos y las funciones GetTasks, CreateTask, UpdateTask, ToggleTask y DeleteTask. Las fechas se representan como cadenas y los cambios sobre IDs inexistentes devuelven ErrTaskNotFound.
También añadí data/tasks.json y SeedTasksFromJSON, que carga los datos de prueba en una transacción solo si la tabla está vacía. Al iniciar la aplicación, se debe llamar a esa función con la base de datos abierta. El módulo y su dependencia están en go.mod; no añadí servidor HTTP ni interfaz web.
Verificación: go test ./... pasa, con pruebas de CRUD, persistencia y carga de datos JSON.

Prompt 2: Rutas y controladores HTTP:
Ya tengo funcionando db.go. Ahora necesito conectar eso con un servidor web usando solo la librería estándar net/http de Go con enrutamiento por método y path, API REST JSON bajo /api/v1 y panel web renderizado en servidor bajo /app, por ejemplo: GET /api/v1/tasks, POST /api/v1/tasks, PUT /api/v1/tasks/{id}, PATCH /api/v1/ tasks/{id}/toggle y DELETE /api/v1/tasks/{id}).
Dame por separado el código de handlers.go y de main.go. En handlers.go valida que el título no llegue vacío al crear o editar (devolviendo status code correspondientes, por ejemplo: HTTP 400 con un JSON de error) y permite filtrar en GET /tasks por query params opcionales status y priority. En main.go haz que también se sirva un archivo estático static/index.html en la ruta raíz / y levanta el servidor en el puerto 8080.
Resultado:
He conectado el CRUD de db.go al servidor, sin añadir dependencias web.
handlers.go: API JSON en /api/v1/tasks y panel renderizado con html/template en /app. Rechaza títulos vacíos con HTTP 400, devuelve 404 para tareas inexistentes y filtra por status (completed/pending, también true/false) y priority.
main.go: abre tasks.db, carga los datos de prueba existentes, sirve la página estática en / y escucha en :8080.
static/index.html: página de inicio con enlaces al panel y a la API.
Verificación: go test ./... y go vet ./... pasan.

Prompt 3: Interfaz web
El backend en Go responde a los endpoints de /api/tasks. Ahora necesito el archivo static/index.html completo (con el CSS y el JavaScript).
Quiero una interfaz limpia y clara en español que tenga:
Un formulario arriba para agregar tarea (título, descripción, selector de prioridad baja/media/alta y fecha límite).
Controles para filtrar por estado (todas, pendientes, completadas) y por prioridad.
La lista de tareas donde cada tarjeta muestre sus datos, un botón o checkbox para marcarla como completada, opción para editar y botón para eliminar con confirmación.
Manejo de errores visible en pantalla pero sin exponer data, si el backend devuelve errores.
Resultado:
Actualicé static/index.html con una interfaz completa en español: creación de tareas, filtros por estado y prioridad, tarjetas con fechas y estado, edición en un diálogo, checkbox para completar y eliminación con confirmación. Los errores se muestran de forma clara sin exponer el contenido devuelto por el backend.
Nota de rutas: en el código actual del proyecto, la API está registrada como /api/v1/tasks, así que la página usa esa ruta. Si tu backend ahora expone /api/tasks, cambia API_URL al inicio del JavaScript.
Verifiqué la sintaxis del JavaScript; también pasan go test ./... y go vet ./....