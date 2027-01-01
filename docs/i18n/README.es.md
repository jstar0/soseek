<h1 align="center">soseek</h1>

<p align="center"><strong>Búsqueda web con varios proveedores para agentes de IA</strong></p>

<p align="center"><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <strong>Español</strong> · <a href="README.pt-BR.md">Português do Brasil</a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/">Sitio web (en inglés)</a> ·
  <a href="#inicio-rápido">Inicio rápido</a> ·
  <a href="#configurar-el-agente">Configurar el agente</a> ·
  <a href="../PROVIDERS.md">Proveedores (en inglés)</a> ·
  <a href="https://github.com/jstar0/soseek/releases">Versiones</a>
</p>

<p align="center"><a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg" alt="Estado de la integración continua"></a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="Un agente pregunta: «¿Debemos exigir que los usuarios cambien su contraseña cada 90 días?». soseek responde «No» y cita a la FTC, al NIST y al NCSC del Reino Unido."></a><br>
  <a href="https://soseek.jstar0.com/en/#film">▶ Ver la demostración de 35 segundos (en inglés)</a>
</p>

Tu agente puede elegir un servicio de búsqueda o consultar varios a la vez. soseek combina y ordena los resultados y muestra cada página una sola vez. Cuando añades un servicio, el agente puede consultar sus opciones desde la línea de comandos sin actualizar la habilidad (skill).

Para comprobar un ajuste, el agente puede leer solo los pasajes pertinentes de la documentación. Si conectas un modelo, el agente también puede delegar toda la investigación en soseek. El agente recibe una respuesta con sus fuentes sin tener que incorporar las páginas completas a su contexto.

## Inicio rápido

Envía este mensaje a Claude Code, Codex u otro agente que pueda ejecutar comandos en tu equipo.

> Sigue las instrucciones de https://soseek.jstar0.com/install.md para instalarme soseek y prueba a hacer una búsqueda.

El agente instalará la interfaz de línea de comandos (CLI) y la habilidad, configurará la búsqueda y te mostrará qué ha encontrado.

Puedes empezar a buscar sin crear una cuenta. Por defecto, soseek puede usar Exa, Tavily y Firecrawl sin clave de API. Cada servicio recibe las consultas y las direcciones de las páginas que procesa. Si uno rechaza una petición, soseek prueba con el siguiente.

Cada servicio limita el uso por dirección IP. Algunos rechazan las peticiones sin clave que llegan desde una VPN, un proxy o un centro de datos. Para hacer más búsquedas, [consigue una clave de API gratuita](../KEYS.md) y añádela con `soseek setup`. Pégala en la página de configuración de tu equipo, no en el chat.

### Instalarlo por tu cuenta

Ejecuta los comandos en el mismo entorno que usa tu agente.

**macOS y Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

Si la terminal no encuentra `soseek`, en macOS o Linux comprueba que `~/.local/bin` esté en `PATH`. En Windows, abre una nueva terminal.

Instala la habilidad y abre la configuración de búsqueda.

```sh
soseek skill install
soseek setup
```

Puedes dejar las claves en blanco y probar a buscar.

```sh
soseek search "Go HTTP client timeout"
```

Para desactivar el uso sin clave, ejecuta `soseek setup --no-keyless` y añade tu propia clave. Si tu equipo de trabajo ya usa soseek, instala la CLI y la habilidad y [conéctate al servidor](#conectarse-a-un-servidor).

## Configurar el agente

Abre una sesión nueva y prueba con esta pregunta.

> Usa soseek para averiguar si el cliente HTTP de Go tiene un tiempo de espera predeterminado. Cita la documentación oficial.

La [habilidad de soseek](../../skills/soseek/SKILL.md) indica al agente cómo elegir un servicio, leer páginas y comprobar las fuentes. Para buscar y leer páginas no hace falta otro modelo. Si quieres que soseek investigue y redacte una respuesta con sus fuentes, [conecta un modelo](#conectar-un-modelo).

`soseek skill install` busca en tu equipo los directorios de habilidades de Claude Code, Codex y otros agentes compatibles. Si tu agente usa otro directorio, indícalo.

```sh
soseek skill install --dir PATH_TO_SKILLS
```

Sustituye `PATH_TO_SKILLS` por el directorio donde tu agente guarda sus habilidades. Después de actualizar soseek, vuelve a ejecutar `soseek skill install` para actualizar también la habilidad.

Cuando añadas un servicio de búsqueda, el agente podrá consultar sus opciones desde la CLI sin reinstalar la habilidad.

## Elegir los servicios de búsqueda

Por defecto, soseek usa primero los servicios con tu propia clave y, dentro de cada grupo, sigue el orden en que los añadiste. Si rechaza la clave, se agota la cuota, vence el tiempo de espera o se produce un error, soseek prueba con el siguiente servicio e indica cuál respondió. Con `--provider` puedes elegir uno y usar sus opciones específicas. Si falla, soseek no cambia de servicio en esa búsqueda.

Para ampliar la búsqueda, consulta varios servicios a la vez. En este ejemplo, Exa y Tavily.

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
```

soseek ordena las páginas según la posición que ocupan en los resultados de cada servicio. Si varios encuentran la misma página, aparece una sola vez con los nombres de los servicios que la encontraron. Si alguno falla, recibes los demás resultados y un aviso del fallo.

`--providers all` consulta hasta seis servicios en paralelo. La búsqueda espera al más lento y los cargos de cada servicio cuentan para el presupuesto. Si hay al menos otros dos servicios disponibles, se excluye a Grok. Para incluirlo, indica su nombre, por ejemplo con `--providers exa,tavily,grok`.

```sh
soseek search "Go HTTP client timeout" --providers all
```

`soseek local` muestra la configuración local. soseek incluye ajustes predefinidos para Exa, Tavily, Firecrawl, Serper, Brave, SearXNG, Jina y Grok. En [Servicios y modelos](../PROVIDERS.md) puedes consultar cuáles permiten leer páginas o investigar una pregunta a fondo.

Está previsto añadir más configuraciones. Si un servicio ofrece una API JSON compatible, ya puedes [añadirlo con un archivo JSON](../PROVIDERS.md#add-another-service-without-code). Describe en `about` dónde busca, por ejemplo en el manual interno del equipo. Así ayudas al agente a decidir cuándo usarlo.

## Leer una página

Si conoces la URL, indica con `--about` qué buscas para obtener los pasajes pertinentes y los títulos de las secciones relacionadas. soseek busca coincidencias entre palabras, así que conviene usar el idioma de la página.

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

## Conectar un modelo

Si la pregunta requiere varias búsquedas, conecta un modelo compatible con la API de OpenAI que pueda llamar a herramientas. En este ejemplo con OpenRouter, sustituye `MODEL` por el nombre del modelo. También puedes [usar un modelo local](../PROVIDERS.md#research-models).

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "What failure modes should a small job service test?"
```

`research` devuelve el material recopilado por el modelo. `answer` ofrece además una respuesta con referencias numeradas. Con `--providers all`, la primera búsqueda consulta varios servicios. El modelo decide qué investigar a continuación.

## Pruebas de rendimiento

### ¿Cuándo conviene consultar varios servicios de búsqueda?

Al consultar varios servicios a la vez, no hace falta adivinar cuál dará mejores resultados para cada pregunta. En nuestra prueba, la búsqueda conjunta resultó especialmente útil cuando una pregunta pedía varios datos.

En 33 preguntas que pedían al menos cuatro datos cada una, los tres servicios juntos encontraron **148 de los 172 datos** que habíamos anotado de antemano. A encontró 144, B encontró 137 y C encontró 120. En las otras 75 preguntas, más sencillas, la búsqueda conjunta encontró 112 de los 114 datos, uno menos que B por separado.

| Servicios | Preguntas con todos los datos | Datos encontrados | Páginas encontradas | Tiempo |
| --- | ---: | ---: | ---: | ---: |
| A | 92/108 | 254/286 | 7 | 0,63 s |
| B | 87/108 | 250/286 | 8 | 0,46 s |
| C | 70/108 | 221/286 | 8 | 0,68 s |
| A, B y C | 93/108 | 260/286 | 20 | 1,13 s |

El número de páginas y el tiempo son medianas por pregunta. Las cuatro configuraciones mostraron hasta cinco resultados por defecto y enviaron al agente una cantidad de texto similar. Al consultar varios servicios, se suman los costes de cada uno.

En las 20 preguntas que nunca habíamos utilizado para mejorar soseek, tanto la búsqueda conjunta como A encontraron 58 de los 65 datos. A encontró todos los datos esperados en 17 preguntas y la búsqueda conjunta en 15.

Comprobamos qué datos aparecían en el texto enviado al agente. No evaluamos sus respuestas finales. Ejecutamos cada configuración una vez por pregunta. [Método y datos](../../evals/COMBINED.md)

### ¿Cuánto contexto utilizó Claude Code?

Al hacer cinco preguntas en una misma sesión, la mediana de tokens añadidos al contexto de Claude Code fue un **68 % menor con `soseek answer`** y un **54 % menor con `soseek search` y `read`** que con las herramientas web integradas. Ambas cifras incluyen los aproximadamente 619 tokens que Claude Code utilizó para cargar la habilidad de soseek una vez por sesión.

| Método | Tokens añadidos por sesión, mediana | Máximo por sesión | Tiempo por pregunta, mediana | Respuestas que pasaron las comprobaciones |
| --- | ---: | ---: | ---: | ---: |
| `soseek answer` | 4655 | 6756 | 35 s | 80/80 |
| `soseek search` y `read` | 6678 | 9174 | 6 s | 80/80 |
| Herramientas web integradas | 14 413 | 21 661 | 11 s | 80/80 |

Con una pregunta por sesión, `search` y `read` añadieron más contexto según la mediana (1724 frente a 1555 tokens), pero menos según la media (1911 frente a 2243). La habilidad se carga de nuevo en cada sesión.

Probamos Claude Code con Sonnet en cuatro rondas de 20 preguntas que nunca habíamos utilizado para mejorar soseek. Las comprobaciones automáticas se limitaron a los datos especificados de antemano. Las cifras miden el contexto de Claude Code y excluyen los tokens del modelo de investigación que utiliza `soseek answer`.

La prueba anterior, del 24 de diciembre, incluía 13 preguntas sobre software y no contabilizaba la carga de la habilidad. [Método y datos](../../evals/COMPARISON.md)

## Historial de búsquedas y gastos

En la consola web puedes buscar, leer páginas y hacer preguntas directamente. Abre una tarea anterior para verificar las fuentes, ver qué servicios utilizó tu agente y consultar la duración y el coste de cada paso.

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/console-dark.webp">
  <img alt="Una respuesta en la consola web. Cada gota de tinta representa un sitio citado." src="../images/console-light.webp">
</picture>

<sub>Datos de ejemplo. En un servidor compartido se necesitan permisos de administración para acceder a la consola.</sub>

## Funcionamiento y presupuestos

- **En tu equipo.** La CLI inicia el servicio cuando hace falta. Solo acepta conexiones a través de la interfaz de bucle local y se cierra tras 10 minutos de inactividad. La configuración y las claves se guardan en `~/.config/soseek`, y las tareas y los resultados en `~/.local/state/soseek`.
- **En un servidor.** Puedes [alojar `soseekd`](../../deploy/README.md) para un grupo de personas o varios ordenadores. Cada persona recibe su propio token y presupuesto. El servidor guarda las claves de los proveedores.
- **Límites de gasto.** Hay un presupuesto por tarea y otro diario. Los cargos comunicados por los proveedores, las estimaciones y los importes reservados a la espera de confirmación se contabilizan por separado. Consulta la factura del proveedor para conocer el importe definitivo.
- **Recuperación.** Tras una desconexión, recupera el resultado con el ID de la tarea. Si no recibes confirmación del envío, sigue las instrucciones de la CLI para recuperar la solicitud original. Puedes releer las páginas guardadas sin volver a consultar al proveedor. [Algunos resultados caducan al poco tiempo](../PROVIDERS.md#results-that-are-not-kept).

## Conectarse a un servidor

Pide a quien administra el servidor la URL y tu token de acceso. Sustituye la URL del ejemplo e introduce el token cuando se te solicite. La entrada permanece oculta. `doctor` comprueba el acceso sin llamar a servicios de pago.

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

Los servidores remotos requieren HTTPS. Solo se admite HTTP para `localhost` o una dirección IP de bucle local como `http://127.0.0.1:8080`. Si también has configurado el servicio local, usa `soseek local on` para cambiar a él y `soseek local off` para volver al servidor.

## Compilar desde el código fuente

Necesitas Go 1.27.1 o posterior. Para incluir la consola web, instala Node.js 24+ y pnpm y compila primero la interfaz web. Solo necesitas `soseekd` para un servidor.

```sh
./scripts/build-web.sh   # optional web console
go build -trimpath -o ./bin/soseek ./cmd/soseek
go build -trimpath -o ./bin/soseekd ./cmd/soseekd   # only for a server

mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

Comprueba que `$HOME/.local/bin` figure en `PATH` o ejecuta `./bin/soseek` directamente. [El instalador](../../scripts/install.sh) descarga una versión publicada y verifica su suma de comprobación.

## Documentación

La documentación está en inglés.

[Ejemplos avanzados de la CLI](../../README.md#cli-examples) · [Comandos](../USAGE.md) · [Claves de API](../KEYS.md) · [Servicios y modelos](../PROVIDERS.md) · [Costes y recuperación](../COSTS-AND-RECOVERY.md) · [Alojamiento propio](../../deploy/README.md) · [Consola web](../ADMIN.md) · [Copias de seguridad y restauración](../../deploy/README.md#backup-restore-upgrade) · [Desarrollo, pruebas y publicación](../../README.md#development) · [Historial de cambios](../../CHANGELOG.md) · [Cómo contribuir](../../CONTRIBUTING.md) · [Seguridad](../../SECURITY.md) · [Código fuente](https://github.com/jstar0/soseek)

## Licencia

Copyright (C) 2026 King Star. soseek es software libre bajo la [Licencia Pública General Affero de GNU, versión 3](../../LICENSE). Puedes usarlo, modificarlo y venderlo. Si lo distribuyes o permites que otras personas utilicen a través de una red una versión que hayas modificado, debes ofrecerles el código fuente bajo la misma licencia.

<sub>Todas las marcas pertenecen a sus respectivos titulares. soseek es un proyecto independiente de código abierto, sin afiliación ni respaldo de los proveedores de los servicios compatibles.</sub>
