# SSL Labs TLS Scanner (Go)

Herramienta de línea de comandos (CLI) desarrollada en **Go** que utiliza el **API de SSL Labs** para analizar la configuración de seguridad TLS de un dominio.

La aplicación maneja el flujo **asíncrono** del API de SSL Labs:
- inicia un nuevo análisis
- consulta periódicamente el estado (polling)
- espera a que el análisis finalice
- obtiene el reporte completo
- genera un **reporte**, claro y conciso, con la información más relevante de seguridad TLS


---

## Características

- Uso del **SSL Labs Analyze API (v2)**
- Manejo correcto de procesos de larga duración
- Polling configurable del estado del análisis
- Control de tiempo máximo usando `context.Context`
- Impresión de:
  - **reporte**
- Separación clara de responsabilidades:
  - Cliente HTTP del API
  - Construcción del reporte
  - Orquestación desde la CLI

---

## 📁 Estructura del Proyecto

```text
.
├── cmd/
│   └── ssllabs-scan/
│       └── main.go        # Punto de entrada y orquestación del programa
│
├── internal/
│   ├── ssllabs/
│   │   ├── client.go     # Cliente del API de SSL Labs (HTTP + polling)
│   │   └── types.go      # Tipos 
│   │
│   └── report/
│       ├── report.go     # Generador del reporte ejecutivo TLS
│       └── types.go      # Tipos
│
├── go.mod
└── README.md

```
# Guía de Ejecución

Esta sección describe **paso a paso** cómo **inicializar**, **configurar** y **ejecutar** el proyecto desde cero, incluyendo todos los comandos y flags disponibles.

---

### Requisitos previos

Antes de ejecutar el proyecto, asegúrate de tener:

- **Go 1.25 o superior**  
  (el proyecto fue desarrollado y probado con **Go 1.25.5**)
- Conexión a internet (para acceder a `api.ssllabs.com`)

Verificar la versión de Go instalada:

```bash
go version
```

Desde la raíz del proyecto, descarga/ordena dependencias:
```bash
go mod tidy
```
Este comando descarga dependencias necesarias y limpia dependencias no usadas, asegurando que el proyecto compile correctamente.


### Ejecución mínima (obligatoria) 

```bash
go run ./cmd/ssllabs-scan -domain example.com
```

- inicia el análisis en SSL Labs
- hace polling automáticamente hasta terminar
- obtiene el reporte completo del dominio example.com



## Flags disponibles

### El programa soporta estos flags:


- **domain**:	(Obligatorio)  -domain example.com	Dominio a analizar

- **timeout**:	(5m) -timeout 10m	Tiempo máximo total del programa (inicio + polling + reporte final)

- **poll**	(15s): -poll 20s	Cada cuánto consultar el estado del análisis en el API

domain es obligatorio, tanto timeout como poll tienen valores cargados por defecto




## Uso avanzado de flags (ejemplos listos)
### A) Aumentar el timeout total

Útil si el dominio tarda más o SSL Labs va lento:
```bash
go run ./cmd/ssllabs-scan -domain example.com -timeout 12m
```

### B) Cambiar el intervalo de polling

Útil si quieres consultar más o menos frecuente:

```bash
go run ./cmd/ssllabs-scan -domain example.com -poll 20s
```


## Ver ayuda desde la CLI

Para ver la ayuda integrada y los flags con sus defaults:

```bash
go run ./cmd/ssllabs-scan --help
```

## Flujo recomendado de ejecución (de 0 a funcionando)
```bash
go version
go mod tidy
go run ./cmd/ssllabs-scan -domain example.com
```