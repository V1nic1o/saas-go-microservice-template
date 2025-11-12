# 🚀 saas-go-microservice-template

**Motor Modular para Aplicaciones SaaS con Go (Golang) y JWT/RS256**

Esta plantilla es el punto de partida estándar y escalable para construir todos los backends de tu ecosistema SaaS. Utiliza una arquitectura de **Monolito Modular**, lo que permite la separación limpia de la lógica de negocio y una integración nativa con tu microservicio de autenticación central.

---

## 1. ⚙️ Arquitectura y Componentes Clave

El diseño sigue el principio de **Separación de Responsabilidades** (Monolito Modular):

| Componente | Carpeta | Responsabilidad |
| :--- | :--- | :--- |
| **Núcleo de Infraestructura** | `cmd/api` | Inicia el servidor (Gin), carga la configuración y lanza la aplicación. |
| **Módulo Auth (Cliente)** | `internal/modules/auth` | **Verifica y decodifica tokens JWT.** (El cliente de tu microservicio externo). |
| **Transporte** | `internal/transport` | Define todas las rutas y aplica el `AuthMiddleware`. |
| **Módulos de Negocio** | `internal/modules/*` | Lógica de negocio aislada (ej. `cotizaciones`, `facturacion`). |
| **Despliegue** | `Dockerfile` | Multi-etapa, seguro, listo para Google Cloud Run. |

---

## 2. 🛡️ Seguridad y Funcionalidades Integradas

* **Autenticación Centralizada:** Se integra con el microservicio externo para el login y obtención de tokens.
* **Autorización RBAC:** El `AuthMiddleware` verifica la firma del JWT (usando la clave pública) y lee el campo `perms` (permisos) para conceder acceso a las rutas.
* **Contraseñas Fuertes:** La validación de longitud y complejidad se implementará en los módulos de registro que consuman este token.
* **Despliegue Robusto:** Utiliza la imagen Docker multi-etapa y compila binarios estáticos para máxima seguridad y eficiencia.

---

## 3. 🚀 Guía de Inicio Rápido (Quick Start)

Para iniciar un nuevo proyecto (ej. `gestion-comercial-api`) a partir de esta plantilla, sigue estos pasos **CRÍTICOS**:

### Paso A: Creación y Configuración del Entorno

1.  **Clonar Plantilla:** Usa la función **"Use this template"** de GitHub y nómbralo `gestion-comercial-api`.
2.  **Copiar Clave:** Asegúrate de que tu archivo **`docker/public.pem`** contenga la llave pública (RS256) de tu microservicio de autenticación.
3.  **Configurar `.env`:** Renombra `.env.sample` a `.env`. Debes **llenar la URL** de tu microservicio Auth desplegado:
    ```
    AUTH_SERVICE_URL="[https://auth-servicee-740874923287.us-central1.run.app/api/v1](https://auth-servicee-740874923287.us-central1.run.app/api/v1)"
    ```

### Paso B: Configuración de Go y Módulo

1.  **Renombrar Módulo:** Abre el archivo `go.mod` y cambia la primera línea (el nombre del módulo) a:
    ```
    module gestion-comercial-api 
    ```
2.  **Corregir Imports:** En tu terminal, ejecuta:
    ```bash
    go mod tidy
    ```
    *(Esto actualizará todas las referencias internas dentro del código Go.)*

### Paso C: Ejecutar la Aplicación

1.  Asegúrate de que tu base de datos local (Docker Compose) esté corriendo.
2.  Ejecuta la aplicación:
    ```bash
    go run cmd/api/main.go
    ```
    *(Verás el mensaje de que la aplicación está viva y lista.)*

---

## 4. 🧩 Cómo Agregar un Nuevo Módulo (Regla de Oro)

Para añadir la lógica de tu negocio (ej. Cotizaciones), sigue el principio de aislamiento:

1.  **Crear Estructura Interna:** Crea la carpeta del nuevo módulo (ej. `internal/modules/cotizaciones`).
2.  **Definir Contratos:** Crea los archivos `models.go` y `repository.go` **DENTRO** de `internal/modules/cotizaciones/domain`. (Esto asegura que la lógica del módulo no dependa de archivos globales).
3.  **Implementar Storage:** Agrega la lógica SQL (`CreateQuote`, `ListQuotes`) a la implementación central (`internal/storage/repository.go`).
4.  **Añadir Rutas:** Agrega el `handler` y la ruta protegida a `internal/transport/router.go`.

---