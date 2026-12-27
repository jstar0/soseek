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

### ¿Cuántas páginas se encontraron?

En una prueba con 13 preguntas sobre versiones y ajustes de software, al combinar tres servicios se encontraron **17 páginas distintas** por pregunta (mediana). Ambas modalidades muestran por defecto hasta cinco resultados. La longitud mediana del texto enviado al agente fue similar, aunque la búsqueda combinada tardó más.

| Servicios | Páginas encontradas | Caracteres enviados al agente | Tiempo |
| --- | ---: | ---: | ---: |
| A | 6 | 1477 | 0,8 s |
| A, B y C | 17 | 1413 | 6,3 s |

Todas las cifras son medianas. El recuento de páginas se basa en las etiquetas de los servicios en los resultados combinados. Se repitió la búsqueda solo con A para comparar la longitud del texto y el tiempo. Esta prueba no evaluó la exactitud de las respuestas. [Método y datos](../../evals/COMBINED.md)

### ¿Cuánto creció el contexto del agente?

En otra prueba, Claude Code respondió dos veces a las mismas 13 preguntas con cada uno de los tres métodos. Con `soseek answer`, la mediana del aumento del contexto fue **un 42 % menor** que con las herramientas web integradas.

| Método | Mediana de tokens añadidos | Máximo por ejecución | Mediana del tiempo |
| --- | ---: | ---: | ---: |
| `soseek answer` | **765** | 1231 | 28 s |
| `soseek search` y `read` | 829 | 3494 | **14 s** |
| Herramientas web integradas | 1320 | 6464 | 24 s |

Las 78 respuestas superaron las comprobaciones de hechos definidas de antemano. Para verificar uno o dos datos, lo más rápido fue combinar `search` y `read`. En preguntas con varios apartados, esa combinación ocupó más contexto que las herramientas integradas.

Solo se midió el crecimiento del contexto de Claude Code. Se excluyeron los tokens del modelo de investigación de soseek. Las mismas preguntas se usaron para mejorar la salida de soseek, por lo que la diferencia podría ser menor en otras tareas. [Método, limitaciones y respuestas](../../evals/COMPARISON.md)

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
