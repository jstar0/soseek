<h1 align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/sources-dark.webp">
  <img src="../images/sources-light.webp" width="100%" alt="soseek">
</picture>
</h1>

<p align="center"><strong>Consulte vários serviços ao mesmo tempo. Seu agente recebe os trechos relevantes.</strong></p>

<p align="center">
  <a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/jstar0/soseek/releases"><img src="https://img.shields.io/github/v/release/jstar0/soseek?label=soseek" alt="soseek"></a>
  <a href="../getting-started.md"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-545863" alt="macOS, Linux, Windows"></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/AGPL--3.0-545863" alt="AGPL-3.0"></a>
</p>

<p align="center"><a href="https://soseek.jstar0.com/en/">Site oficial</a>　·　<a href="#start">Início rápido</a>　·　<a href="../README.md">Documentação</a>　·　<a href="https://soseek.jstar0.com/en/#film">Assistir à demonstração de 35 segundos</a></p>

<p align="center"><sub><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="../../docs/i18n/README.zh-TW.md">繁體中文</a> · <a href="../../docs/i18n/README.ja.md">日本語</a> · <a href="../../docs/i18n/README.ko.md">한국어</a> · <a href="../../docs/i18n/README.fr.md">Français</a> · <a href="../../docs/i18n/README.de.md">Deutsch</a> · <a href="../../docs/i18n/README.es.md">Español</a> · <b>Português do Brasil</b></sub></p>

O soseek oferece uma ferramenta de linha de comando e uma skill ao Claude Code, ao Codex e a outros agentes. É possível buscar e ler páginas sem adicionar um modelo. Conecte um modelo para delegar uma pergunta inteira e receber uma resposta com fontes.

<a name="start"></a>

## Início rápido

Envie esta mensagem a um agente que possa executar comandos no seu computador.

```text
Instale o soseek seguindo este guia e faça uma busca de teste.
https://soseek.jstar0.com/install.md
```

Você pode começar sem criar uma conta. Por padrão, Exa, Tavily ou Firecrawl recebe as consultas e os endereços das páginas que processa. O acesso gratuito é limitado por endereço IP. [Privacidade e custos](../privacy.md) · [Obter uma chave de API](../KEYS.md)

<details>
<summary>Instalação manual</summary>

**macOS / Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

Abra um novo terminal, instale a skill e configure a busca. Insira suas chaves de API apenas no seu computador.

```sh
soseek skill install
soseek setup
```

Para dispensar o acesso sem chave, substitua `soseek setup` por `soseek setup --no-keyless`.

[Instalar, atualizar e desinstalar](../getting-started.md) · [Solução de problemas](../troubleshooting.md)

</details>

**Experimente em uma nova conversa**

> Use o soseek para verificar o tempo limite padrão do cliente HTTP do Go. Cite a documentação oficial e inclua o link.

[Exemplos para agentes](../examples.md) · [Serviços e modelos](../PROVIDERS.md)

## Da pergunta à fonte

<div align="center"><video src="https://github.com/user-attachments/assets/4f33106c-e51e-482d-8c1f-f337b704bf1f" controls></video></div>

<p align="center"><sub><a href="https://soseek.jstar0.com/en/#film">Assistir à demonstração de 35 segundos</a><br>Com cinco perguntas por sessão, a mediana de tokens adicionados ao contexto do Claude Code foi 68% menor com <code>soseek answer</code> do que com as ferramentas web integradas. <a href="../../evals/COMPARISON.md">Como foi o teste</a></sub></p>

### Buscar em vários serviços

Escolha um provedor ou consulte vários em paralelo. O soseek combina a posição dos resultados de cada serviço e lista cada página uma única vez. Nesta busca, dois serviços encontraram a mesma página.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/search-dark.webp">
  <img src="../images/search-light.webp" width="100%" alt="Três provedores retornaram oito resultados cada. Depois de reunir duas ocorrências da mesma página, restaram 23 páginas distintas.">
</picture>

<sub>Três provedores retornaram oito resultados cada. Depois de reunir duas ocorrências da mesma página, restaram 23 páginas distintas. Em uma busca paralela, o provedor mais lento determina o tempo de espera. Cada consulta conta para a cota do provedor que a recebe.</sub>

### Ler o trecho que importa

No modo WAL, é possível ler e gravar ao mesmo tempo no SQLite? Neste exemplo, o soseek extraiu o trecho que responde à pergunta e manteve o título da seção.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/passage-dark.webp">
  <img src="../images/passage-light.webp" width="100%" alt="Dos cerca de 32.000 caracteres da documentação do SQLite, o soseek retornou 2.277, incluindo o trecho sobre leituras e gravações simultâneas.">
</picture>

<sub>Dos cerca de 32.000 caracteres da documentação do SQLite, o soseek retornou 2.277, incluindo o trecho sobre leituras e gravações simultâneas. Exemplo de dezembro de 2026. O volume de texto retornado depende da página e da pergunta. <a href="https://sqlite.org/wal.html#concurrency">SQLite § 2.2</a></sub>

### Checar a resposta na fonte

Com um modelo de pesquisa conectado, o soseek pode buscar, ler e comparar fontes por você. Siga uma referência para conferir o texto original.

<a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="Um agente confere uma política de senhas com base em três fontes primárias. A resposta cita três sites. Cada gota representa uma fonte."></a>

<details>
<summary>Experimente em uma nova conversa</summary>

> Use o soseek para comparar a documentação do SQLite com uma segunda fonte. Dois processos podem gravar ao mesmo tempo no mesmo banco de dados em modo WAL?

**Requer um modelo de pesquisa**

> Use o soseek para pesquisar quais cenários de falha uma fila pequena de tarefas deve testar. Cite uma fonte para cada recomendação.

[Exemplos para agentes](../examples.md)

</details>

## Quanto espaço ocupa no contexto?

Em um teste com Claude Code e Sonnet, fizemos cinco perguntas na mesma sessão. Os números mostram a mediana de tokens adicionados ao contexto do Claude Code, incluindo os usados para carregar a skill.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/context-dark.webp">
  <img src="../images/context-light.webp" width="100%" alt="As ferramentas de busca e leitura integradas adicionaram 14.413 tokens por sessão. A busca e a leitura com o soseek adicionaram 6.678. Ao delegar para answer, foram adicionados 4.655.">
</picture>

| | Tokens por sessão | Tempo mediano por pergunta |
|---|---:|---:|
| Ferramentas web integradas | 14,413 | 11 s |
| `search` + `read` | 6,678 (−54%) | 6 s |
| `answer` | 4,655 (−68%) | 35 s |

Com uma pergunta por sessão, as ferramentas integradas usaram menos tokens na mediana do que a busca e a leitura com o soseek (1.555 contra 1.724). Os números de answer excluem os tokens e as cobranças do modelo de pesquisa separado.

[Como foi o teste](../../evals/COMPARISON.md) · [Um provedor ou vários?](../../evals/COMBINED.md)

## Conferir as fontes e os gastos

Execute `soseek open` para ver o que seu agente pesquisou, quais provedores usou e quanto eles cobraram. A captura de tela mostra dados de exemplo.

<a href="../ADMIN.md">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/ui/spending-en-dark.webp">
  <img src="../images/ui/spending-en-light.webp" width="100%" alt="Conferir as fontes e os gastos">
</picture>
</a>

## Saiba mais

[Documentação](../README.md) · [Instalar, atualizar e desinstalar](../getting-started.md) · [Solução de problemas](../troubleshooting.md) · [Privacidade e custos](../privacy.md) · [Hospedagem própria](../../deploy/README.md) · [Como contribuir](../../CONTRIBUTING.md) · [Segurança](../../SECURITY.md)

A documentação complementar está disponível em inglês.

<details>
<summary>Licença</summary>

Copyright (C) 2026 King Star. O soseek é software livre sob a [Licença Pública Geral Affero GNU, versão 3](../../LICENSE). Você pode usar, modificar e vender o software. Se você distribuir o software ou der a outras pessoas acesso pela rede a uma versão modificada por você, deverá oferecer a elas o código-fonte sob a mesma licença.

</details>

<sub>A demonstração cita o NIST e a FTC (domínio público nos Estados Unidos) e o NCSC do Reino Unido (Open Government Licence v3.0). O soseek é um projeto independente, sem vínculo com essas organizações ou com os provedores. <a href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/">OGL v3.0</a></sub>
