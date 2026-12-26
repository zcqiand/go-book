# Go de lo básico a la práctica - Listados de código

[English](README.md) | [日本語](README.ja.md) | [简体中文](README.zh-CN.md) | [繁體中文](README.zh-TW.md) | [Deutsch](README.de.md) | Español

## Sobre este libro

Usted conoce la sintaxis, pero aún no logra construir un proyecto: un muro con el que muchos estudiantes de Go chocan en el mismo punto. Este libro se articula en torno a una fórmula central: **Capacidad de entrega en Go = base del lenguaje + capacidad de ingeniería**. Tomando dos proyectos reales de Go en funcionamiento y de nivel empresarial como proyectos anfitriones, recorre cinco volúmenes y 38 capítulos por toda la ruta de producción: estructura del proyecto, modelado de tipos, desarrollo contract-first, autenticación y multitenencia, migraciones SQL, puertas de calidad en CI, pruebas de carga y ajuste de rendimiento, y endurecimiento de seguridad.

Este libro está escrito para desarrolladores con base en cualquier lenguaje de backend que quieran aprender Go a través de proyectos reales: desde principiantes atascados en «terminé un tutorial de sintaxis pero sigo sin poder construir nada», hasta ingenieros de backend en activo que necesitan llevar servicios Go hasta el lanzamiento. No se requiere experiencia previa en Go: el libro parte de la base de ingeniería. No es una referencia rápida de sintaxis; lo que enseña es el pipeline de ingeniería y los métodos de decisión. Los lectores sin conocimientos de programación deberían completar antes un curso introductorio en cualquier lenguaje.

Tras trabajar el libro, tendrá en disco una plantilla moderna de ingeniería Go: un servicio HTTP construido desde cero con generación de código contract-first, un par de tokens HS256 escrito a mano sobre la biblioteca estándar, una corrección real de la consulta N+1 del árbol de menús de roles, ambos proyectos llevados por contenedorización, puertas de calidad en CI y ajuste de pruebas de carga hasta producción, y por último una integración real de SSO (inicio de sesión único) entre los dos sistemas.

## Características del libro

- **Dos repositorios reales de producción empresarial recorren todo el libro.** El repositorio del sistema de gestión (estilo de procesos de negocio) y el repositorio de la plataforma de identidad (estilo de base de plataforma) se mantienen deliberadamente en dos formas distintas; los entregables de cada capítulo aterrizan en un repositorio ejecutable que puede clonar, ejecutar y rastrear hasta un tag congelado.
- **Go moderno, explicado de frente.** Los temas que los libros antiguos omiten —las directivas `modules tool` de Go 1.26, los genéricos, las mejoras de enrutamiento de 1.22— se explican cada uno con claridad.
- **Convenciones reales de ingeniería, enseñadas tal cual.** Convenciones como «nada de bibliotecas JWT de terceros, HS256 escrito a mano sobre la biblioteca estándar» se entregan junto con su justificación y sus compromisos.
- **Todo el pipeline de producción, hasta el final.** Cuatro niveles de puertas de calidad interceptan commits defectuosos; las instantáneas de contratos OpenAPI y la detección de cambios rupturistas entran en el pipeline; tres cacerías de cuellos de botella con gráficos de llama de pprof, simulacros de inyección de fallos y gobierno de circuit breakers incluyen registros completos.
- **Cada capítulo tiene un entregable concreto.** Nada de catálogos del tipo «este capítulo presenta el concepto X»; el libro incluye las mediciones prácticas del autor (tiempos de la cadena de herramientas, la curva de factor de coste frente a latencia de bcrypt, comparativas de pruebas de carga antes y después y otros registros de experimentos).
- **Los capítulos de «hito de evolución» se corresponden con decisiones reales de expansión.** Caché, colas de mensajes, WebSocket y búsqueda de texto completo empiezan cada uno con «por qué introducirlo solo ahora» y luego pasan a «cómo introducirlo».

## Repositorios de ejemplo

Este repositorio contiene extractos de código capítulo a capítulo, no proyectos completos. Para los sistemas ejecutables al completo, use los dos repositorios de ejemplo siguientes; los entregables del libro están anclados a tags congelados.

- lab-management-system-go (sistema de gestión de laboratorio de ingeniería de la construcción; Proyecto 1, sistema de gestión, estilo de procesos de negocio, v0.2.6-20261210): cubre la base de ingeniería, el desarrollo contract-first, las comparativas de autenticación y los escenarios de búsqueda de texto completo — https://github.com/zcqiand/lab-management-system-go
- saas-identity-platform-go (plataforma de identidad SaaS multiinquilino y multiaplicación; Proyecto 2, plataforma de identidad, estilo de base de plataforma, v0.2.6-20261215): cubre el modelado de inquilinos, el JWT escrito a mano, la puesta en producción de la capa de datos y el gobierno de tokens SSO — https://github.com/zcqiand/saas-identity-platform-go

## Sobre los listados de código

Todos los listados de código del libro están reunidos en este directorio y se corresponden con los bloques de título «代码清单 N-M» (Listado N-M) del manuscrito.

### Entorno de ejecución

```bash
- Lenguaje y cadena de herramientas: Go 1.26 (la versión fijada en el go.mod de ambos repositorios); las dependencias de herramientas se fijan mediante la directiva `tool` de modules y se invocan como `go tool oapi-codegen`; la base de datos de verificación por capítulo es un PostgreSQL local.
- Dependencias principales: oapi-codegen v2.8.1 (generación de código contract-first, std-http-server + models), GORM v1.31.2 con postgres driver v1.6.3; las puertas de calidad en CI usan staticcheck 2026.2.2 y golangci-lint 2.16.0.
- Forma de despliegue: binarios estáticos de Go; la contenedorización y el adelgazamiento de imágenes se tratan de frente en el volumen 4.
- Primera ejecución: lab/ch001/toolchain-baseline/baseline en este repositorio es una copia completa del checkout del repositorio del sistema de gestión en su tag congelado. Entre en ese directorio y ejecute en orden go build ./..., go vet ./... y go test ./... para completar la primera ejecución del trío de la cadena de herramientas.
```

### Estructura de directorios

```
src/
├── 代码清单1-* … 代码清单37-*   # Capítulos 1-37, 137 archivos de listado en total (denominados «代码清单N-M_ Descripción.Extensión», es decir, ListingN-M_description.ext)
└── extracted_code_manifest.json   # Índice de todos los listados (title/lang/chapter_file/line/extracted_file/source)
```
