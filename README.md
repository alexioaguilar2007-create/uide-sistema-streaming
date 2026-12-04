# StreamUIDE: sistema de gestión de contenido audiovisual

Proyecto académico de Programación Orientada a Objetos de la UIDE. **Integrantes:** Alexis Marcelo Aguilar Paredes y Anna Paula Mena.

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

## Arquitectura y decisiones del Autónomo 2

```mermaid
flowchart TD
    A[Menú de consola] --> B[Sistema]
    B --> C[Entidades y validaciones]
    B --> D[Interfaz Repositorio]
    D --> E[ArchivoJSON]
    E --> F[Archivo local]
    D --> G[Repositorio en memoria para pruebas]
```

El menú recibe entradas y delega las operaciones al sistema. Las entidades protegen sus campos con getters y setters; el constructor combina los setters para validar un título antes de registrarlo. Los slices conservan el orden del catálogo y los mapas permiten comprobar identificadores únicos y referencias de favoritos. El paquete catalogo conserva el prototipo funcional de la primera entrega, pero no es llamado por el menú actual.

```mermaid
flowchart TD
    A[Recibir datos] --> B{Validar entrada}
    B -->|Error| C[Informar y conservar estado]
    B -->|Correcto| D[Modificar copia]
    D --> E{Validar integridad}
    E -->|Error| C
    E -->|Correcto| F{Guardar JSON}
    F -->|Error| C
    F -->|Correcto| G[Confirmar estado]
```

La interfaz Repositorio permite probar las operaciones sin depender del disco. Los métodos MarshalJSON y UnmarshalJSON convierten las entidades a formatos con campos exportados para conservar la persistencia sin renunciar al encapsulamiento. Los errores centinela permiten identificar datos inválidos y duplicados con errors.Is. Los favoritos existentes de títulos desactivados se conservan, pero no se permiten nuevas asociaciones con títulos inactivos.

## Pruebas y conclusiones

Las pruebas comprueban registro, búsqueda, duplicados, favoritos, desactivación, edición persistente, fallo de guardado, referencias inválidas y conservación de la duración cuando falla un setter. Se priorizó la integridad de los datos sobre añadir nuevas funcionalidades. JSON es suficiente para este prototipo local, pero no resuelve concurrencia ni acceso multiusuario. La separación mediante interfaces permite sustituir el almacenamiento en una etapa futura.

## Límites y mejoras futuras

La interfaz es local, sin autenticación ni perfiles con permisos. El archivo JSON es adecuado para una demostración individual; no implementa acceso concurrente ni una base de datos. Entre las mejoras futuras están una interfaz más completa, controles de edición adicionales y pruebas de interacción más amplias.

## Referencias

- The Go Authors. [Tutorial: Create a module](https://go.dev/doc/tutorial/create-module).
- The Go Authors. [Paquetes de la biblioteca estándar](https://pkg.go.dev/std).
- The Go Authors. [Interfaces and other types](https://go.dev/doc/effective_go#interfaces_and_types).



## Evolución del Aprendizaje Autónomo 1 al 2

En la primera etapa definimos el objetivo, alcance y funcionalidades de StreamUIDE. En esta segunda etapa trabajamos sobre el código existente, incorporando los conceptos de programación orientada a objetos revisados durante las clases.

| Aspecto | Mejora realizada |
| --- | --- |
| Estructuras | Encapsulamiento de atributos y acceso mediante métodos. |
| Validaciones | Constructores y setters que rechazan datos incorrectos. |
| Integridad | Uso de mapas para detectar duplicados y referencias inválidas. |
| Almacenamiento | Validación de los datos y control de errores de persistencia. |
| Pruebas | Incorporación de casos de éxito y error. |

## Fundamentación de las decisiones técnicas

Decidimos mantener una arquitectura modular porque permite separar las responsabilidades del programa. El menú recibe los datos, el sistema ejecuta las operaciones, las entidades controlan sus atributos y el repositorio se encarga del almacenamiento.

La programación funcional se relaciona con esta arquitectura mediante la composición de funciones de búsqueda, validación y registro. Cada función cumple una responsabilidad específica y puede reutilizarse dentro de diferentes operaciones.

Utilizamos slices para mantener las colecciones de títulos y usuarios. Los maps complementan estas estructuras al facilitar la detección de identificadores duplicados y la comprobación de referencias.

Elegimos JSON porque el alcance actual corresponde a una aplicación académica de consola. Una base de datos sería una alternativa para una etapa posterior, especialmente si se requiere acceso simultáneo de varios usuarios.

## Aplicación de los conocimientos de la Unidad 3

El encapsulamiento permite controlar la modificación de los atributos de las entidades. Los getters permiten consultar sus valores y los setters validan los nuevos datos antes de modificar el estado.

Durante las pruebas intentamos cambiar la duración de una película de 169 a -50 minutos. El sistema rechazó el dato y conservó la duración original. Este comportamiento aplica el principio revisado en clase de validar primero y modificar después.

El manejo de errores permite informar al usuario cuando una operación no cumple las reglas establecidas, sin finalizar inesperadamente el programa.

La interfaz Repositorio permite separar las operaciones del sistema de la implementación concreta del almacenamiento. Esto facilita las pruebas y permite considerar otros mecanismos de persistencia en el futuro.

## Evidencias de funcionamiento

Las siguientes pruebas fueron realizadas desde Visual Studio Code durante el desarrollo del segundo autónomo.

| Prueba | Resultado obtenido |
| --- | --- |
| Registrar una película | Registro exitoso. |
| Consultar el catálogo | Visualización correcta. |
| Ingresar una duración negativa | Dato rechazado. |
| Consultar después de una edición inválida | Duración original conservada. |
| Registrar un identificador duplicado | Registro rechazado. |
| Registrar un usuario | Registro exitoso. |
| Agregar un favorito | Operación exitosa. |
| Agregar un favorito duplicado | Operación rechazada. |
| Eliminar un favorito | Eliminación confirmada. |
| Reiniciar el programa | Información recuperada correctamente. |

También se ejecutaron los comandos `go test ./...` y `go vet ./...`. Las pruebas automatizadas finalizaron correctamente y el análisis estático no reportó observaciones.

## Logros alcanzados

- Integración de los conceptos de programación funcional y orientada a objetos.
- Control de modificaciones mediante encapsulamiento y validaciones.
- Prevención de registros duplicados.
- Conservación de información mediante almacenamiento JSON.
- Separación de responsabilidades mediante paquetes e interfaces.
- Comprobación del funcionamiento mediante pruebas manuales y automatizadas.

## Reflexión final

Durante el desarrollo comprendimos que un sistema no debe limitarse a ejecutar correctamente sus funciones. También debe responder adecuadamente ante datos incorrectos y evitar modificaciones que puedan afectar la integridad de la información.

Consideramos que la principal mejora de StreamUIDE fue incorporar mecanismos de validación y control de errores sobre las funcionalidades existentes. Priorizamos estos aspectos antes de ampliar el alcance del proyecto, debido a que una estructura organizada y confiable facilita su mantenimiento y evolución.

Aunque todavía existen limitaciones propias de una aplicación local, el avance obtenido constituye una base para continuar con la siguiente etapa del proyecto.
