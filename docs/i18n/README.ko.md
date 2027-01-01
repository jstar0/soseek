<h1 align="center">soseek</h1>

<p align="center"><strong>AI 에이전트를 위한 통합 웹 검색</strong></p>

<p align="center"><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <a href="README.ja.md">日本語</a> · <strong>한국어</strong> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.pt-BR.md">Português do Brasil</a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/">공식 사이트(영어)</a> ·
  <a href="#빠른-시작">빠른 시작</a> ·
  <a href="#에이전트-설정">에이전트 설정</a> ·
  <a href="../PROVIDERS.md">지원 서비스(영어)</a> ·
  <a href="https://github.com/jstar0/soseek/releases">릴리스</a>
</p>

<p align="center"><a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg" alt="CI 상태"></a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="에이전트가 “사용자에게 90일마다 비밀번호를 변경하도록 요구해야 하나요?”라고 묻습니다. soseek은 “아니요”라고 답하며 FTC, NIST, 영국 NCSC의 원문을 인용합니다."></a><br>
  <a href="https://soseek.jstar0.com/en/#film">▶ 35초 데모 보기(영어)</a>
</p>

에이전트는 검색 서비스 하나를 지정하거나 여러 서비스에서 동시에 검색할 수 있습니다. soseek은 각 서비스의 결과를 모아 순위를 다시 매기고 같은 페이지는 한 번만 표시합니다. 서비스를 추가하면 스킬을 업데이트하지 않아도 에이전트가 CLI로 새 서비스의 옵션을 확인할 수 있습니다.

설정값을 확인할 때는 문서에서 관련된 부분만 읽으면 됩니다. 모델을 연결하면 조사 전체를 soseek에 맡길 수도 있습니다. 출처가 표시된 답변을 받으므로 에이전트의 컨텍스트에 웹페이지 전문을 넣을 필요가 없습니다.

## 빠른 시작

다음 문장을 Claude Code, Codex 또는 내 컴퓨터에서 명령을 실행할 수 있는 다른 에이전트에게 보내세요.

> https://soseek.jstar0.com/install.md 의 안내에 따라 soseek을 설치하고 시험 삼아 한 번 검색해 줘.

에이전트가 CLI와 스킬을 설치하고 검색 서비스를 설정한 뒤, 직접 검색한 결과를 보여 줍니다.

계정을 만들지 않아도 바로 검색할 수 있습니다. 기본적으로 API 키 없이 Exa, Tavily, Firecrawl을 사용할 수 있습니다. 검색어와 읽을 페이지의 URL은 요청을 처리하는 서비스로 전송됩니다. 한 곳에서 요청을 거절하면 soseek이 다음 서비스를 시도합니다.

각 서비스는 IP 주소별로 사용량을 제한합니다. VPN, 프록시, 데이터 센터에서 보낸 키 없는 요청은 거절되기도 합니다. 더 많이 검색하려면 [무료 API 키를 받아](../KEYS.md) `soseek setup`으로 추가하세요. 키는 내 컴퓨터에서 열리는 설정 페이지에 붙여 넣고, 대화창에는 입력하지 마세요.

### 직접 설치하기

에이전트가 명령을 실행하는 환경에서 설치하세요.

**macOS 및 Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

`soseek` 명령을 찾을 수 없다면 macOS와 Linux에서는 `PATH`에 `~/.local/bin`이 포함되어 있는지 확인하세요. Windows에서는 터미널을 다시 여세요.

스킬을 설치하고 검색 설정 페이지를 엽니다.

```sh
soseek skill install
soseek setup
```

키를 비워 둔 채로 바로 검색해 볼 수 있습니다.

```sh
soseek search "Go HTTP client timeout"
```

키 없는 사용을 끄려면 `soseek setup --no-keyless`를 실행한 뒤 자신의 키를 추가하세요. 팀에서 이미 soseek을 운영 중이라면 CLI와 스킬을 설치하고 [서버에 연결하세요](#서버-연결).

## 에이전트 설정

새 세션을 열고 이렇게 질문해 보세요.

> soseek을 사용해서 Go의 HTTP 클라이언트에 기본 시간 제한이 설정되어 있는지 확인해 줘. 공식 문서를 인용해 줘.

[soseek 스킬](../../skills/soseek/SKILL.md)에는 검색 서비스를 고르고, 페이지를 읽고, 출처를 확인하는 방법이 담겨 있습니다. 검색과 페이지 읽기에는 별도 모델이 필요하지 않습니다. soseek이 직접 자료를 조사해 출처가 있는 답변을 쓰게 하려면 [모델을 연결하세요](#모델-연결).

`soseek skill install`은 내 컴퓨터에서 Claude Code, Codex 등 호환되는 에이전트의 스킬 디렉터리를 찾습니다. 에이전트가 다른 디렉터리를 쓴다면 직접 지정하세요.

```sh
soseek skill install --dir PATH_TO_SKILLS
```

`PATH_TO_SKILLS`를 에이전트가 스킬을 보관하는 디렉터리로 바꾸세요. soseek을 업데이트한 뒤 `soseek skill install`을 다시 실행하면 스킬도 업데이트됩니다.

나중에 검색 서비스를 추가해도 에이전트가 CLI로 사용법을 확인하므로 스킬을 다시 설치할 필요가 없습니다.

## 검색 서비스 선택

기본적으로 직접 키를 추가한 서비스를 먼저 쓰고, 그 안에서는 추가한 순서를 따릅니다. 키 거부, 할당량 소진, 시간 초과 등으로 요청이 실패하면 다음 서비스를 시도하고 어느 서비스가 응답했는지 알려 줍니다. `--provider`로 한 곳을 지정하면 해당 서비스의 고유 옵션을 쓸 수 있고, 실패해도 다른 서비스로 전환하지 않습니다.

더 많은 자료를 찾으려면 여러 서비스를 함께 검색해 보세요. 여기서는 Exa와 Tavily를 사용합니다.

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
```

각 서비스의 검색 순위를 바탕으로 결과를 다시 정렬합니다. 여러 곳에서 찾은 페이지는 한 번만 표시하고 해당 서비스 이름을 함께 보여 줍니다. 일부 서비스에서 오류가 발생해도 나머지 결과와 함께 어느 서비스에서 실패했는지 알려 줍니다.

`--providers all`을 쓰면 최대 여섯 곳을 동시에 검색합니다. 가장 느린 서비스가 응답할 때까지 기다리며 각 서비스의 요금이 모두 예산에 반영됩니다. Grok 외에 사용할 수 있는 서비스가 두 곳 이상이면 Grok은 제외됩니다. 포함하려면 `--providers exa,tavily,grok`처럼 이름을 지정하세요.

```sh
soseek search "Go HTTP client timeout" --providers all
```

`soseek local`로 로컬 설정을 확인할 수 있습니다. Exa, Tavily, Firecrawl, Serper, Brave, SearXNG, Jina, Grok의 설정이 기본으로 제공됩니다. 페이지 읽기와 조사 등 서비스별 지원 기능은 [검색 서비스와 모델](../PROVIDERS.md)을 참고하세요.

기본 제공 설정은 계속 추가할 예정입니다. 호환되는 JSON API가 있다면 지금도 [JSON 파일 하나로 서비스를 추가](../PROVIDERS.md#add-another-service-without-code)할 수 있습니다. `about`에 ‘팀 업무 매뉴얼’처럼 검색 대상을 적어 두면 에이전트가 서비스를 고를 때 참고할 수 있습니다.

## 웹페이지 읽기

주소를 알고 있다면 `--about`으로 찾는 내용을 지정하세요. 일치하는 단락과 관련 섹션 제목을 돌려줍니다. 단어를 대조하므로 원문과 같은 언어로 적어 주세요.

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

## 모델 연결

여러 번 검색해야 하는 질문에는 도구 호출을 지원하는 OpenAI 호환 모델을 연결할 수 있습니다. 아래는 OpenRouter를 쓰는 예입니다. `MODEL`을 모델 이름으로 바꾸세요. [내 컴퓨터에서 실행하는 모델](../PROVIDERS.md#research-models)도 사용할 수 있습니다.

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "What failure modes should a small job service test?"
```

`research`는 모델이 수집한 자료를 반환합니다. `answer`는 출처 번호를 단 답변까지 작성합니다. `--providers all`을 쓰면 첫 검색은 여러 서비스에서 동시에 진행하고 이후에는 모델이 추가로 조사할 내용을 결정합니다.

## 성능 측정

### 여러 검색 서비스를 함께 쓰면 언제 도움이 될까요?

여러 서비스를 함께 검색하면 질문마다 어느 서비스가 가장 적합할지 미리 판단할 필요가 없습니다. 이번 테스트에서는 한 질문에서 여러 가지를 물었을 때 가장 도움이 됐습니다.

네 가지 이상을 한꺼번에 묻는 질문 33개에서 세 서비스를 함께 쓰면 미리 정한 사실 **172개 중 148개**를 찾았습니다. A는 144개, B는 137개, C는 120개를 찾았습니다. 나머지 비교적 간단한 질문 75개에서는 세 서비스를 함께 써서 114개 중 112개를 찾았고, 이는 B만 사용했을 때보다 하나 적었습니다.

| 검색 서비스 | 필요한 사실을 모두 찾은 질문 | 찾은 사실 수 | 페이지 수 | 소요 시간 |
| --- | ---: | ---: | ---: | ---: |
| A | 92/108 | 254/286 | 7 | 0.63초 |
| B | 87/108 | 250/286 | 8 | 0.46초 |
| C | 70/108 | 221/286 | 8 | 0.68초 |
| A, B, C | 93/108 | 260/286 | 20 | 1.13초 |

페이지 수와 소요 시간은 질문당 중앙값입니다. 네 가지 방식 모두 기본적으로 상위 5개 결과까지 표시하며, 에이전트에 전달한 텍스트의 양은 비슷했습니다. 여러 서비스를 함께 쓰면 각 서비스의 이용료가 합산됩니다.

soseek 개선에 사용한 적이 없는 질문 20개에서는 세 서비스를 함께 쓴 경우와 A만 쓴 경우 모두 사실 65개 중 58개를 찾았습니다. 필요한 사실을 모두 찾은 질문은 A만 썼을 때 17개, 세 서비스를 함께 썼을 때 15개였습니다.

에이전트에 전달한 텍스트에 필요한 사실이 포함되어 있는지 확인했습니다. 에이전트의 최종 답변이 맞았는지는 평가하지 않았습니다. 각 방식으로 질문당 한 번씩 검색했습니다. [측정 방법과 데이터](../../evals/COMBINED.md)

### Claude Code의 컨텍스트는 얼마나 늘어났을까요?

한 세션에서 질문을 5개 연달아 했을 때 Claude Code의 컨텍스트에 추가된 토큰 수의 중앙값은 내장 웹 도구를 사용할 때보다 `soseek answer`에서 **68%**, `soseek search`와 `read`에서 **54%** 적었습니다. 두 수치 모두 세션마다 soseek 스킬을 한 번 불러오는 데 사용한 약 619토큰을 포함합니다.

| 방법 | 세션당 추가 토큰 수 중앙값 | 세션당 최댓값 | 질문당 소요 시간 중앙값 | 검사를 통과한 답변 |
| --- | ---: | ---: | ---: | ---: |
| `soseek answer` | 4,655 | 6,756 | 35초 | 80/80 |
| `soseek search`와 `read` | 6,678 | 9,174 | 6초 | 80/80 |
| 내장 웹 도구 | 14,413 | 21,661 | 11초 | 80/80 |

세션당 질문을 하나씩 했을 때 `search`와 `read`의 추가 토큰 수는 내장 도구와 비교해 중앙값은 더 컸지만(1,724 대 1,555), 평균은 더 작았습니다(1,911 대 2,243). 새 세션을 시작할 때마다 스킬을 다시 불러옵니다.

Claude Code와 Sonnet으로 soseek 개선에 사용한 적이 없는 질문 20개를 네 차례 테스트했습니다. 자동 검사는 미리 정한 사실만 확인했습니다. 표의 수치는 Claude Code 자체의 컨텍스트 증가량이며, `soseek answer`가 사용하는 리서치 모델의 토큰은 제외했습니다.

12월 24일에 소프트웨어 관련 질문 13개로 진행한 이전 테스트에는 스킬을 불러오는 데 사용한 토큰이 포함되지 않았습니다. [측정 방법과 데이터](../../evals/COMPARISON.md)

## 검색 기록과 비용

웹 콘솔에서 직접 검색하거나 페이지를 읽고 질문할 수 있습니다. 지난 작업을 열면 출처와 함께 에이전트가 단계별로 사용한 서비스, 소요 시간, 비용을 확인할 수 있습니다.

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/console-dark.webp">
  <img alt="웹 콘솔에 표시된 답변과 출처. 잉크 방울 하나가 인용한 웹사이트 한 곳을 나타냅니다." src="../images/console-light.webp">
</picture>

<sub>예시 데이터입니다. 공유 서버의 콘솔을 열려면 관리자 권한이 필요합니다.</sub>

## 실행 환경과 비용 관리

- **내 컴퓨터** — CLI가 필요할 때 로컬 서비스를 시작합니다. 루프백 주소에서만 연결을 받으며 10분간 유휴 상태가 지속되면 종료됩니다. 설정과 키는 `~/.config/soseek`에, 작업과 결과는 `~/.local/state/soseek`에 저장됩니다.
- **팀 서버** — [`soseekd`를 직접 운영](../../deploy/README.md)하면 팀원이나 여러 컴퓨터가 함께 사용할 수 있습니다. 사용자마다 토큰과 예산이 따로 있고 서비스 키는 서버에서 보관합니다.
- **비용 한도** — 작업별 예산과 일일 예산을 적용합니다. 서비스에서 보고한 금액, 추정 금액, 청구액이 확정될 때까지 확보해 둔 금액을 구분합니다. 최종 요금은 서비스 제공업체의 청구서를 확인하세요.
- **작업 복구** — 연결이 끊기면 작업 ID로 결과를 조회하세요. 제출 후 응답을 받지 못했다면 CLI 안내에 따라 원래 요청을 복구하세요. 저장된 페이지는 서비스를 다시 호출하지 않고 읽을 수 있습니다. [일부 결과는 잠시만 보관합니다](../PROVIDERS.md#results-that-are-not-kept).

## 서버 연결

관리자에게 서버 주소와 개인 액세스 토큰을 받으세요. 예시 주소를 바꾼 뒤 안내에 따라 토큰을 입력하세요. 입력한 토큰은 화면에 표시되지 않습니다. `doctor`는 유료 서비스를 호출하지 않고 접근 권한을 확인합니다.

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

원격 서버에는 HTTPS가 필요합니다. HTTP는 `localhost` 또는 `http://127.0.0.1:8080` 같은 루프백 IP 주소에만 허용됩니다. 로컬 서비스도 설정했다면 `soseek local on`으로 전환하고 `soseek local off`로 서버에 돌아갈 수 있습니다.

## 소스에서 빌드하기

Go 1.27.1 이상이 필요합니다. 웹 콘솔을 포함하려면 Node.js 24+와 pnpm을 설치하고 웹부터 빌드하세요. `soseekd`는 서버를 운영할 때만 필요합니다.

```sh
./scripts/build-web.sh   # optional web console
go build -trimpath -o ./bin/soseek ./cmd/soseek
go build -trimpath -o ./bin/soseekd ./cmd/soseekd   # only for a server

mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

`$HOME/.local/bin`이 `PATH`에 있는지 확인하거나 `./bin/soseek`을 직접 실행하세요. [설치 스크립트](../../scripts/install.sh)는 배포된 릴리스를 내려받아 체크섬을 검증합니다.

## 관련 문서

아래 문서는 영어로 제공됩니다.

[고급 CLI 예제](../../README.md#cli-examples) · [명령어 안내](../USAGE.md) · [API 키](../KEYS.md) · [검색 서비스와 모델](../PROVIDERS.md) · [비용과 복구](../COSTS-AND-RECOVERY.md) · [직접 호스팅하기](../../deploy/README.md) · [웹 콘솔](../ADMIN.md) · [백업과 복원](../../deploy/README.md#backup-restore-upgrade) · [개발·테스트·배포](../../README.md#development) · [변경 내역](../../CHANGELOG.md) · [기여 방법](../../CONTRIBUTING.md) · [보안](../../SECURITY.md) · [소스 코드](https://github.com/jstar0/soseek)

## 라이선스

Copyright (C) 2026 King Star. soseek은 [GNU Affero General Public License 버전 3](../../LICENSE)에 따라 배포되는 자유 소프트웨어입니다. 사용, 수정, 판매할 수 있습니다. 다른 사람에게 배포하거나 수정한 버전을 네트워크를 통해 다른 사람이 사용하도록 제공할 경우, 같은 라이선스에 따라 소스 코드를 제공해야 합니다.

<sub>모든 상표는 각 권리자의 소유입니다. soseek은 독립적인 오픈 소스 프로젝트로, 지원하는 서비스 제공업체와 제휴 관계가 없으며 해당 업체의 보증을 받지 않습니다.</sub>
