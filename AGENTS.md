# AGENTS.md — Arquitectura, Reglas de Ingeniería y Flujo de Trabajo

Este documento define las reglas estrictas de diseño, arquitectura y calidad de código para este repositorio. Todo código generado o modificado (por humanos o agentes de IA) debe respetar estas restricciones sin excepción.

---

## 1. Visión del Sistema y Stack Tecnológico

Plataforma EdTech con procesamiento concurrente de contenido de clases, búsqueda semántica (RAG) y tutoría asistida por IA con streaming en tiempo real.

* **Backend:** Go (Clean Architecture + Arquitectura Hexagonal).
* **Base de Datos Principal:** PostgreSQL con extensión `pgvector` para almacenamiento relacional y búsqueda vectorial.
* **Caché y Rate Limiting:** Redis (caché de respuestas frecuentes para optimización de tokens y control de cuotas por usuario).
* **Frontend:** React + TypeScript (arquitectura modular basada en features, consumo de Server-Sent Events para streaming).
* **Infraestructura:** Docker & Docker Compose.

---

## 2. Reglas Estrictas de Arquitectura Backend (Go)

El backend sigue una separación estricta por capas dentro de `internal/`. **La regla de dependencia apunta siempre hacia adentro.**

### Estructura de Directorios
```text
cmd/api/                     -> Composition Root (inyección de dependencias, arranque y graceful shutdown).
internal/
├── core/
│   ├── domain/              -> Entidades puras, Value Objects y errores de negocio. CERO imports externos.
│   └── application/
│       ├── ports/           -> Contratos (interfaces) de entrada y salida.
│       └── usecases/        -> Lógica de aplicación y orquestación. Solo importa domain y ports.
├── infrastructure/
│   ├── postgres/            -> Implementación de repositorios SQL/pgvector y modelos de persistencia.
│   ├── redis/               -> Cliente de caché y rate limiter.
│   └── llm/                 -> Adaptadores hacia APIs de embeddings y generación de texto.
└── presentation/
    └── http/                -> Handlers HTTP, routers, middlewares y DTOs (con tags JSON/validación).
```

### Restricciones No Negociables
1. **Aislamiento del Dominio (`internal/core/domain`):** Prohibido importar paquetes de `infrastructure`, `presentation`, drivers SQL, clientes HTTP o librerías de serialización (`encoding/json`).
2. **Separación de Modelos y DTOs:**
   * Los tags `json:"..."` y `validate:"..."` pertenecen exclusivamente a `presentation/http/dtos`.
   * Los tags `db:"..."` pertenecen exclusivamente a `infrastructure/postgres/models`.
   * Los repositorios son responsables de mapear entre modelos de BD y entidades de dominio.
3. **Inversión de Dependencias:** Los casos de uso (`usecases`) nunca instancian repositorios ni clientes externos; reciben interfaces definidas en `ports` a través de sus constructores (`New...UseCase`).
4. **Manejo de Errores:** No usar `panic` en flujo normal. Envolver errores con contexto (`fmt.Errorf("contexto: %w", err)`) y mapear errores de dominio a códigos HTTP únicamente en la capa `presentation`.

---

## 3. Reglas de Concurrencia y Rendimiento en Go

1. **Propagación de Contexto:** Toda operación de I/O (Postgres, Redis, llamadas a LLM) debe recibir `ctx context.Context` como primer parámetro y respetar su cancelación (`<-ctx.Done()`).
2. **Concurrencia Acotada:** Al procesar fragmentos de transcripciones (*chunks*) para generar *embeddings*, está prohibido lanzar goroutines ilimitadas. Usar un **Worker Pool** controlado o `errgroup` con límite de concurrencia (`SetLimit`) y manejo explícito de errores.
3. **Optimización de Tokens (Caché Semántica / Hash):** Antes de invocar al LLM para responder una pregunta sobre una lección, consultar Redis usando el hash normalizado de `(lesson_id + pregunta)`. Si existe hit, retornar desde caché evitando consumo innecesario de API.

---

## 4. Reglas de Frontend (TypeScript + React)

1. **Tipado Estricto:** Prohibido el uso de `any`. Todas las respuestas de API y eventos de streaming deben tener interfaces explícitas.
2. **Separación de Responsabilidades:**
   * Los componentes de UI (`components/`) deben ser declarativos y no contener lógica directa de `fetch` o manejo de streams.
   * La comunicación HTTP y el manejo de `EventSource` / `ReadableStream` deben encapsularse en hooks personalizados (`hooks/`) o servicios (`services/`).
3. **Estados Explícitos:** Toda vista asíncrona debe manejar explícitamente los estados: `idle`, `loading` / `streaming`, `success` y `error`.

---

## 5. Estándares de Testing y Calidad ("No Vibecoding")

Ninguna funcionalidad se considera terminada sin verificación automatizada:

1. **Tests Unitarios de Casos de Uso:** Todo archivo en `internal/core/application/usecases/` debe contar con su correspondiente `*_test.go` usando *mocks* de los puertos (`ports`), ejecutándose sin necesidad de levantar Postgres ni Redis.
2. **Tests de Concurrencia:** Ejecutar siempre `go test -race ./...` para garantizar ausencia de *data races* en los Worker Pools y cachés en memoria.
3. **Cero Código Muerto:** No dejar variables sin usar, comentarios de código antiguo ni dependencias sin limpiar (`go mod tidy`).

---

## 6. Protocolo de Trabajo para Agentes de IA

Antes de escribir código para una nueva tarea, el agente debe seguir este orden:

1. **Planificar primero:** Listar qué archivos se crearán o modificarán por capa (`domain` -> `ports` -> `usecases` -> `infrastructure` -> `presentation`).
2. **Validar contratos:** Definir o revisar las interfaces en `ports/` antes de implementar la lógica de infraestructura.
3. **Implementar de adentro hacia afuera:** Escribir primero la lógica pura y sus tests unitarios, luego los adaptadores externos y finalmente conectar todo en `cmd/api/main.go`.
4. **Verificar:** Ejecutar `go vet ./...` y `go test -race ./...` antes de dar la tarea por finalizada.
