# PRD — compile-kit

**Versión:** 0.2-draft  
**Fecha:** Marzo 2026  
**Estado:** En revisión  
**Autores:** Equipo de Ingeniería  
**Implementación:** Go

---

## Tabla de Contenidos

1. [Resumen Ejecutivo](#1-resumen-ejecutivo)
2. [Objetivos](#2-objetivos)
3. [Usuarios Objetivo](#3-usuarios-objetivo)
4. [Funcionalidades Core](#4-funcionalidades-core)
5. [Arquitectura de Configuración](#5-arquitectura-de-configuración)
6. [CLI Interface](#6-cli-interface)
7. [UX / Terminal Experience](#7-ux--terminal-experience)
8. [Requisitos No Funcionales](#8-requisitos-no-funcionales)
9. [Restricciones y Decisiones de Diseño](#9-restricciones-y-decisiones-de-diseño)
10. [Directorio examples/](#10-directorio-examples)
11. [Roadmap](#11-roadmap)
12. [Riesgos](#12-riesgos)

---

## 1. Resumen Ejecutivo

### ¿Qué es compile-kit?

**compile-kit** es una herramienta CLI de automatización de builds que permite compilar proyectos de múltiples tecnologías —Gradle, Angular, Go, Node.js, Docker y más— a partir de una única configuración declarativa. Funciona como una capa de orquestación sobre las herramientas de compilación existentes, normalizando su interfaz y automatizando el proceso completo desde la compilación hasta el push a registries.

### Problema que resuelve

En equipos de ingeniería con múltiples proyectos y tecnologías coexistiendo en el mismo repositorio o workspace, la gestión de builds se fragmenta:

- Cada tecnología tiene su propio CLI, flags y convenciones (`./gradlew build`, `ng build --configuration production`, `go build -ldflags "..."`)
- Los pipelines de CI/CD acumulan scripts ad-hoc que son difíciles de mantener y replicar localmente
- El push a registries (Docker Hub, npm, Maven) requiere configuración manual repetitiva por proyecto
- No hay una fuente única de verdad para las configuraciones de build de un workspace
- El onboarding de nuevos desarrolladores demanda tiempo para entender cómo compilar cada parte del sistema

### Tecnología de Implementación

**compile-kit está implementado en Go.** Esta decisión no es arbitraria:

- **Binary único sin runtime:** se distribuye como un ejecutable estático. Sin Node.js, JVM, ni Python requerido.
- **Cross-compilation nativa:** `GOOS=linux GOARCH=arm64 go build` genera un binario para cualquier plataforma desde cualquier máquina.
- **Startup time < 200ms:** Go tiene startup instantáneo, crítico para un CLI que se invoca en cada step de CI.
- **Concurrencia estructurada:** goroutines y channels para builds paralelos sin la complejidad de threads nativos.

**Stack de librerías:**

| Librería | Rol |
|----------|-----|
| [`cobra`](https://github.com/spf13/cobra) | Framework CLI (comandos, flags, subcomandos) |
| [`bubbletea`](https://github.com/charmbracelet/bubbletea) | TUI y animaciones de terminal (spinners, progress bars) |
| [`viper`](https://github.com/spf13/viper) | Gestión de configuración (YAML, env vars, defaults, jerarquía) |
| [`lipgloss`](https://github.com/charmbracelet/lipgloss) | Estilos y colores en terminal (tablas, headers, estados) |

---

### Propuesta de valor

compile-kit unifica el ciclo de vida del build bajo un único archivo de configuración y una interfaz CLI consistente:

```
# En vez de esto:
./gradlew clean assembleRelease -Pflavor=production
ng build --configuration production --output-hashing all
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.version=1.2.0" -o ./dist/api ./cmd/api

# Con compile-kit:
compile-kit build --all
```

---

## 2. Objetivos

### 2.1 Objetivos de Negocio

| # | Objetivo | Métrica de Éxito |
|---|----------|-----------------|
| B1 | Reducir el tiempo de onboarding de builds para nuevos desarrolladores | De ~2hs a <15min para entender y ejecutar todos los builds del workspace |
| B2 | Eliminar scripts de build ad-hoc en pipelines de CI/CD | 100% de proyectos usando compile-kit en CI dentro de los primeros 3 meses post-adopción |
| B3 | Estandarizar el proceso de release y push a registries | Cero releases manuales sin pasar por compile-kit push |
| B4 | Reducir errores humanos en el proceso de compilación | Reducción >70% en errores de build por configuración incorrecta |

### 2.2 Objetivos Técnicos

| # | Objetivo | Métrica de Éxito |
|---|----------|-----------------|
| T1 | Soportar al menos 5 tecnologías de compilación en v1.0 | Gradle, Angular, Go, Node.js, Docker funcionando al 100% |
| T2 | Overhead mínimo sobre las herramientas nativas | <500ms de overhead de compile-kit sobre el tiempo total de build |
| T3 | Arquitectura extensible para nuevos compiladores | Nuevo compilador integrable en <2hs de trabajo siguiendo el adapter pattern |
| T4 | Compatibilidad multiplataforma | Linux, macOS y Windows (via WSL2) sin cambios de configuración |
| T5 | Manejo seguro de credenciales | Cero credenciales en logs, variables de entorno inyectadas en runtime |

### 2.3 KPIs

```
KPI-01: Time-to-first-build         → <5min desde instalación hasta primer build exitoso
KPI-02: Build success rate          → >98% en pipelines de CI con configuración válida
KPI-03: Configuración lines-of-code → Reducción >50% vs scripts shell equivalentes
KPI-04: Adopción                    → >80% de proyectos activos migrando en 6 meses
KPI-05: Overhead P99                → <500ms adicionales sobre build nativo
```

---

## 3. Usuarios Objetivo

### 3.1 Perfiles de Usuario

#### Perfil 1: Developer Full-Stack / Backend

**Descripción:** Desarrollador que trabaja en uno o más proyectos dentro de un monorepo o workspace. Necesita compilar y testear localmente de forma rápida.

**Pain points actuales:**
- Tiene que recordar o buscar el comando exacto de build para cada tecnología
- Los flags cambian entre ambientes (dev, staging, prod)
- Pierde tiempo configurando credenciales para hacer push a registries

**Qué espera de compile-kit:**
- Un único comando para compilar cualquier proyecto
- Configuración de ambientes clara y centralizada
- No tener que tocar Docker ni npm registry manualmente

---

#### Perfil 2: DevOps / Platform Engineer

**Descripción:** Responsable de los pipelines de CI/CD, infraestructura de build y releases. Gestiona múltiples proyectos y tecnologías.

**Pain points actuales:**
- Mantiene scripts Bash/Makefile diferentes por cada proyecto
- Los builds locales y en CI difieren ("funciona en mi máquina")
- Gestión manual de credenciales de registry en el pipeline

**Qué espera de compile-kit:**
- Un tool que funcione igual en local y en CI
- Configuración declarativa versionada en el repositorio
- Integración nativa con variables de entorno de CI (GitHub Actions, GitLab CI, etc.)
- Modo dry-run para validar configuración antes de ejecutar

---

#### Perfil 3: Pipeline de CI/CD (usuario no-humano)

**Descripción:** Automatización que ejecuta compile-kit como step de un pipeline.

**Requisitos:**
- Output estructurado en JSON para parsing
- Exit codes semánticos (0 = éxito, 1 = error de build, 2 = error de configuración)
- Sin prompts interactivos (modo non-interactive)
- Soporte a variables de entorno para inyección de secretos

---

### 3.2 Casos de Uso por Perfil

| Caso de Uso | Developer | DevOps | CI/CD |
|-------------|-----------|--------|-------|
| Build local de un proyecto específico | Principal | Eventual | Raro |
| Build de todos los proyectos del workspace | Eventual | Principal | Principal |
| Build con ambiente específico (prod/staging) | Frecuente | Frecuente | Principal |
| Push a Docker registry | Raro | Principal | Principal |
| Push a npm registry | Raro | Principal | Principal |
| Dry-run de configuración | Frecuente | Frecuente | Frecuente |
| Build con output JSON para CI | No | Principal | Principal |
| Agregar nuevo compilador/adapter | No | Eventual | No |

---

## 4. Funcionalidades Core

### 4.1 Gestión de Configuración

#### Formato del Archivo de Configuración

compile-kit usa **YAML** como formato principal por legibilidad y soporte nativo en la mayoría de las herramientas de CI/CD. El archivo se llama `compile-kit.yml` y vive en la raíz del workspace.

**Jerarquía de resolución de configuración:**

```
1. Flags de CLI (mayor prioridad)
2. Variables de entorno (CK_*)
3. compile-kit.yml del proyecto
4. compile-kit.yml del workspace (raíz)
5. Defaults del sistema (menor prioridad)
```

#### Propiedades Configurables por Proyecto

| Propiedad | Tipo | Descripción |
|-----------|------|-------------|
| `name` | string | Identificador único del proyecto |
| `type` | enum | Tipo de compilador (gradle, angular, go, node, docker) |
| `path` | string | Path relativo al directorio del proyecto |
| `environment` | string | Ambiente target (dev, staging, production) |
| `version` | string | Versión del artefacto (soporta `${GIT_TAG}`, `${GIT_SHA}`) |
| `output` | string | Directorio de salida del artefacto |
| `hooks.pre` | []string | Comandos a ejecutar antes del build |
| `hooks.post` | []string | Comandos a ejecutar después del build |
| `registry` | object | Configuración de push a registry (ver 4.3) |
| `parallel` | bool | Permite ejecución paralela con otros proyectos |

#### Soporte Multi-Proyecto / Workspace

compile-kit soporta dos modos:

**Modo single-project:** El `compile-kit.yml` describe un único proyecto. Útil para repos independientes.

**Modo workspace:** El `compile-kit.yml` en la raíz lista múltiples proyectos. Cada proyecto puede tener su propio `compile-kit.yml` local que hereda y sobreescribe la configuración del workspace.

```
workspace/
├── compile-kit.yml          ← configuración global del workspace
├── services/
│   ├── api/
│   │   ├── compile-kit.yml  ← sobreescribe config del workspace para este proyecto
│   │   └── ...
│   └── worker/
│       └── ...
├── frontend/
│   └── ...
└── mobile/
    └── ...
```

#### Variables de Entorno y Secretos

Las variables sensibles (credenciales de registry, signing keys, etc.) NUNCA se escriben en `compile-kit.yml`. Se referencian con la sintaxis `${VAR_NAME}`:

```yaml
registry:
  username: "${DOCKER_USERNAME}"
  password: "${DOCKER_PASSWORD}"
```

compile-kit también soporta archivos `.env` locales (ignorados por git) para desarrollo local:

```
# .env (no commitear)
DOCKER_USERNAME=miusuario
DOCKER_PASSWORD=supersecret
```

**Regla de oro:** Si una variable no está definida en el entorno al momento de ejecutar, compile-kit falla con error descriptivo antes de iniciar cualquier build.

---

### 4.2 Compiladores Soportados

#### Compilador: Gradle (Java / Kotlin / Android)

**Responsabilidad:** Ejecutar tasks de Gradle con soporte a flavors, variantes de build, configuración de signing y publicación de imágenes Docker via Jib.

| Propiedad | Tipo | Descripción |
|-----------|------|-------------|
| `gradle.task` | string | Task principal (ej: `assembleRelease`, `build`, `bootJar`) |
| `gradle.build_tool` | enum | Herramienta de build Docker: `docker` (default) o `jib` |
| `gradle.wrapper` | bool | Usar `./gradlew` en vez de `gradle` del sistema (default: true) |
| `gradle.flavor` | string | Product flavor de Android |
| `gradle.buildType` | string | Build type (debug, release) |
| `gradle.properties` | map | `-P` properties adicionales |
| `gradle.jvmArgs` | []string | JVM args para el proceso de Gradle |
| `gradle.daemon` | bool | Usar Gradle daemon (default: true en local, false en CI) |

**Detección de CI:** Si `CI=true` está en el entorno, `gradle.daemon` se fuerza a `false` automáticamente.

##### Gradle + Jib (sin Docker daemon)

[Jib](https://github.com/GoogleContainerTools/jib) es un plugin de Gradle que construye y hace push de imágenes OCI/Docker **directamente desde el proceso de Gradle, sin necesidad de Docker daemon**. Esto es especialmente valioso en entornos de CI donde instalar y configurar Docker puede ser costoso o imposible.

Cuando `gradle.build_tool: jib` está configurado, compile-kit delega el build y push al propio Gradle:

- Para push directo al registry: ejecuta `./gradlew jib`
- Para build local (requiere Docker): ejecuta `./gradlew jibDockerBuild`

**Ventajas de Jib:**
- No requiere Docker instalado en el agente de CI
- Builds de imágenes reproducibles y layer-optimizadas
- Integración nativa con el ciclo de vida de Gradle

**Requisito:** El `build.gradle` (o `build.gradle.kts`) debe tener el plugin Jib configurado. compile-kit no lo configura automáticamente.

**Ejemplo de configuración con Jib:**
```yaml
- name: api-service
  type: gradle
  path: ./services/api
  gradle:
    task: jib            # o jibDockerBuild para build local
    build_tool: jib
    wrapper: true
    daemon: false
  registries:
    prod:
      url: registry.prod.example.com
```

**Ejemplo de configuración estándar:**
```yaml
- name: android-app
  type: gradle
  path: ./mobile
  gradle:
    task: assembleRelease
    flavor: production
    buildType: release
    properties:
      storeFile: "${KEYSTORE_PATH}"
      storePassword: "${KEYSTORE_PASSWORD}"
      keyAlias: "${KEY_ALIAS}"
      keyPassword: "${KEY_PASSWORD}"
```

---

#### Compilador: Angular

**Responsabilidad:** Ejecutar `ng build` con soporte a configuraciones de environment, optimization flags y output hashing.

| Propiedad | Tipo | Descripción |
|-----------|------|-------------|
| `angular.configuration` | string | Nombre de la configuración de angular.json (ej: production) |
| `angular.outputPath` | string | Override del outputPath de angular.json |
| `angular.stats` | bool | Generar bundle stats (webpack-bundle-analyzer) |
| `angular.sourceMap` | bool | Generar source maps |
| `angular.optimization` | bool | Override de optimization |
| `angular.budgets` | bool | Respetar budget limits del angular.json (default: true) |
| `angular.baseHref` | string | Base href para deploy en subdirectorios |

**Notas de implementación:**
- compile-kit detecta automáticamente si el proyecto usa `npm`, `pnpm` o `yarn` para invocar `ng build` via `npx`/`pnpx`
- Los errores de budget se tratan como build failure (exit code 1)

**Ejemplo de configuración:**
```yaml
- name: frontend-web
  type: angular
  path: ./frontend
  angular:
    configuration: production
    outputPath: ./dist/frontend
    stats: false
    baseHref: "/"
```

---

#### Compilador: Go

**Responsabilidad:** Compilar binarios Go con soporte a cross-compilation, ldflags y múltiples targets.

| Propiedad | Tipo | Descripción |
|-----------|------|-------------|
| `go.main` | string | Path al package main (ej: `./cmd/api`) |
| `go.output` | string | Path del binario de salida |
| `go.os` | []string | Lista de GOOS targets (linux, darwin, windows) |
| `go.arch` | []string | Lista de GOARCH targets (amd64, arm64) |
| `go.ldflags` | []string | Flags del linker |
| `go.tags` | []string | Build tags |
| `go.cgo` | bool | Habilitar CGO (default: false) |
| `go.trimpath` | bool | Usar -trimpath para builds reproducibles (default: true) |

**Cross-compilation:** Si se especifican múltiples `os` y `arch`, compile-kit genera el producto cartesiano de combinaciones y compila todas en paralelo (si `parallel: true`).

**Ejemplo de configuración:**
```yaml
- name: api-server
  type: go
  path: ./services/api
  go:
    main: ./cmd/api
    output: ./dist/api
    os: [linux, darwin]
    arch: [amd64, arm64]
    ldflags:
      - "-X main.version=${GIT_TAG}"
      - "-X main.buildDate=${BUILD_DATE}"
      - "-X main.commit=${GIT_SHA}"
    tags: [production]
    trimpath: true
```

---

#### Compilador: Node.js / npm / pnpm

**Responsabilidad:** Ejecutar scripts de `package.json` con soporte a workspaces y gestores de paquetes alternativos.

| Propiedad | Tipo | Descripción |
|-----------|------|-------------|
| `node.script` | string | Script de package.json a ejecutar (ej: `build`, `build:prod`) |
| `node.packageManager` | enum | npm, pnpm, yarn (auto-detectado si no se especifica) |
| `node.workspace` | string | Nombre del workspace en monorepos |
| `node.installFirst` | bool | Ejecutar install antes del build (default: true si no hay node_modules) |
| `node.env` | map | Variables de entorno adicionales para el proceso node |

**Auto-detección de package manager:**
1. Si existe `pnpm-lock.yaml` → usa `pnpm`
2. Si existe `yarn.lock` → usa `yarn`
3. Si existe `package-lock.json` → usa `npm`
4. Default: `npm`

**Ejemplo de configuración:**
```yaml
- name: admin-dashboard
  type: node
  path: ./apps/admin
  node:
    script: build:production
    packageManager: pnpm
    env:
      NODE_ENV: production
      API_URL: "${API_BASE_URL}"
```

---

#### Compilador: Docker

**Responsabilidad:** Construir imágenes Docker con soporte a multi-stage builds, build args y múltiples Dockerfiles.

| Propiedad | Tipo | Descripción |
|-----------|------|-------------|
| `docker.dockerfile` | string | Path al Dockerfile (default: `./Dockerfile`) |
| `docker.context` | string | Build context (default: directorio del proyecto) |
| `docker.target` | string | Stage target para multi-stage builds |
| `docker.buildArgs` | map | --build-arg arguments |
| `docker.platform` | []string | Plataformas target (linux/amd64, linux/arm64) |
| `docker.tags` | []string | Tags adicionales (además del tag principal) |
| `docker.noCache` | bool | Deshabilitar cache de capas (default: false) |
| `docker.squash` | bool | Squash de capas (requiere experimental en Docker daemon) |

**Ejemplo de configuración:**
```yaml
- name: api-docker
  type: docker
  path: ./services/api
  docker:
    dockerfile: ./Dockerfile.production
    target: runtime
    platform: [linux/amd64, linux/arm64]
    buildArgs:
      GO_VERSION: "1.22"
      APP_VERSION: "${GIT_TAG}"
    tags:
      - "latest"
      - "${GIT_SHA}"
```

---

#### Arquitectura Extensible: Plugin / Adapter Pattern

compile-kit implementa el **Adapter Pattern** para los compiladores. Cada compilador es un adapter que implementa la interfaz `Compiler`:

```
┌─────────────────────────────────────────────────┐
│                  compile-kit core               │
│                                                 │
│  ┌──────────────────────────────────────────┐  │
│  │           Compiler Interface             │  │
│  │                                          │  │
│  │  + Validate(config) error                │  │
│  │  + Build(ctx, config) BuildResult        │  │
│  │  + Name() string                         │  │
│  │  + SupportedConfig() ConfigSchema        │  │
│  └──────────────────────────────────────────┘  │
│           ↑         ↑        ↑       ↑          │
│        Gradle    Angular    Go     Node          │
│       Adapter    Adapter  Adapter Adapter        │
└─────────────────────────────────────────────────┘
```

Para agregar un nuevo compilador (ej: Rust, Maven, Swift):

1. Crear un archivo `compiler/rust/rust.go` (o el lenguaje de implementación)
2. Implementar la interfaz `Compiler`
3. Registrar el adapter en el registry central
4. Agregar las propiedades de configuración al schema YAML

**Tiempo estimado para un nuevo adapter:** 2-4 horas para un compilador simple.

---

### 4.3 Registry Push (opcional)

El push a registries es **opt-in** y se configura por proyecto. Si no se configura `registries`, compile-kit solo compila localmente.

#### Docker Registry — Múltiples Registries por Ambiente

Los registries Docker se definen como un **mapa por ambiente**. El ambiente se selecciona en tiempo de ejecución con `--env`:

```bash
compile-kit build --env dev    # usa registries.dev
compile-kit build --env prod   # usa registries.prod
```

**Estructura de configuración:**
```yaml
registries:
  dev:
    url: registry.dev.example.com
    credentials:
      username_env: DOCKER_USER_DEV   # opcional
      password_env: DOCKER_PASS_DEV   # opcional
  staging:
    url: registry.staging.example.com
    credentials:
      username_env: DOCKER_USER_STAGING
      password_env: DOCKER_PASS_STAGING
  prod:
    url: registry.prod.example.com
    credentials:
      username_env: DOCKER_USER_PROD  # opcional
      password_env: DOCKER_PASS_PROD  # opcional
```

Soporta los registries más comunes:

| Registry | Formato de imagen | Auth method |
|----------|-------------------|-------------|
| Docker Hub | `usuario/repo:tag` | username/password o access token |
| GitHub Container Registry (GHCR) | `ghcr.io/org/repo:tag` | Personal access token |
| Amazon ECR | `123456789.dkr.ecr.us-east-1.amazonaws.com/repo:tag` | AWS credentials (env vars) |
| Google Container Registry (GCR) | `gcr.io/project/repo:tag` | Service account JSON |
| GitLab Registry | `registry.gitlab.com/group/project:tag` | CI_JOB_TOKEN o deploy token |

#### Detección Automática de Versión

`APP_VERSION` ya **no** es una variable de entorno hardcodeada. compile-kit detecta automáticamente la versión según el tipo de proyecto:

| Tipo de proyecto | Fuente de versión detectada |
|------------------|-----------------------------|
| **Gradle** | Campo `version` en `build.gradle` o `build.gradle.kts` |
| **Angular** | Campo `version` en `package.json` |
| **Go** | Constante `Version` en `version.go`, o `git describe --tags` |
| **Node.js / npm** | Campo `version` en `package.json` |

El usuario puede sobrescribir la versión detectada con el campo opcional `version_override` en el YAML:

```yaml
- name: api-server
  type: go
  path: ./services/api
  version_override: "2.0.0-beta"  # sobreescribe la detección automática
```

Si no hay versión detectable y no se configura `version_override`, compile-kit usa `0.0.0-dev` como fallback y emite un warning.

#### Estrategia de Tagging por Ambiente

compile-kit genera automáticamente los tags Docker según el ambiente de build:

```
┌─────────────────────────────────────────────────────────────┐
│                   Tagging Strategy                          │
├──────────────────┬──────────────────────────────────────────┤
│ Ambiente no-prod │ Genera: {tag}  y  {tag}-{shortcommit}    │
│ (dev, staging,   │ Ejemplo: latest, latest-a1b2c3d          │
│  feature, etc.)  │ El {tag} se configura con el campo `tag` │
│                  │ del ambiente (default: "latest")         │
├──────────────────┼──────────────────────────────────────────┤
│ Ambiente prod    │ Genera: {version}  y  {version}-{sc}     │
│                  │ Ejemplo: 1.2.3, 1.2.3-a1b2c3d            │
│                  │ {version} = versión detectada o override  │
└──────────────────┴──────────────────────────────────────────┘
```

- `shortcommit` = primeros 7 caracteres del hash del commit actual (`git rev-parse --short HEAD`)
- Un ambiente se considera `prod` si su nombre es exactamente `prod` o `production`
- El campo `tag` en la configuración del ambiente permite personalizar el tag base para no-prod

**Ejemplo visual de tags generados:**

```
# Dev build del commit a1b2c3d con versión 1.2.3 detectada
compile-kit build --env dev   →  registry.dev.example.com/api:latest
                                 registry.dev.example.com/api:latest-a1b2c3d

compile-kit build --env prod  →  registry.prod.example.com/api:1.2.3
                                 registry.prod.example.com/api:1.2.3-a1b2c3d
```

#### Credenciales Docker Registry — Flujo de Autenticación

Las credenciales son **opcionales**. compile-kit sigue este flujo de decisión:

```
¿Hay username_env / password_env configurados?
          │
          ├── SÍ ──▶ compile-kit ejecuta `docker login <registry>`
          │          automáticamente con esas credenciales
          │
          └── NO ──▶ ¿Existe sesión activa en ~/.docker/config.json
                     para ese registry?
                              │
                              ├── SÍ ──▶ Usa la sesión existente.
                              │          Continúa el push normalmente.
                              │
                              └── NO ──▶ ERROR claro:
                                         "No credentials for registry.
                                          Either:
                                          1. Set username_env/password_env in compile-kit.yml
                                          2. Run: docker login <registry>"
                                         Exit code 4
```

**Reglas de seguridad para credenciales:**

1. Las credenciales NUNCA se escriben en texto plano en `compile-kit.yml`
2. compile-kit NUNCA loguea valores de variables marcadas como secretos
3. En modo `--verbose`, los valores de secretos se muestran como `[REDACTED]`
4. Las credenciales se pasan a los procesos hijos via variables de entorno (no como argumentos de CLI para evitar exposición en `ps aux`)

#### npm Registry

| Propiedad | Descripción |
|-----------|-------------|
| `registry.url` | URL del registry (default: https://registry.npmjs.org) |
| `registry.token` | npm auth token (`${NPM_TOKEN}`) |
| `registry.access` | public o restricted |
| `registry.tag` | dist-tag (latest, beta, next) |

#### Maven / Gradle Plugin Portal

| Propiedad | Descripción |
|-----------|-------------|
| `registry.type` | maven o gradle-plugin-portal |
| `registry.url` | URL del repositorio Maven |
| `registry.username` | Usuario de Nexus/Artifactory |
| `registry.password` | Password o token |
| `registry.signing.key` | GPG key ID para signing de artefactos |
| `registry.signing.password` | Password de la GPG key |

---

### 4.4 Pipeline de Ejecución

#### Flujo General

```
┌──────────────────────────────────────────────────────────────┐
│                   compile-kit run flow                       │
│                                                              │
│  ┌─────────┐    ┌──────────┐    ┌────────────────────────┐  │
│  │  Parse  │───▶│ Validate │───▶│    Resolve deps /      │  │
│  │  Config │    │  Config  │    │    Build order         │  │
│  └─────────┘    └──────────┘    └────────────────────────┘  │
│                                            │                 │
│                                            ▼                 │
│  ┌────────────────────────────────────────────────────────┐  │
│  │                 Por cada proyecto                      │  │
│  │                                                        │  │
│  │  ┌──────────┐  ┌───────────┐  ┌──────────────────┐    │  │
│  │  │ Pre-hooks│─▶│   Build   │─▶│   Post-hooks     │    │  │
│  │  └──────────┘  │  (native) │  └──────────────────┘    │  │
│  │                └───────────┘           │               │  │
│  │                      │                 ▼               │  │
│  │                  [si falla]    ┌──────────────────┐    │  │
│  │                      │        │  Registry Push   │    │  │
│  │                      ▼        │  (si configurado)│    │  │
│  │               ┌──────────┐    └──────────────────┘    │  │
│  │               │ Rollback │                             │  │
│  │               │ hooks    │                             │  │
│  │               └──────────┘                             │  │
│  └────────────────────────────────────────────────────────┘  │
│                                            │                 │
│                                            ▼                 │
│                                   ┌──────────────────┐       │
│                                   │ Build Report /   │       │
│                                   │ Summary          │       │
│                                   └──────────────────┘       │
└──────────────────────────────────────────────────────────────┘
```

#### Pre-hooks / Post-hooks

Los hooks son comandos shell arbitrarios que se ejecutan en el directorio del proyecto:

```yaml
hooks:
  pre:
    - "echo 'Iniciando build de ${PROJECT_NAME}'"
    - "./scripts/generate-version.sh"
    - "go generate ./..."
  post:
    - "echo 'Build completado: ${BUILD_OUTPUT}'"
    - "./scripts/notify-slack.sh"
  onError:
    - "./scripts/cleanup-artifacts.sh"
    - "./scripts/notify-failure.sh"
```

Variables disponibles en hooks:

| Variable | Descripción |
|----------|-------------|
| `${PROJECT_NAME}` | Nombre del proyecto compilado |
| `${PROJECT_PATH}` | Path absoluto al directorio del proyecto |
| `${BUILD_OUTPUT}` | Path al artefacto generado |
| `${BUILD_DURATION}` | Tiempo de compilación en segundos |
| `${GIT_SHA}` | SHA del commit actual |
| `${GIT_TAG}` | Tag de git actual (vacío si no hay tag) |
| `${GIT_BRANCH}` | Branch actual |

#### Ejecución Paralela vs Secuencial

Por defecto, compile-kit ejecuta los proyectos de forma **secuencial** en el orden en que están definidos en el `compile-kit.yml`.

Para habilitar ejecución paralela:

```yaml
# A nivel global
settings:
  parallel: true
  maxConcurrency: 4  # default: número de CPUs

# A nivel de proyecto (override)
projects:
  - name: api
    parallel: true   # puede correr en paralelo con otros
  - name: db-migrations
    parallel: false  # SIEMPRE secuencial (ej: migraciones)
```

**Reglas de dependencias:**

```yaml
projects:
  - name: shared-lib
    # sin dependencias, puede empezar primero

  - name: api-server
    dependsOn: [shared-lib]  # espera a que shared-lib termine

  - name: api-docker
    dependsOn: [api-server]  # espera a que api-server termine
```

#### Manejo de Errores y Rollback

**Modos de error:**

| Modo | Comportamiento |
|------|----------------|
| `failFast` (default) | Detiene toda la ejecución ante el primer error |
| `continueOnError` | Continúa con los proyectos restantes, reporta todos los errores al final |
| `ignoreErrors` | Loguea los errores pero retorna exit code 0 (útil para builds opcionales) |

**Rollback hooks:** Se ejecutan en orden inverso al de los post-hooks exitosos cuando falla un build posterior en la cadena.

#### Dry-run Mode

```bash
compile-kit build --dry-run
```

En modo dry-run:
- Se valida el archivo de configuración completo
- Se muestran los comandos que se ejecutarían (sin ejecutarlos)
- Se valida que los binarios requeridos estén disponibles (gradle, ng, go, docker, etc.)
- Se valida que las variables de entorno requeridas estén definidas
- Retorna exit code 0 si todo está OK, 2 si hay errores de configuración

---

### 4.5 Reporting & Logs

#### Niveles de Output

| Flag | Descripción |
|------|-------------|
| `--quiet` | Solo errores críticos |
| (default) | Progreso de builds y errores |
| `--verbose` | Detalle completo incluyendo output de herramientas nativas |
| `--debug` | Máximo detalle: comandos ejecutados, variables (secretos redactados) |

#### Output Estructurado

Con `--output json`, compile-kit emite un único JSON al final con el resumen completo:

```json
{
  "version": "0.2.1",
  "startedAt": "2026-03-17T14:30:00Z",
  "finishedAt": "2026-03-17T14:35:42Z",
  "totalDuration": 342.5,
  "status": "success",
  "projects": [
    {
      "name": "api-server",
      "status": "success",
      "duration": 45.2,
      "artifacts": [
        {
          "path": "./dist/api-linux-amd64",
          "size": 12582912,
          "checksum": "sha256:a3f8d2c..."
        }
      ],
      "registry": {
        "pushed": true,
        "image": "ghcr.io/org/api-server:v1.2.3",
        "digest": "sha256:d4e5f6..."
      }
    }
  ],
  "summary": {
    "total": 3,
    "success": 3,
    "failed": 0,
    "skipped": 0
  }
}
```

#### Build Artifacts Summary

Al finalizar una ejecución exitosa, compile-kit muestra un resumen en tabla:

```
┌─────────────────────────────────────────────────────────────────────┐
│                     compile-kit — Build Summary                     │
├──────────────────┬──────────┬──────────────┬──────────┬────────────┤
│ Project          │ Status   │ Duration     │ Artifact │ Registry   │
├──────────────────┼──────────┼──────────────┼──────────┼────────────┤
│ api-server       │ ✓ OK     │ 45.2s        │ 12.0 MB  │ pushed     │
│ frontend-web     │ ✓ OK     │ 120.8s       │ 3.2 MB   │ —          │
│ android-app      │ ✓ OK     │ 176.5s       │ 48.1 MB  │ —          │
├──────────────────┼──────────┼──────────────┼──────────┼────────────┤
│ TOTAL            │ 3/3 OK   │ 342.5s       │ 63.3 MB  │ 1 pushed   │
└──────────────────┴──────────┴──────────────┴──────────┴────────────┘
```

---

## 5. Arquitectura de Configuración

### Ejemplo Completo: compile-kit.yml

```yaml
# compile-kit.yml
# Versión del schema de configuración
version: "1"

# Configuración global del workspace
settings:
  parallel: true
  maxConcurrency: 4
  failFast: true
  outputFormat: text           # text | json
  cacheDir: ".compile-kit/cache"

# Variables globales reutilizables en todos los proyectos
vars:
  ORG_NAME: "mi-organizacion"
  # APP_VERSION ya NO se define aquí — compile-kit la detecta automáticamente
  # por tipo de proyecto (package.json, build.gradle, version.go, git tag)

# Registries Docker por ambiente (aplican a todos los proyectos salvo override)
registries:
  dev:
    url: registry.dev.example.com
    tag: latest                          # tag base para builds de dev
    credentials:
      username_env: DOCKER_USER_DEV      # opcional: si no está, usa sesión activa
      password_env: DOCKER_PASS_DEV
  staging:
    url: registry.staging.example.com
    tag: staging
    credentials:
      username_env: DOCKER_USER_STAGING
      password_env: DOCKER_PASS_STAGING
  prod:
    url: registry.prod.example.com
    # credentials omitidas: se asume docker login previo o sesión activa
    # la versión detectada del proyecto se usa como tag (ej: 1.2.3, 1.2.3-a1b2c3d)

# Proyectos del workspace
projects:

  # ─── Proyecto Gradle (Android App) ───────────────────────────────
  - name: android-app
    type: gradle
    path: ./mobile/android
    parallel: false  # Android build es resource-intensive, no paralelizar
    # version_override: "2.1.0"  # descomentá para sobreescribir la detección automática
    gradle:
      task: assembleRelease
      wrapper: true
      flavor: production
      buildType: release
      daemon: false  # deshabilitar en CI
      jvmArgs:
        - "-Xmx4g"
        - "-Dfile.encoding=UTF-8"
      properties:
        # versionName se inyecta automáticamente desde build.gradle
        versionCode: "${BUILD_NUMBER:-1}"
        storeFile: "${ANDROID_KEYSTORE_PATH}"
        storePassword: "${ANDROID_KEYSTORE_PASSWORD}"
        keyAlias: "${ANDROID_KEY_ALIAS}"
        keyPassword: "${ANDROID_KEY_PASSWORD}"
    output: ./mobile/android/app/build/outputs/apk/production/release/
    hooks:
      pre:
        - "echo 'Building Android app'"
      post:
        - "./scripts/upload-to-firebase.sh ${BUILD_OUTPUT}"

  # ─── Proyecto Gradle + Jib (Backend Service — sin Docker daemon) ──
  - name: backend-service
    type: gradle
    path: ./services/backend
    parallel: true
    gradle:
      build_tool: jib         # delega build y push a Jib (no requiere Docker)
      task: jib               # o jibDockerBuild para build local
      wrapper: true
      daemon: false
    # Jib lee la config del registry directamente desde build.gradle.kts
    # compile-kit solo orquesta la ejecución del task

  # ─── Proyecto Angular (Frontend Web) ─────────────────────────────
  - name: frontend-web
    type: angular
    path: ./frontend
    parallel: true
    # version detectada automáticamente de package.json
    angular:
      configuration: production
      outputPath: ./dist/frontend
      sourceMap: false
      stats: true              # genera stats.json para análisis de bundle
      budgets: true            # falla si se superan los budgets del angular.json
      baseHref: "/"
    output: ./dist/frontend
    hooks:
      post:
        - "echo 'Bundle size: $(du -sh ${BUILD_OUTPUT} | cut -f1)'"

  # ─── Proyecto Go (API Server) ─────────────────────────────────────
  - name: api-server
    type: go
    path: ./services/api
    parallel: true
    # version detectada automáticamente: busca version.go → constante Version
    # si no existe, usa git describe --tags
    go:
      main: ./cmd/api
      output: ./dist/api
      os: [linux, darwin]
      arch: [amd64, arm64]
      ldflags:
        - "-s -w"
        - "-X main.version=${DETECTED_VERSION}"
        - "-X main.commit=${GIT_SHA}"
        - "-X main.buildDate=${BUILD_DATE}"
      tags: [production, netgo]
      cgo: false
      trimpath: true
    output: ./dist/api
    hooks:
      pre:
        - "go vet ./..."
        - "go test ./... -short"
    # Registry Push: usa el registry del ambiente seleccionado con --env
    docker:
      image: "${ORG_NAME}/api-server"
      dockerfile: ./services/api/Dockerfile
      platforms:
        - linux/amd64
        - linux/arm64
    # Tags generados automáticamente:
    #   --env dev  →  latest, latest-a1b2c3d
    #   --env prod →  1.2.3, 1.2.3-a1b2c3d
```

---

## 6. CLI Interface

### Comandos Principales

#### `compile-kit build`

Compila uno o más proyectos.

```bash
# Compilar todos los proyectos del workspace
compile-kit build

# Compilar un proyecto específico
compile-kit build --project api-server

# Compilar múltiples proyectos
compile-kit build --project api-server --project frontend-web

# Compilar con ambiente específico (selecciona el registry del ambiente)
compile-kit build --env dev
compile-kit build --env prod

# Dry-run (valida sin ejecutar)
compile-kit build --dry-run

# Usar un archivo de configuración alternativo
compile-kit build --config ./ci/compile-kit.prod.yml
```

#### `compile-kit push`

Hace push de artefactos a registries (independiente del build).

```bash
# Push de todos los proyectos con registry configurado
compile-kit push

# Push de un proyecto específico
compile-kit push --project api-server

# Push con tag específico
compile-kit push --project api-server --tag v1.2.3

# Dry-run (muestra qué se pushearía)
compile-kit push --dry-run
```

#### `compile-kit run`

Alias conveniente: equivale a `build` + `push` en secuencia.

```bash
# Build completo + push
compile-kit run

# Solo para proyectos específicos
compile-kit run --project api-server

# Con variables de entorno adicionales
compile-kit run --env GIT_TAG=v1.2.3 --env BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)
```

#### `compile-kit validate`

Valida el archivo de configuración sin ejecutar nada.

```bash
# Validar configuración actual
compile-kit validate

# Validar con verbose (muestra la configuración resuelta)
compile-kit validate --verbose

# Validar que las dependencias externas estén disponibles
compile-kit validate --check-dependencies
```

#### `compile-kit list`

Lista los proyectos configurados en el workspace.

```bash
compile-kit list

# Output:
# NAME           TYPE      PATH                    ENV
# android-app    gradle    ./mobile/android        production
# frontend-web   angular   ./frontend              production
# api-server     go        ./services/api          production
```

#### `compile-kit init`

Genera o actualiza el archivo `compile-kit.yml` del directorio actual con detección inteligente de proyectos.

```bash
# Interactivo: detecta proyectos nuevos y pregunta uno por uno
compile-kit init

# No-interactivo: agrega todos los proyectos nuevos detectados sin preguntar
compile-kit init --auto

# Ver qué se detectaría sin modificar nada
compile-kit init --dry-run

# Limitar profundidad de escaneo
compile-kit init --depth 3

# Excluir directorios adicionales
compile-kit init --exclude legacy --exclude vendor

# Forzar tipo de proyecto en vez de auto-detectar
compile-kit init --type go --name mi-servicio
```

#### `compile-kit init` — Detección Inteligente de Proyectos

##### Caso A: No existe `compile-kit.yml`

Cuando no hay configuración previa en el directorio actual:

1. compile-kit escanea recursivamente todos los subdirectorios buscando proyectos detectables
2. Muestra una lista de todos los proyectos encontrados con su tipo detectado
3. Genera un `compile-kit.yml` base con todos los proyectos detectados
4. Muestra un mensaje de éxito con instrucciones de próximos pasos

##### Caso B: Ya existe `compile-kit.yml`

Cuando ya hay una configuración existente, compile-kit opera en modo **incremental**:

1. Lee el `compile-kit.yml` existente y extrae los nombres de proyectos ya configurados
2. Escanea recursivamente buscando proyectos detectables (igual que Caso A)
3. **Ignora completamente los proyectos que ya existen en el `compile-kit.yml`** — no los toca, no muestra diff, no pregunta nada sobre ellos. El usuario ya los configuró
4. Para cada proyecto **nuevo detectado** (que no está en el YAML existente):
   - Muestra el proyecto detectado con su tipo, path y propiedades inferidas
   - Muestra un preview de la configuración YAML que se agregaría
   - Pregunta: `¿Agregar "nombre-proyecto" (tipo: gradle, path: ./services/api)? [S/n]`
   - Si el usuario confirma → agrega el proyecto al `compile-kit.yml` existente
   - Si el usuario rechaza → lo saltea
5. Al final muestra un resumen: cuántos proyectos nuevos se agregaron, cuántos se saltearon

##### Lógica de Detección por Tipo

| Tipo detectado | Indicadores de detección |
|----------------|--------------------------|
| `gradle+jib` | `build.gradle` o `build.gradle.kts` existe **Y** contiene `id("com.google.cloud.tools.jib")` o `apply plugin: 'com.google.cloud.tools.jib'` |
| `gradle` | Existe `build.gradle` o `build.gradle.kts` en el directorio |
| `angular` | Existe `angular.json` en el directorio |
| `go` | Existe `go.mod` en el directorio |
| `node` | Existe `package.json` pero **NO** `angular.json` (para diferenciar de Angular) |
| `docker` | Existe `Dockerfile` pero ninguno de los anteriores aplica |

**Prioridad de detección:** `gradle+jib` > `gradle` > `angular` > `go` > `node` > `docker`

##### Información Extraída Automáticamente

Para cada proyecto detectado, compile-kit infiere propiedades sin intervención del usuario:

| Tipo | Datos extraídos |
|------|----------------|
| `gradle` / `gradle+jib` | `version` de `build.gradle`, nombre del proyecto de `settings.gradle`, presencia del plugin Jib |
| `angular` | `name` y `version` de `package.json`, configuraciones disponibles en `angular.json` |
| `go` | Nombre del módulo de `go.mod`, si existe `version.go` con constante `Version` |
| `node` | `name` y `version` de `package.json`, scripts disponibles en `package.json` |

##### Directorios Excluidos por Defecto

Durante el escaneo, compile-kit ignora automáticamente los siguientes directorios:

- `node_modules/`
- `.git/`
- `dist/`, `build/`, `out/`
- `.gradle/`, `.angular/`
- `vendor/` (Go)
- Cualquier directorio listado en `.gitignore`

##### UX del Comando `init`

Ejemplo completo de ejecución en modo interactivo (Caso B — ya existe `compile-kit.yml`):

```
$ compile-kit init

  compile-kit init
  ────────────────────────────────────────
  Escaneando directorios...

  ✓ Detectados 4 proyectos nuevos:

    1  gradle+jib  ./services/backend       v1.3.0 (build.gradle)
    2  angular     ./frontend               v0.9.2 (package.json)
    3  go          ./services/api           módulo: github.com/org/api
    4  node        ./apps/admin-dashboard   v2.1.0 (package.json)

  ══ Ya configurados en compile-kit.yml (se omiten) ══
    • android-app  (gradle)  ./mobile/android

  ────────────────────────────────────────
  Procesando proyectos nuevos:

  ┌─ Proyecto 1/4: backend-service ──────────────────────────────┐
  │ Tipo: gradle (Jib detectado)                                 │
  │ Path: ./services/backend                                     │
  │ Versión detectada: 1.3.0                                     │
  │                                                              │
  │ YAML a agregar:                                              │
  │   - name: backend-service                                    │
  │     type: gradle                                             │
  │     path: ./services/backend                                 │
  │     gradle:                                                  │
  │       build_tool: jib                                        │
  │       task: jib                                              │
  │       wrapper: true                                          │
  │       daemon: false                                          │
  └──────────────────────────────────────────────────────────────┘
  ¿Agregar este proyecto? [S/n]: S

  ... (repite para cada proyecto nuevo)

  ────────────────────────────────────────
  ✓ compile-kit.yml actualizado
    + 3 proyectos agregados
    - 1 proyecto salteado
    ○ 1 proyecto existente (no modificado)
```

##### Flags del Comando `init`

| Flag | Descripción |
|------|-------------|
| `--auto` | Agrega todos los proyectos nuevos detectados sin preguntar |
| `--dry-run` | Muestra qué se detectaría y qué se agregaría, sin modificar nada |
| `--depth N` | Profundidad máxima de escaneo (default: 5) |
| `--exclude pattern` | Excluir directorios adicionales por patrón (ej: `--exclude legacy --exclude .git`) |
| `--type tipo` | Forzar el tipo de proyecto en vez de auto-detectar |

### Flags Globales

| Flag | Tipo | Default | Descripción |
|------|------|---------|-------------|
| `--config, -c` | string | `./compile-kit.yml` | Path al archivo de configuración |
| `--output, -o` | enum | `text` | Formato de output: `text` o `json` |
| `--verbose, -v` | bool | false | Output detallado |
| `--debug` | bool | false | Output de debug (incluye comandos ejecutados) |
| `--quiet, -q` | bool | false | Solo errores |
| `--no-color` | bool | false | Deshabilitar colores y animaciones (ideal para CI/CD) |
| `--json` | bool | false | Alias de `--output json`: output estructurado para pipelines |
| `--dry-run` | bool | false | Simular ejecución sin ejecutar |
| `--ci` | bool | auto | Modo CI (auto-detectado via variable `CI`; implica `--no-color`) |
| `--env` | string | — | Ambiente de build: selecciona el registry correspondiente (`dev`, `staging`, `prod`, etc.) |
| `--timeout` | duration | `1h` | Timeout global de ejecución |
| `--version` | — | — | Mostrar versión de compile-kit |

### Exit Codes

| Code | Significado |
|------|-------------|
| 0 | Éxito total |
| 1 | Error de build (uno o más proyectos fallaron) |
| 2 | Error de configuración (YAML inválido, variables faltantes) |
| 3 | Error de dependencias (docker no disponible, go no instalado, etc.) |
| 4 | Error de registry (push falló) |
| 130 | Interrumpido por el usuario (Ctrl+C) |

### Ejemplos de Uso en CI/CD

#### GitHub Actions

```yaml
- name: Build all projects
  uses: actions/setup-node@v4  # solo si se necesita Node

- name: Install compile-kit
  run: |
    curl -sSL https://install.compile-kit.dev | bash
    compile-kit --version

- name: Build & Push
  env:
    GIT_TAG: ${{ github.ref_name }}
    GIT_SHA: ${{ github.sha }}
    GHCR_USERNAME: ${{ github.actor }}
    GHCR_TOKEN: ${{ secrets.GITHUB_TOKEN }}
    BUILD_DATE: $(date -u +%Y-%m-%dT%H:%M:%SZ)
  run: compile-kit run --output json | tee build-report.json
```

#### GitLab CI

```yaml
build:
  stage: build
  script:
    - compile-kit run --ci --output json
  artifacts:
    reports:
      dotenv: build.env
    paths:
      - dist/
```

---

## 7. UX / Terminal Experience

compile-kit usa **bubbletea** + **lipgloss** para ofrecer una experiencia de terminal de primer nivel, sin sacrificar compatibilidad con pipelines de CI/CD.

### 7.1 Animaciones y Progreso

**Spinner animado durante compilación:**

```
⣾ Building api-server  [Build]  12.3s
```

El spinner muestra en tiempo real: nombre del proyecto, step actual y tiempo transcurrido. Los steps progresan en secuencia:

```
[Init] ──▶ [Build] ──▶ [Tag] ──▶ [Push]
```

**Progress bar por etapas** (cuando hay múltiples proyectos):

```
Workspace build  [████████████░░░░░░░░]  3/5 projects  45.2s
```

### 7.2 Output Coloreado

| Situación | Color | Ejemplo |
|-----------|-------|---------|
| Éxito | Verde (`#A3E635`) | `✓ api-server built in 45.2s` |
| Error | Rojo (`#F87171`) | `✗ frontend-web FAILED` |
| Warning | Amarillo (`#FACC15`) | `⚠ version_override not set, using 0.0.0-dev` |
| Info / Step | Azul (`#60A5FA`) | `→ Running pre-hooks for api-server` |
| Dimmed | Gris | comandos ejecutados en modo verbose |

### 7.3 Summary Final

Al completar la ejecución, compile-kit muestra una tabla de resultados con **lipgloss**:

```
╭──────────────────────────────────────────────────────────────────────╮
│                     compile-kit — Build Summary                      │
├──────────────────┬──────────┬──────────────┬──────────┬─────────────┤
│ Project          │ Status   │ Duration     │ Artifact │ Tags Pushed  │
├──────────────────┼──────────┼──────────────┼──────────┼─────────────┤
│ api-server       │ ✓ OK     │ 45.2s        │ 12.0 MB  │ 1.2.3       │
│                  │          │              │          │ 1.2.3-a1b2c3d│
│ frontend-web     │ ✓ OK     │ 120.8s       │ 3.2 MB   │ —           │
│ android-app      │ ✗ FAILED │ 23.1s        │ —        │ —           │
├──────────────────┼──────────┼──────────────┼──────────┼─────────────┤
│ TOTAL            │ 2/3 OK   │ 189.1s       │ 15.2 MB  │ 2 pushed    │
╰──────────────────┴──────────┴──────────────┴──────────┴─────────────╯
```

### 7.4 Reporte de Errores

Cuando un build falla, compile-kit muestra:

1. **El comando exacto que falló** (con todos sus argumentos)
2. **El stderr completo** del proceso nativo
3. **El exit code** del proceso hijo
4. **Sugerencia de acción** cuando es posible inferirla

```
✗ Error in project: android-app
  Command: ./gradlew assembleRelease -PversionCode=42
  Exit code: 1

  Stderr:
  ┌─────────────────────────────────────────────────┐
  │ FAILURE: Build failed with an exception.        │
  │ * What went wrong:                              │
  │   Task ':app:compileReleaseKotlin' FAILED       │
  │   > error: unresolved reference: BuildConfig    │
  └─────────────────────────────────────────────────┘

  Hint: Run './gradlew clean' and retry, or check that
  BuildConfig generation is enabled in your build.gradle
```

### 7.5 Modos de Output para CI/CD

| Flag | Comportamiento |
|------|----------------|
| `--no-color` | Deshabilita todos los colores ANSI y animaciones. Output plano compatible con cualquier terminal o log aggregator |
| `--json` | Output estructurado en JSON (un objeto por evento + summary final). Sin spinners ni tablas. Ideal para parsing en pipelines |
| `--ci` (auto-detectado) | Implica `--no-color`. Se activa automáticamente si `CI=true` está en el entorno |
| `--quiet` | Solo imprime errores y el summary final |

**Detección automática de CI:** si la variable de entorno `CI=true` está presente (GitHub Actions, GitLab CI, CircleCI, etc.), compile-kit activa `--no-color` automáticamente sin necesidad de configuración adicional.

---

## 8. Requisitos No Funcionales

### 8.1 Performance

| Requisito | Métrica | Prioridad |
|-----------|---------|-----------|
| Overhead de compile-kit | <500ms sobre el tiempo nativo del build | Alta |
| Tiempo de inicio del CLI | <200ms hasta el primer log de output | Alta |
| Memoria máxima de compile-kit | <100MB RSS (excluyendo procesos hijos) | Media |
| Tiempo de parsing de configuración | <50ms para archivos de hasta 500 proyectos | Media |

**Nota:** compile-kit es un orquestador. El tiempo de build real lo determinan las herramientas nativas (Gradle, Angular CLI, etc.). El overhead de compile-kit es el tiempo de parsing, validación y gestión de procesos.

### 8.2 Seguridad

| Requisito | Implementación |
|-----------|----------------|
| No logging de secretos | Variables con sufijo `_PASSWORD`, `_TOKEN`, `_SECRET`, `_KEY` son automáticamente redactadas en logs |
| Credenciales no en argumentos de proceso | Las credenciales se pasan via variables de entorno al proceso hijo, nunca como `--flag value` |
| Validación de paths | Prevención de path traversal en propiedades `path`, `output`, `dockerfile` |
| Permisos mínimos | compile-kit no requiere privilegios de root. Docker operations via socket del usuario |
| Integridad de configuración | Soporte opcional a firma de `compile-kit.yml` via checksum en archivo `.compile-kit.lock` |

### 8.3 Compatibilidad

| OS | Versión Mínima | Soporte |
|----|----------------|---------|
| Linux | Kernel 4.x+ | Primera clase |
| macOS | 12.0 (Monterey)+ | Primera clase |
| Windows | Windows 10 via WSL2 | Best-effort |

| Arquitectura | Soporte |
|-------------|---------|
| x86_64 (amd64) | Primera clase |
| ARM64 (Apple Silicon, AWS Graviton) | Primera clase |

### 8.4 Extensibilidad

- Nuevos compiladores via adapter pattern sin modificar el core
- Hooks pre/post para customización sin fork del proyecto
- Output formatters pluggeables (text, JSON, JUnit XML para CI)
- Variables de entorno como override de cualquier configuración

---

## 9. Restricciones y Decisiones de Diseño

### 9.1 Qué NO hace compile-kit

| Fuera de Scope | Razón |
|----------------|-------|
| Testing | Las herramientas nativas de testing son suficientemente específicas. compile-kit puede ejecutar scripts de test via hooks, pero no tiene un concepto de "test runner" |
| Gestión de dependencias | No reemplaza npm install, go mod download, etc. Puede ejecutarlos en pre-hooks |
| Deploy a producción (Kubernetes, ECS, etc.) | El scope es hasta el push al registry. El deploy es responsabilidad de herramientas de CD |
| Gestión de secrets en vault | compile-kit lee variables de entorno. La inyección desde Vault/AWS SSM es responsabilidad del sistema de CI/CD |
| Monitoreo de builds en tiempo real con UI | Solo CLI. No hay servidor web ni dashboard |
| Caching inteligente de artefactos | El caching es delegado a las herramientas nativas (Gradle build cache, Docker layer cache, etc.) |

### 9.2 Dependencias Externas Requeridas

compile-kit requiere que las herramientas nativas estén instaladas en el sistema. Valida su disponibilidad antes de ejecutar y reporta claramente qué falta:

| Para compilar... | Requiere... |
|------------------|-------------|
| Gradle projects | JDK 11+ en PATH (o wrapper incluido en el proyecto) |
| Angular projects | Node.js 18+, npm/pnpm en PATH |
| Go projects | Go 1.21+ en PATH |
| Node.js projects | Node.js 18+ en PATH |
| Docker images | Docker daemon corriendo, Docker CLI en PATH |
| Docker images con Jib | Solo JDK + Gradle. No requiere Docker daemon |
| Registry push Docker | Docker CLI autenticado (o credenciales en config) |
| Registry push npm | npm CLI autenticado (o NPM_TOKEN en env) |

### 9.3 Decisiones de Diseño Clave

| Decisión | Alternativa Considerada | Razón de la Elección |
|----------|-------------------------|----------------------|
| YAML como formato de config | TOML, JSON, HCL | Mayor adopción en CI/CD (GitHub Actions, Kubernetes), mejor legibilidad con comentarios |
| Implementación en Go | Node.js, Python, Rust | Binary único sin runtime, cross-compilation nativa, startup time < 200ms. Stack: cobra + bubbletea + viper + lipgloss |
| Adapter pattern para compiladores | Plugin system dinámico (dlopen) | Simplicidad, type safety en compile time, distribución como single binary |
| Variables de entorno para secretos | Archivo .secrets, vault integration | Es el estándar de facto en CI/CD. Mínima superficie de ataque |
| Exit codes semánticos | Solo 0/1 | Permite a sistemas de CI/CD distinguir entre "build falló" vs "config inválida" |
| Versión auto-detectada por tipo de proyecto | Variable hardcodeada `APP_VERSION` | Reduce configuración manual y errores. Cada ecosistema tiene su fuente canónica de versión |
| Registries múltiples por ambiente | Registry único global | Entornos reales tienen registries separados por ambiente. Evita push accidental a prod |
| Credenciales opcionales en registry | Credenciales siempre requeridas | Entornos con autenticación pre-configurada (CI/CD con docker login previo) no deben duplicar config |

---

## 10. Directorio examples/

El directorio `examples/` en la raíz del repositorio contiene proyectos de muestra listos para usar con compile-kit. Cumplen un doble propósito: **integration tests manuales** para verificar que los adapters funcionan correctamente, y **material de onboarding** para nuevos usuarios que quieren ver compile-kit en acción antes de configurar sus propios proyectos.

### Estructura

```
examples/
├── gradle-app/          ─── Proyecto Gradle estándar (Java o Kotlin)
│   ├── build.gradle.kts     con campo version configurado
│   ├── src/
│   └── compile-kit.yml
│
├── gradle-jib-app/      ─── Proyecto Gradle con plugin Jib
│   ├── build.gradle.kts     Jib configurado para push sin Docker daemon
│   ├── src/
│   └── compile-kit.yml
│
├── angular-app/         ─── Proyecto Angular mínimo
│   ├── package.json         con campo version
│   ├── angular.json
│   ├── src/
│   └── compile-kit.yml
│
├── go-app/              ─── Aplicación Go simple
│   ├── version.go           constante Version para auto-detección
│   ├── main.go
│   └── compile-kit.yml
│
└── node-app/            ─── Proyecto Node.js / npm
    ├── package.json         con campo version y scripts de build
    ├── src/
    └── compile-kit.yml
```

### Uso

Cada directorio de ejemplo es autónomo y tiene su propio `compile-kit.yml`. Se pueden ejecutar directamente:

```bash
# Ejecutar build de un ejemplo específico
cd examples/go-app && compile-kit build --env dev

# Dry-run para ver qué haría sin ejecutar
cd examples/angular-app && compile-kit build --env prod --dry-run

# Ver la configuración resuelta
cd examples/gradle-jib-app && compile-kit validate --verbose
```

### Convenciones de los Ejemplos

- Cada ejemplo debe ser **compilable de forma autónoma** (sin depender de otros proyectos del repo)
- Los `compile-kit.yml` de los ejemplos deben cubrir los campos más comunes del adapter correspondiente
- Los ejemplos con registry push usan un registry ficticio (`registry.example.com`) — el usuario debe adaptarlo a su entorno
- Los ejemplos de Jib incluyen credenciales opcionales comentadas para mostrar ambas modalidades (con y sin credenciales explícitas)

### Ejemplos como Test de Detección Automática

Cada directorio en `examples/` debe poder ser **descubierto y configurado automáticamente** por `compile-kit init`. Esto significa que:

- Cada ejemplo contiene los archivos indicadores correctos para su tipo (`build.gradle`, `angular.json`, `go.mod`, `package.json`, `Dockerfile`)
- Al ejecutar `compile-kit init` desde la raíz del repositorio, todos los ejemplos deben aparecer como proyectos detectados con el tipo correcto
- Los ejemplos sirven como **test funcional de la detección automática**: si `compile-kit init` no detecta un ejemplo correctamente, hay un bug en la lógica de escaneo

```bash
# Test manual de detección automática desde la raíz del repo
compile-kit init --dry-run

# Resultado esperado: todos los proyectos en examples/ detectados con sus tipos correctos
```

---

## 11. Roadmap

### v0.1 — MVP (Mes 1-2)

**Objetivo:** Herramienta funcional para los casos de uso core.

| Feature | Prioridad |
|---------|-----------|
| Parser de `compile-kit.yml` con validación | P0 |
| Compilador Go | P0 |
| Compilador Node.js / npm | P0 |
| Compilador Angular | P0 |
| Ejecución secuencial de proyectos | P0 |
| Pre-hooks y Post-hooks básicos | P0 |
| Output text y JSON | P0 |
| Dry-run mode | P0 |
| `compile-kit build` y `compile-kit validate` | P0 |
| `compile-kit init` con detección inteligente de proyectos | P0 |
| Compilador Gradle | P1 |
| Compilador Docker | P1 |

**Definition of Done v0.1:**
- Funciona en Linux y macOS (amd64 y arm64)
- Test suite con >80% coverage
- Documentación de configuración completa
- Al menos un proyecto real migrado y funcionando

---

### v0.2 — Features Adicionales (Mes 3-4)

**Objetivo:** Registry push, paralelismo y mejoras de DX.

| Feature | Prioridad |
|---------|-----------|
| Docker registry push | P0 |
| npm registry push | P0 |
| Maven/Gradle push | P1 |
| Ejecución paralela con `dependsOn` | P0 |
| `compile-kit run` (build + push) | P0 |
| `compile-kit list` | P0 |
| `compile-kit init` (generador interactivo) | P1 |
| Tagging strategies (semver, gitsha, branch) | P0 |
| onError hooks y rollback | P1 |
| Build summary table en terminal (lipgloss) | P0 |
| Spinner / progress bar en terminal (bubbletea) | P0 |
| Detección automática de versión por tipo de proyecto | P0 |
| Registries múltiples por ambiente | P0 |
| Flujo de autenticación Docker (credenciales opcionales) | P0 |
| Directorio examples/ con todos los tipos soportados | P1 |
| Variables globales en `vars:` | P1 |
| Soporte Gradle + Jib | P1 |

---

### v1.0 — Production-Ready (Mes 5-6)

**Objetivo:** Estabilidad, performance y ecosistema.

| Feature | Prioridad |
|---------|-----------|
| Compatibilidad Windows via WSL2 | P0 |
| GitHub Actions action oficial | P0 |
| GitLab CI template oficial | P0 |
| Documentación completa con ejemplos | P0 |
| CLI de instalación (`curl | bash`) | P0 |
| Binary releases en GitHub Releases | P0 |
| Homebrew formula | P1 |
| Scoop (Windows) | P2 |
| Adapter SDK documentado para terceros | P1 |
| `--output junit` para reportes en CI | P1 |
| Telemetría opt-in (métricas de uso anónimas) | P2 |
| compile-kit.yml schema para IDE autocomplete | P1 |

---

## 12. Riesgos

### 12.1 Riesgos Técnicos

| Riesgo | Probabilidad | Impacto | Mitigación |
|--------|-------------|---------|------------|
| Breaking changes en herramientas nativas (Angular CLI, Gradle) que rompen la integración | Alta | Medio | Versionado de adapters. Matriz de compatibilidad testeada en CI. Abstracción via adapter pattern permite patches rápidos |
| Comportamiento diferente entre OS para comandos en hooks | Media | Medio | Documentar claramente que los hooks son shell commands. Detectar OS y advertir sobre incompatibilidades conocidas |
| Performance degradada en workspaces con >50 proyectos | Media | Bajo | Benchmark con workspaces grandes en CI. Optimización del scheduler paralelo |
| Incompatibilidades con versiones de Docker daemon muy antiguas | Baja | Bajo | Definir versión mínima de Docker. Testear en matrix de versiones |
| Conflictos de variables de entorno entre proyectos en ejecución paralela | Media | Alto | Entorno aislado por proyecto. Variables de entorno por-proceso, no compartidas |

### 12.2 Riesgos de Adopción

| Riesgo | Probabilidad | Impacto | Mitigación |
|--------|-------------|---------|------------|
| Curva de aprendizaje de la configuración YAML | Media | Medio | `compile-kit init` para generación automática. Documentación con ejemplos reales. JSON schema para autocomplete en IDEs |
| Resistencia del equipo a migrar scripts existentes | Media | Alto | Migración gradual (compile-kit puede coexistir con scripts existentes). Mostrar ROI con métricas concretas de tiempo ahorrado |
| Percepción de "una herramienta más" en ecosistema ya saturado | Alta | Medio | Diferenciación clara: no reemplaza herramientas nativas, las orquesta. Enfoque en el pain point real (fragmentation) |
| Dependencia de un tool no mantenido | Baja | Alto | Licencia open source. Arquitectura simple = bajo costo de mantenimiento. Documentar adapter SDK para que la comunidad contribuya |

---

## Apéndice A: Glosario

| Término | Definición |
|---------|------------|
| **Adapter** | Implementación concreta de la interfaz `Compiler` para una tecnología específica |
| **Artifact** | Artefacto generado por el proceso de build (APK, binario, bundle JS, imagen Docker, etc.) |
| **Registry** | Repositorio remoto donde se publican los artefactos (Docker Hub, npm, Maven) |
| **Workspace** | Directorio raíz que contiene múltiples proyectos con un `compile-kit.yml` central |
| **Hook** | Comando shell que se ejecuta antes o después de un build |
| **Flavor** | Variante de build en Android/Gradle que define configuraciones diferentes del mismo proyecto |
| **Dry-run** | Modo de ejecución donde se valida y simula sin ejecutar comandos reales |
| **Tagging strategy** | Estrategia para determinar los tags del artefacto al hacer push al registry |
| **shortcommit** | Primeros 7 caracteres del hash del commit actual. Ej: `a1b2c3d` |
| **version_override** | Campo YAML opcional para sobreescribir la versión auto-detectada del proyecto |
| **Jib** | Plugin de Gradle que construye y pushea imágenes Docker sin necesidad de Docker daemon |
| **Ambiente (env)** | Selector de configuración de registry y estrategia de tagging. Ej: `dev`, `staging`, `prod` |

---

## Apéndice B: FAQ

**¿compile-kit reemplaza a Makefiles o scripts Bash?**  
No los reemplaza, los supera en ergonomía para el caso específico de builds multi-tecnología. Para tareas que no son builds (linting, migrations, deploys), los Makefiles siguen siendo la herramienta correcta y pueden invocarse desde hooks.

**¿Puedo usar compile-kit sin el archivo compile-kit.yml?**  
No. El archivo de configuración es el contrato central de compile-kit. Para proyectos simples, `compile-kit init --auto` lo genera en segundos.

**¿compile-kit funciona en monorepos con cientos de proyectos?**  
Sí, está diseñado para eso con soporte a ejecución paralela y dependencias entre proyectos. El impacto de performance de compile-kit en sí es mínimo (<500ms overhead).

**¿Puedo testear mis hooks antes de ejecutar el build completo?**  
Sí, con `compile-kit build --dry-run` se muestran todos los comandos que se ejecutarían, incluyendo los hooks.

**¿Qué pasa si una variable de entorno requerida no está definida?**  
compile-kit falla **antes** de iniciar cualquier build con un error claro indicando qué variables faltan. No hay ejecuciones parciales por variables faltantes.

---

*Documento generado para el equipo de ingeniería de compile-kit. Versión sujeta a revisión.*
