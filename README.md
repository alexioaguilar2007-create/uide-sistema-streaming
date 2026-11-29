# StreamUIDE: sistema de gestión de contenido audiovisual

Proyecto académico de Programación Orientada a Objetos de la UIDE. **Integrantes:** Alexis Aguilar y Anna Paula Mena.

StreamUIDE es una aplicación de consola en Go que administra títulos, usuarios y favoritos mediante datos ficticios. Este avance implementa las funciones de gestión descritas a continuación; no reproduce ni transmite videos y no procesa pagos ni contraseñas.

## Funciones implementadas

- Registrar, consultar, buscar por nombre o género, editar y desactivar títulos.
- Registrar y consultar usuarios ficticios.
- Agregar y retirar favoritos, verificando que el usuario y el título activo existan y rechazando duplicados.
- Guardar y cargar los datos desde un archivo JSON local.
- Validar las entradas y comunicar errores sin confirmar cambios que no se pudieron guardar.

## Ejecución

Se requiere Go 1.24 o posterior. Desde la raíz del repositorio:

```sh
go run ./cmd/streamuide
```

El programa crea `streamuide.json` en el directorio de ejecución. Introduce únicamente datos ficticios. Para ejecutar las pruebas:

```sh
go test ./...
go vet ./...
```

## Organización y conceptos de la unidad

- `cmd/streamuide`: entrada de la aplicación y menú de consola.
- `internal/sistema`: entidades, operaciones, validaciones y almacenamiento.
- `internal/catalogo`: funciones iniciales del catálogo, conservadas como parte del historial del proyecto.
- `internal/sistema/sistema_test.go` y `internal/catalogo/catalogo_test.go`: pruebas automatizadas.

La estructura `Sistema` conserva su estado y repositorio en campos privados. Sus métodos controlan las modificaciones y devuelven errores cuando no se cumple una regla. La interfaz `Repositorio` separa las operaciones de la aplicación del mecanismo de persistencia; `ArchivoJSON` es una implementación y las pruebas utilizan otra en memoria. Antes de actualizar el estado en memoria se guarda una copia, de modo que un fallo de escritura no confirma la operación. Los comentarios explican puntos relevantes del guardado.

## Límites y mejoras futuras

La interfaz es local, sin autenticación ni perfiles con permisos. El archivo JSON es adecuado para una demostración individual; no implementa acceso concurrente ni una base de datos. Entre las mejoras futuras están una interfaz más completa, controles de edición adicionales y pruebas de interacción más amplias.

## Referencias

- The Go Authors. [Tutorial: Create a module](https://go.dev/doc/tutorial/create-module).
- The Go Authors. [Paquetes de la biblioteca estándar](https://pkg.go.dev/std).
- The Go Authors. [Interfaces and other types](https://go.dev/doc/effective_go#interfaces_and_types).
