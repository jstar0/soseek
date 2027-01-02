<h1 align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/sources-dark.webp">
  <img src="../images/sources-light.webp" width="100%" alt="soseek">
</picture>
</h1>

<p align="center"><strong>여러 서비스에서 동시에 검색하고, 필요한 대목을 에이전트에 전달하세요.</strong></p>

<p align="center">
  <a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/jstar0/soseek/releases"><img src="https://img.shields.io/github/v/release/jstar0/soseek?label=soseek" alt="soseek"></a>
  <a href="../getting-started.md"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-545863" alt="macOS, Linux, Windows"></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/AGPL--3.0-545863" alt="AGPL-3.0"></a>
</p>

<p align="center"><a href="https://soseek.jstar0.com/en/">공식 사이트</a>　·　<a href="#start">빠른 시작</a>　·　<a href="../README.md">문서</a>　·　<a href="https://soseek.jstar0.com/en/#film">35초 데모 보기(영어)</a></p>

<p align="center"><sub><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="../../docs/i18n/README.zh-TW.md">繁體中文</a> · <a href="../../docs/i18n/README.ja.md">日本語</a> · <b>한국어</b> · <a href="../../docs/i18n/README.fr.md">Français</a> · <a href="../../docs/i18n/README.de.md">Deutsch</a> · <a href="../../docs/i18n/README.es.md">Español</a> · <a href="../../docs/i18n/README.pt-BR.md">Português do Brasil</a></sub></p>

soseek은 Claude Code, Codex 등에서 쓸 수 있는 명령줄 도구와 스킬을 제공합니다. 검색하거나 페이지를 읽는 데는 별도 모델이 필요 없습니다. 조사용 모델을 연결하면 질문 전체를 맡기고 출처가 달린 답변을 받을 수 있습니다.

<a name="start"></a>

## 빠른 시작

아래 문장을 내 컴퓨터에서 명령을 실행할 수 있는 에이전트에 보내세요.

```text
아래 안내에 따라 soseek을 설치하고, 시험 삼아 검색을 한 번 해 줘.
https://soseek.jstar0.com/install.md
```

가입 없이 시작할 수 있습니다. 기본 설정에서는 요청을 처리하는 Exa, Tavily 또는 Firecrawl에 검색어와 페이지 URL이 전달됩니다. API 키 없이 쓸 때는 IP 주소별 이용 한도가 있습니다. [개인정보와 비용](../privacy.md) · [API 키 받기](../KEYS.md)

<details>
<summary>직접 설치하기</summary>

**macOS / Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

새 터미널에서 스킬을 설치하고 검색을 설정하세요. API 키는 본인 컴퓨터에서 입력하세요.

```sh
soseek skill install
soseek setup
```

키 없이 쓰는 기능을 끄려면 `soseek setup` 대신 `soseek setup --no-keyless`를 실행하세요.

[설치, 업데이트, 제거](../getting-started.md) · [문제 해결](../troubleshooting.md)

</details>

**새 대화에서 사용해 보기**

> soseek으로 Go의 HTTP 클라이언트에 기본 시간 제한이 있는지 알아봐 줘. 공식 문서를 인용하고 링크를 붙여 줘.

[에이전트 사용 예제](../examples.md) · [서비스와 모델](../PROVIDERS.md)

## 질문에서 출처까지

<div align="center"><video src="https://github.com/user-attachments/assets/4f33106c-e51e-482d-8c1f-f337b704bf1f" controls></video></div>

<p align="center"><sub><a href="https://soseek.jstar0.com/en/#film">35초 데모 보기(영어)</a><br>세션마다 질문을 5개씩 했을 때 <code>soseek answer</code>를 쓰면 Claude Code의 컨텍스트에 추가된 토큰 수의 중앙값이 내장 웹 도구를 쓸 때보다 68% 낮았습니다. <a href="../../evals/COMPARISON.md">측정 방법</a></sub></p>

### 여러 서비스에서 검색하기

검색 서비스를 하나 선택하거나 여러 곳에 동시에 질의할 수 있습니다. soseek은 각 서비스의 순위를 종합해 결과를 정렬하고 같은 페이지는 한 번만 표시합니다. 이 예에서는 두 서비스가 같은 페이지를 찾았습니다.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/search-dark.webp">
  <img src="../images/search-light.webp" width="100%" alt="세 서비스가 각각 결과를 8개씩 반환했다. 중복 결과 하나를 합치고 서로 다른 페이지 23개가 남았다.">
</picture>

<sub>세 서비스가 각각 결과를 8개씩 반환했다. 중복 결과 하나를 합치고 서로 다른 페이지 23개가 남았다. 여러 서비스에서 동시에 검색하면 가장 느린 곳이 응답할 때까지 기다리게 됩니다. 이용량은 검색에 사용한 서비스별로 집계됩니다.</sub>

### 필요한 대목만 읽기

SQLite의 WAL 모드에서는 읽기와 쓰기를 동시에 할 수 있을까요? 이 예에서 soseek은 답이 담긴 대목을 해당 절의 제목과 함께 가져왔습니다.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/passage-dark.webp">
  <img src="../images/passage-light.webp" width="100%" alt="약 32,000자의 SQLite 문서에서 동시 읽기와 쓰기에 관한 대목을 포함해 2,277자를 반환했다.">
</picture>

<sub>약 32,000자의 SQLite 문서에서 동시 읽기와 쓰기에 관한 대목을 포함해 2,277자를 반환했다. 2026년 12월 사례입니다. 반환하는 분량은 페이지와 질문에 따라 달라집니다. <a href="https://sqlite.org/wal.html#concurrency">SQLite § 2.2</a></sub>

### 답변의 근거를 원문에서 확인하기

조사용 모델을 연결하면 soseek이 검색, 문서 읽기, 출처 비교를 맡습니다. 인용 링크를 열어 원문의 표현을 확인할 수 있습니다.

<a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="에이전트가 세 곳의 1차 자료를 바탕으로 비밀번호 정책을 확인하는 모습 답변에 웹사이트 세 곳이 인용되어 있다. 잉크 방울 하나가 출처 하나를 나타낸다."></a>

<details>
<summary>새 대화에서 사용해 보기</summary>

> soseek으로 SQLite 공식 문서와 다른 출처를 비교해 줘. WAL 모드에서 두 작업이 같은 데이터베이스에 동시에 쓸 수 있어?

**조사용 모델이 필요합니다**

> 작은 작업 큐에서 어떤 장애 상황을 테스트해야 할지 soseek으로 조사해 줘. 추천하는 항목마다 출처를 달아 줘.

[에이전트 사용 예제](../examples.md)

</details>

## 컨텍스트는 얼마나 늘어날까요?

Claude Code와 Sonnet을 사용해 한 세션에서 질문을 5개 연달아 했습니다. 아래 수치는 스킬을 불러오는 데 드는 토큰을 포함해, Claude Code의 컨텍스트에 추가된 토큰 수의 중앙값입니다.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/context-dark.webp">
  <img src="../images/context-light.webp" width="100%" alt="세션당 추가 토큰은 내장 웹 도구가 14,413개, 검색과 읽기가 6,678개, answer에 조사를 맡겼을 때가 4,655개였다.">
</picture>

| | 세션당 추가 토큰 | 질문당 소요 시간 중앙값 |
|---|---:|---:|
| 내장 웹 도구 | 14,413 | 11초 |
| `search` + `read` | 6,678 (−54%) | 6초 |
| `answer` | 4,655 (−68%) | 35초 |

한 세션에 질문을 하나씩 했을 때 추가 토큰 수의 중앙값은 내장 웹 도구가 1,555개, 검색과 읽기가 1,724개였습니다. answer 수치에는 별도로 구동한 조사용 모델의 토큰과 비용이 포함되지 않습니다.

[측정 방법](../../evals/COMPARISON.md) · [한 곳에서 검색할 때와 여러 곳에서 검색할 때 비교](../../evals/COMBINED.md)

## 출처와 비용 확인하기

`soseek open`을 실행하면 에이전트가 무엇을 조사했고, 어떤 서비스를 썼으며, 각 서비스에서 얼마를 청구했는지 볼 수 있습니다. 화면은 예시 데이터입니다.

<a href="../ADMIN.md">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/ui/spending-en-dark.webp">
  <img src="../images/ui/spending-en-light.webp" width="100%" alt="출처와 비용 확인하기">
</picture>
</a>

## 더 보기

[문서](../README.md) · [설치, 업데이트, 제거](../getting-started.md) · [문제 해결](../troubleshooting.md) · [개인정보와 비용](../privacy.md) · [직접 호스팅하기](../../deploy/README.md) · [기여 방법](../../CONTRIBUTING.md) · [보안](../../SECURITY.md)

관련 문서는 영어로 제공됩니다.

<details>
<summary>라이선스</summary>

Copyright (C) 2026 King Star. soseek은 [GNU Affero General Public License 버전 3](../../LICENSE)에 따라 배포되는 자유 소프트웨어입니다. 사용, 수정, 판매할 수 있습니다. 다른 사람에게 배포하거나 수정한 버전을 네트워크를 통해 다른 사람이 사용하도록 제공할 경우, 같은 라이선스에 따라 소스 코드를 제공해야 합니다.

</details>

<sub>데모에는 NIST와 FTC의 자료(미국 퍼블릭 도메인), 영국 NCSC의 자료(Open Government Licence v3.0)를 인용했습니다. soseek은 독립 프로젝트이며 각 기관이나 서비스 제공업체와 제휴 관계가 없습니다. <a href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/">OGL v3.0</a></sub>
