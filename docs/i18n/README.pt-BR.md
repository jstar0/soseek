<h1 align="center">soseek</h1>

<p align="center"><strong>Busca na web com vários provedores para agentes de IA</strong></p>

<p align="center"><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <strong>Português do Brasil</strong></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/">Site oficial (em inglês)</a> ·
  <a href="#início-rápido">Início rápido</a> ·
  <a href="#configurar-o-agente">Configurar o agente</a> ·
  <a href="../PROVIDERS.md">Provedores (em inglês)</a> ·
  <a href="https://github.com/jstar0/soseek/releases">Versões</a>
</p>

<p align="center"><a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg" alt="Status da integração contínua"></a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="Um agente pergunta: “Devemos exigir que os usuários troquem de senha a cada 90 dias?” soseek responde “Não” e cita trechos da FTC, do NIST e do NCSC do Reino Unido."></a><br>
  <a href="https://soseek.jstar0.com/en/#film">▶ Assistir à demonstração de 35 segundos (em inglês)</a>
</p>

Seu agente pode escolher um serviço de busca ou consultar vários ao mesmo tempo. O soseek reúne os resultados, classifica as páginas e exibe cada página uma única vez. Quando você adiciona um serviço, o agente pode consultar as opções dele pela linha de comando sem precisar atualizar a skill.

Para conferir uma configuração, o agente pode ler apenas os trechos relevantes da documentação. Se você conectar um modelo, o agente também poderá delegar toda a pesquisa ao soseek. Assim, recebe uma resposta com as fontes sem precisar carregar as páginas inteiras no contexto.

## Início rápido

Envie esta mensagem ao Claude Code, ao Codex ou a outro agente que possa executar comandos no seu computador.

> Siga as instruções de https://soseek.jstar0.com/install.md para instalar o soseek para mim e faça uma busca de teste.

O agente instala a interface de linha de comando (CLI) e a skill, configura a busca e mostra o que encontrou.

Você pode começar a pesquisar sem criar uma conta. Por padrão, o soseek pode usar Exa, Tavily e Firecrawl sem chave de API. Cada serviço recebe as consultas e os endereços das páginas que processa. Se um deles recusar uma solicitação, o soseek tenta o próximo.

Cada serviço limita o uso por endereço IP. Alguns recusam solicitações sem chave vindas de VPNs, proxies ou data centers. Para pesquisar mais, [obtenha uma chave de API gratuita](../KEYS.md) e adicione-a com `soseek setup`. Cole a chave na página de configurações do seu computador, não no chat.

### Instalar por conta própria

Execute os comandos no mesmo ambiente em que seu agente executa os dele.

**macOS e Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

Se o terminal não encontrar o comando `soseek`, no macOS ou Linux verifique se `~/.local/bin` está no `PATH`. No Windows, abra um novo terminal.

Instale a skill e abra as configurações de busca.

```sh
soseek skill install
soseek setup
```

Você pode deixar as chaves em branco e fazer uma busca.

```sh
soseek search "Go HTTP client timeout"
```

Para desativar o acesso sem chave, execute `soseek setup --no-keyless` e adicione sua própria chave. Se a sua equipe já usa o soseek, instale a CLI e a skill e [conecte-se ao servidor](#conectar-a-um-servidor).

## Configurar o agente

Inicie uma nova sessão e experimente fazer esta pergunta.

> Use o soseek para verificar se o cliente HTTP do Go tem um tempo limite padrão. Cite a documentação oficial.

A [skill do soseek](../../skills/soseek/SKILL.md) orienta o agente a escolher um serviço, ler páginas e conferir as fontes. Pesquisar e ler páginas não exige outro modelo. Para que o próprio soseek pesquise e escreva uma resposta com as fontes, [conecte um modelo](#conectar-um-modelo).

O comando `soseek skill install` procura no seu computador os diretórios de skills do Claude Code, do Codex e de outros agentes compatíveis. Se o seu agente usa outro diretório, informe o caminho.

```sh
soseek skill install --dir PATH_TO_SKILLS
```

Troque `PATH_TO_SKILLS` pelo diretório em que seu agente guarda as skills. Depois de atualizar o soseek, execute `soseek skill install` de novo para atualizar também a skill.

Quando você adiciona um serviço de busca, o agente descobre as opções dele pela CLI, sem reinstalar a skill.

## Escolher os serviços de busca

Por padrão, o soseek usa primeiro os serviços com a sua própria chave e, em cada grupo, segue a ordem em que foram adicionados. Se a chave for recusada, a cota acabar, o tempo limite expirar ou o serviço retornar um erro, o soseek tenta o próximo serviço disponível e informa qual respondeu. Com `--provider`, você escolhe um serviço e pode usar as opções específicas dele. Se ele falhar, o soseek não troca de serviço nessa busca.

Para ampliar a busca, consulte vários serviços ao mesmo tempo. Neste exemplo, Exa e Tavily.

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
```

O soseek ordena as páginas com base na posição delas nos resultados de cada serviço. Quando vários serviços encontram a mesma página, ela aparece uma única vez, com o nome de todos os que a encontraram. Se um deles falhar, você ainda recebe os outros resultados e um aviso sobre a falha.

Com `--providers all`, o soseek consulta até seis serviços em paralelo. A busca aguarda o mais lento e as cobranças de todos entram no orçamento. Quando há pelo menos dois outros serviços disponíveis, o Grok fica de fora. Para incluí-lo, indique o nome dele na lista, por exemplo `--providers exa,tavily,grok`.

```sh
soseek search "Go HTTP client timeout" --providers all
```

Use `soseek local` para conferir a configuração local. O soseek traz configurações prontas para Exa, Tavily, Firecrawl, Serper, Brave, SearXNG, Jina e Grok. Veja em [Serviços e modelos](../PROVIDERS.md) quais permitem ler páginas ou fazer uma pesquisa aprofundada.

Há planos de incluir mais serviços. Se o serviço que você usa oferece uma API JSON compatível, já é possível [adicioná-lo com um arquivo JSON](../PROVIDERS.md#add-another-service-without-code). Use `about` para indicar onde o serviço pesquisa, por exemplo, no manual da equipe. Isso ajuda o agente a decidir quando usá-lo.

## Ler uma página

Se já souber a URL, use `--about` para indicar o que procura. O soseek retorna os trechos correspondentes e os títulos das seções relacionadas. Como a seleção se baseia nas palavras do texto, use o idioma da página.

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

## Conectar um modelo

Para perguntas que exigem várias buscas, conecte um modelo compatível com a API da OpenAI que aceite chamadas de ferramentas. Neste exemplo com o OpenRouter, substitua `MODEL` pelo nome do modelo. Você também pode [usar um modelo no seu computador](../PROVIDERS.md#research-models).

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "What failure modes should a small job service test?"
```

O comando `research` retorna o material coletado pelo modelo. O comando `answer` inclui também uma resposta com referências numeradas. Com `--providers all`, a primeira busca consulta vários serviços. O modelo decide o que pesquisar em seguida.

## Testes de desempenho

### Quando vale a pena consultar vários serviços de busca?

Ao consultar vários serviços de uma vez, você não precisa adivinhar qual deles vai funcionar melhor para cada pergunta. No nosso teste, a busca conjunta ajudou principalmente quando uma pergunta pedia várias informações.

Em 33 perguntas que pediam pelo menos quatro informações cada uma, os três serviços juntos encontraram **148 dos 172 fatos** que havíamos listado de antemão. A encontrou 144, B encontrou 137 e C encontrou 120. Nas outras 75 perguntas, mais simples, a busca conjunta encontrou 112 dos 114 fatos, um a menos que B sozinho.

| Serviços | Perguntas com todos os fatos | Fatos encontrados | Páginas encontradas | Tempo |
| --- | ---: | ---: | ---: | ---: |
| A | 92/108 | 254/286 | 7 | 0,63 s |
| B | 87/108 | 250/286 | 8 | 0,46 s |
| C | 70/108 | 221/286 | 8 | 0,68 s |
| A, B e C | 93/108 | 260/286 | 20 | 1,13 s |

O número de páginas e o tempo são medianas por pergunta. Por padrão, as quatro configurações exibiram até cinco resultados e enviaram ao agente quantidades semelhantes de texto. Na busca conjunta, os custos dos serviços se somam.

Nas 20 perguntas que nunca havíamos usado para melhorar o soseek, tanto a busca conjunta quanto A encontraram 58 dos 65 fatos. A encontrou todos os fatos esperados em 17 perguntas e a busca conjunta em 15.

Verificamos quais fatos apareciam no texto enviado ao agente. Não avaliamos as respostas finais do agente. Executamos cada configuração uma vez por pergunta. [Método e dados](../../evals/COMBINED.md)

### Quanto contexto o Claude Code usou?

Em sessões com cinco perguntas seguidas, a mediana de tokens adicionados ao contexto do Claude Code foi **68% menor com `soseek answer`** e **54% menor com `soseek search` e `read`** do que com as ferramentas de busca e leitura integradas. Os dois valores incluem os cerca de 619 tokens usados para carregar a skill do soseek uma vez por sessão.

| Método | Tokens adicionados por sessão, mediana | Máximo por sessão | Tempo por pergunta, mediana | Respostas que passaram nas verificações |
| --- | ---: | ---: | ---: | ---: |
| `soseek answer` | 4.655 | 6.756 | 35 s | 80/80 |
| `soseek search` e `read` | 6.678 | 9.174 | 6 s | 80/80 |
| Ferramentas integradas | 14.413 | 21.661 | 11 s | 80/80 |

Com uma pergunta por sessão, `search` e `read` adicionaram mais tokens na comparação das medianas (1.724 contra 1.555), mas menos na comparação das médias (1.911 contra 2.243). Cada nova sessão exige que a skill seja carregada novamente.

Testamos o Claude Code com Sonnet em quatro rodadas de 20 perguntas que nunca havíamos usado para melhorar o soseek. As verificações automáticas avaliaram os fatos definidos de antemão. Os números medem o contexto do próprio Claude Code e excluem os tokens do modelo de pesquisa usado pelo `soseek answer`.

O teste anterior, feito em 24 de dezembro com 13 perguntas sobre software, não contabilizou os tokens usados para carregar a skill. [Método e dados](../../evals/COMPARISON.md)

## Histórico de buscas e gastos

Abra o console web para pesquisar, ler uma página ou fazer uma pergunta. Ao abrir uma tarefa anterior, você pode conferir as fontes e ver quais serviços o agente usou, quanto tempo cada etapa levou e quanto custou.

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/console-dark.webp">
  <img alt="Resposta no console web. Cada gota de tinta representa um site citado." src="../images/console-light.webp">
</picture>

<sub>Dados de exemplo. Em um servidor compartilhado, é preciso ter permissão de administrador para acessar o console.</sub>

## Funcionamento e orçamento

- **No seu computador.** A CLI inicia o serviço quando necessário. Ele só aceita conexões pelo endereço de loopback e encerra após 10 minutos de inatividade. As configurações e as chaves ficam em `~/.config/soseek`, e as tarefas e os resultados em `~/.local/state/soseek`.
- **Em um servidor.** Você pode [hospedar o `soseekd`](../../deploy/README.md) para sua equipe ou compartilhar a instalação entre vários computadores. Cada pessoa tem seu próprio token e orçamento. O servidor guarda as chaves dos provedores.
- **Limites de gastos.** Há limites por tarefa e por dia. O soseek registra separadamente os valores informados pelos serviços, as estimativas e as reservas para cobranças ainda não confirmadas. Confira o total na fatura do provedor.
- **Recuperação.** Se a conexão cair, use o ID da tarefa para recuperar o resultado. Se o envio ficar sem confirmação, siga as orientações da CLI para recuperar a solicitação original. É possível reler páginas salvas sem consultar o serviço de novo. [Alguns resultados expiram em pouco tempo](../PROVIDERS.md#results-that-are-not-kept).

## Conectar a um servidor

Peça a quem administra o servidor a URL e seu token de acesso. Substitua a URL do exemplo e digite o token quando solicitado. Ele não aparece na tela. O comando `doctor` verifica o acesso sem chamar serviços pagos.

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

Servidores remotos exigem HTTPS. O uso de HTTP só é permitido para `localhost` ou um IP de loopback como `http://127.0.0.1:8080`. Se você também configurou o serviço local, use `soseek local on` para ativá-lo e `soseek local off` para voltar ao servidor.

## Compilar a partir do código-fonte

Use o Go 1.27.1 ou posterior. Para incluir o console web, instale o Node.js 24+ e o pnpm e compile a interface web primeiro. O binário `soseekd` só é necessário para executar o servidor.

```sh
./scripts/build-web.sh   # optional web console
go build -trimpath -o ./bin/soseek ./cmd/soseek
go build -trimpath -o ./bin/soseekd ./cmd/soseekd   # only for a server

mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

Verifique se `$HOME/.local/bin` está no `PATH` ou execute `./bin/soseek` diretamente. [O instalador](../../scripts/install.sh) baixa uma versão publicada e confere o checksum do arquivo.

## Documentação

A documentação está em inglês.

[Exemplos avançados da CLI](../../README.md#cli-examples) · [Comandos](../USAGE.md) · [Chaves de API](../KEYS.md) · [Serviços e modelos](../PROVIDERS.md) · [Custos e recuperação](../COSTS-AND-RECOVERY.md) · [Hospedagem própria](../../deploy/README.md) · [Console web](../ADMIN.md) · [Backup e restauração](../../deploy/README.md#backup-restore-upgrade) · [Desenvolvimento, testes e publicação](../../README.md#development) · [Histórico de alterações](../../CHANGELOG.md) · [Como contribuir](../../CONTRIBUTING.md) · [Segurança](../../SECURITY.md) · [Código-fonte](https://github.com/jstar0/soseek)

## Licença

Copyright (C) 2026 King Star. O soseek é software livre sob a [Licença Pública Geral Affero GNU, versão 3](../../LICENSE). Você pode usar, modificar e vender o software. Se você distribuir o software ou der a outras pessoas acesso pela rede a uma versão modificada por você, deverá oferecer a elas o código-fonte sob a mesma licença.

<sub>Todas as marcas pertencem aos respectivos titulares. O soseek é um projeto independente de código aberto, sem vínculo com os provedores dos serviços compatíveis nem endosso deles.</sub>
