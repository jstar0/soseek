<h1 align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/sources-dark.webp">
  <img src="../images/sources-light.webp" width="100%" alt="soseek">
</picture>
</h1>

<p align="center"><strong>Consulta varios servicios a la vez. Devuelve a tu agente los pasajes que necesita.</strong></p>

<p align="center">
  <a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/jstar0/soseek/releases"><img src="https://img.shields.io/github/v/release/jstar0/soseek?label=soseek" alt="soseek"></a>
  <a href="../getting-started.md"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-545863" alt="macOS, Linux, Windows"></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/AGPL--3.0-545863" alt="AGPL-3.0"></a>
</p>

<p align="center"><a href="https://soseek.jstar0.com/en/">Sitio web</a>　·　<a href="#start">Inicio rápido</a>　·　<a href="../README.md">Documentación</a>　·　<a href="https://soseek.jstar0.com/en/#film">Ver la demostración de 35 segundos</a></p>

<p align="center"><sub><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="../../docs/i18n/README.zh-TW.md">繁體中文</a> · <a href="../../docs/i18n/README.ja.md">日本語</a> · <a href="../../docs/i18n/README.ko.md">한국어</a> · <a href="../../docs/i18n/README.fr.md">Français</a> · <a href="../../docs/i18n/README.de.md">Deutsch</a> · <b>Español</b> · <a href="../../docs/i18n/README.pt-BR.md">Português do Brasil</a></sub></p>

soseek ofrece a Claude Code, Codex y otros agentes una herramienta de línea de comandos y una habilidad (skill). Puedes buscar y leer páginas sin añadir otro modelo. Conecta uno para delegar una pregunta completa y recibir una respuesta con fuentes.

<a name="start"></a>

## Inicio rápido

Envía este mensaje a un agente que pueda ejecutar comandos en tu equipo.

```text
Instala soseek siguiendo esta guía y prueba a hacer una búsqueda.
https://soseek.jstar0.com/install.md
```

Puedes empezar sin registrarte. Por defecto, Exa, Tavily o Firecrawl recibe las consultas y las URL que procesa. El acceso gratuito se limita por dirección IP. [Privacidad y costes](../privacy.md) · [Conseguir una clave de API](../KEYS.md)

<details>
<summary>Instalación manual</summary>

**macOS / Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

Abre una terminal nueva, instala la habilidad y configura la búsqueda. Introduce las claves de API solo en tu equipo.

```sh
soseek skill install
soseek setup
```

Para prescindir del acceso sin clave, sustituye `soseek setup` por `soseek setup --no-keyless`.

[Instalar, actualizar y desinstalar](../getting-started.md) · [Solución de problemas](../troubleshooting.md)

</details>

**Pruébalo en una conversación nueva**

> Usa soseek para comprobar el tiempo de espera predeterminado del cliente HTTP de Go. Cita la documentación oficial y enlázala.

[Ejemplos para agentes](../examples.md) · [Servicios y modelos](../PROVIDERS.md)

## De la pregunta a la fuente

<div align="center"><video src="https://github.com/user-attachments/assets/4f33106c-e51e-482d-8c1f-f337b704bf1f" controls></video></div>

<p align="center"><sub><a href="https://soseek.jstar0.com/en/#film">Ver la demostración de 35 segundos</a><br>Con cinco preguntas por sesión, la mediana de tokens añadidos al contexto de Claude Code fue un 68 % menor con <code>soseek answer</code> que con las herramientas web integradas. <a href="../../evals/COMPARISON.md">Cómo hicimos la prueba</a></sub></p>

### Buscar en varios servicios

Elige un proveedor o consulta varios en paralelo. soseek combina las clasificaciones y muestra cada página una sola vez. En esta búsqueda, dos servicios encontraron la misma página.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/search-dark.webp">
  <img src="../images/search-light.webp" width="100%" alt="Tres proveedores devolvieron ocho resultados cada uno. Tras quitar un duplicado quedaron 23 páginas distintas.">
</picture>

<sub>Tres proveedores devolvieron ocho resultados cada uno. Tras quitar un duplicado quedaron 23 páginas distintas. Al buscar en paralelo, el tiempo de espera lo marca el proveedor más lento. Cada consulta cuenta para la cuota del proveedor que la recibe.</sub>

### Leer el pasaje pertinente

¿Se pueden ejecutar una lectura y una escritura a la vez en SQLite en modo WAL? En este ejemplo, soseek extrajo el pasaje que responde a la pregunta y conservó el título de la sección.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/passage-dark.webp">
  <img src="../images/passage-light.webp" width="100%" alt="De los aproximadamente 32 000 caracteres de la documentación de SQLite, soseek devolvió 2277, incluido el pasaje sobre lecturas y escrituras simultáneas.">
</picture>

<sub>De los aproximadamente 32 000 caracteres de la documentación de SQLite, soseek devolvió 2277, incluido el pasaje sobre lecturas y escrituras simultáneas. Ejemplo de diciembre de 2026. La cantidad de texto devuelto depende de la página y de la pregunta. <a href="https://sqlite.org/wal.html#concurrency">SQLite § 2.2</a></sub>

### Comprobar la respuesta en la fuente

Con un modelo de investigación conectado, soseek puede buscar, leer y comparar fuentes por ti. Sigue una referencia para comprobar el texto original.

<a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="Un agente comprueba una política de contraseñas con tres fuentes primarias. La respuesta cita tres sitios web. Cada gota representa una fuente."></a>

<details>
<summary>Pruébalo en una conversación nueva</summary>

> Usa soseek para comparar la documentación de SQLite con una segunda fuente. ¿Pueden dos procesos escribir a la vez en la misma base de datos en modo WAL?

**Requiere un modelo de investigación**

> Usa soseek para investigar qué casos de fallo debería probar una cola de tareas pequeña. Cita una fuente para cada recomendación.

[Ejemplos para agentes](../examples.md)

</details>

## ¿Cuánto contexto ocupa?

En una prueba con Claude Code y Sonnet, hicimos cinco preguntas en la misma sesión. Los datos muestran la mediana de tokens añadidos al contexto de Claude Code, incluidos los necesarios para cargar la habilidad.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/context-dark.webp">
  <img src="../images/context-light.webp" width="100%" alt="Las herramientas web integradas añadieron 14 413 tokens por sesión. La búsqueda y lectura con soseek añadieron 6678. Al delegar en answer se añadieron 4655.">
</picture>

| | Tokens por sesión | Mediana de tiempo por pregunta |
|---|---:|---:|
| Herramientas web integradas | 14,413 | 11 s |
| `search` + `read` | 6,678 (−54%) | 6 s |
| `answer` | 4,655 (−68%) | 35 s |

Con una sola pregunta por sesión, la mediana de tokens fue menor con las herramientas integradas que al buscar y leer con soseek (1555 frente a 1724). Las cifras de answer excluyen los tokens y los cargos del modelo de investigación independiente.

[Cómo hicimos la prueba](../../evals/COMPARISON.md) · [¿Un proveedor o varios?](../../evals/COMBINED.md)

## Revisar las fuentes y los gastos

Ejecuta `soseek open` para ver qué consultó tu agente, qué proveedores usó y cuánto cobraron. La captura muestra datos de ejemplo.

<a href="../ADMIN.md">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/ui/spending-en-dark.webp">
  <img src="../images/ui/spending-en-light.webp" width="100%" alt="Revisar las fuentes y los gastos">
</picture>
</a>

## Más información

[Documentación](../README.md) · [Instalar, actualizar y desinstalar](../getting-started.md) · [Solución de problemas](../troubleshooting.md) · [Privacidad y costes](../privacy.md) · [Alojamiento propio](../../deploy/README.md) · [Contribuir](../../CONTRIBUTING.md) · [Seguridad](../../SECURITY.md)

La documentación complementaria está disponible en inglés.

<details>
<summary>Licencia</summary>

Copyright (C) 2026 King Star. soseek es software libre bajo la [Licencia Pública General Affero de GNU, versión 3](../../LICENSE). Puedes usarlo, modificarlo y venderlo. Si lo distribuyes o permites que otras personas utilicen a través de una red una versión que hayas modificado, debes ofrecerles el código fuente bajo la misma licencia.

</details>

<sub>La demostración cita al NIST y a la FTC (dominio público en Estados Unidos) y al NCSC del Reino Unido (Open Government Licence v3.0). soseek es un proyecto independiente sin vínculos con estas organizaciones ni con los proveedores. <a href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/">OGL v3.0</a></sub>
