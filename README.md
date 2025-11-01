# Todo Tasks CLI

Una aplicación de línea de comandos para gestionar tareas usando Go y GORM.

## Requisitos

- Go 1.18 o superior
- SQLite3 (la base de datos se crea automáticamente)

## Instalación

1. Clona el repositorio:
   ```sh
   git clone <repo-url>
   cd todo-tasks
   ```

````
2. Instala las dependencias:
   ```sh
go mod tidy
````

## Uso

Compila y ejecuta el programa principal:

```sh
go run main.go
```

O usa los comandos CLI:

### Agregar una tarea

```sh
go run main.go add "Título de la tarea"
```

### Listar tareas

- Solo tareas pendientes:
  ```sh
  go run main.go list
  ```

````
- Todas las tareas (incluidas completadas):
  ```sh
go run main.go list --all
````

### Marcar tarea como completada

```sh
go run main.go complete <id>
```

### Eliminar tarea

```sh
go run main.go delete <id>
```

## Estructura del proyecto

- `main.go`: punto de entrada
- `cmd/`: comandos CLI (`add.go`, `list.go`, `complete.go`, `delete.go`, `root.go`)
- `internal/task/`: lógica de tareas
- `internal/db/`: conexión a la base de datos

## Notas

- Las tareas se almacenan en `tasks.db` (SQLite).
- El formato de fecha es RFC3339: `2025-10-30T17:06:15-05:00`.

## Licencia

Consulta el archivo `LICENSE` para más información.
