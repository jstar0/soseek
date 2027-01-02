<h1 align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/sources-dark.webp">
  <img src="../images/sources-light.webp" width="100%" alt="soseek">
</picture>
</h1>

<p align="center"><strong>Durchsuche mehrere Dienste gleichzeitig. Dein Agent bekommt die passenden Textstellen zurück.</strong></p>

<p align="center">
  <a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/jstar0/soseek/releases"><img src="https://img.shields.io/github/v/release/jstar0/soseek?label=soseek" alt="soseek"></a>
  <a href="../getting-started.md"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-545863" alt="macOS, Linux, Windows"></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/AGPL--3.0-545863" alt="AGPL-3.0"></a>
</p>

<p align="center"><a href="https://soseek.jstar0.com/en/">Website</a>　·　<a href="#start">Schnellstart</a>　·　<a href="../README.md">Dokumentation</a>　·　<a href="https://soseek.jstar0.com/en/#film">35-Sekunden-Demo ansehen</a></p>

<p align="center"><sub><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="../../docs/i18n/README.zh-TW.md">繁體中文</a> · <a href="../../docs/i18n/README.ja.md">日本語</a> · <a href="../../docs/i18n/README.ko.md">한국어</a> · <a href="../../docs/i18n/README.fr.md">Français</a> · <b>Deutsch</b> · <a href="../../docs/i18n/README.es.md">Español</a> · <a href="../../docs/i18n/README.pt-BR.md">Português do Brasil</a></sub></p>

soseek stellt Claude Code, Codex und anderen Agenten ein Kommandozeilenprogramm und einen Skill bereit. Für die Suche und das Lesen von Webseiten ist kein zusätzliches Modell nötig. Mit einem eingebundenen Modell kannst du eine ganze Frage zur Recherche übergeben und erhältst eine Antwort mit Quellen.

<a name="start"></a>

## Schnellstart

Schick diesen Auftrag an einen Agenten, der auf deinem Rechner Befehle ausführen kann.

```text
Installiere soseek nach dieser Anleitung und probiere eine Suche aus.
https://soseek.jstar0.com/install.md
```

Du kannst ohne Anmeldung loslegen. Standardmäßig erhält Exa, Tavily oder Firecrawl die Suchanfragen und URLs, die der jeweilige Dienst verarbeitet. Der kostenlose Zugang ist pro IP-Adresse begrenzt. [Datenschutz und Kosten](../privacy.md) · [API-Schlüssel erhalten](../KEYS.md)

<details>
<summary>Selbst installieren</summary>

**macOS / Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

Öffne ein neues Terminal, installiere den Skill und richte die Suche ein. Gib API-Schlüssel nur auf deinem Rechner ein.

```sh
soseek skill install
soseek setup
```

Um den Zugang ohne API-Schlüssel zu überspringen, ersetze `soseek setup` durch `soseek setup --no-keyless`.

[Installieren, aktualisieren und deinstallieren](../getting-started.md) · [Fehlerbehebung](../troubleshooting.md)

</details>

**In einem neuen Chat ausprobieren**

> Prüfe mit soseek das Standardzeitlimit des HTTP-Clients von Go. Zitiere die offizielle Dokumentation und verlinke sie.

[Beispiele für Agenten](../examples.md) · [Suchdienste und Modelle](../PROVIDERS.md)

## Von der Frage zur Quelle

<div align="center"><video src="https://github.com/user-attachments/assets/4f33106c-e51e-482d-8c1f-f337b704bf1f" controls></video></div>

<p align="center"><sub><a href="https://soseek.jstar0.com/en/#film">35-Sekunden-Demo ansehen</a><br>Bei fünf Fragen pro Sitzung kamen mit <code>soseek answer</code> im Median 68 % weniger Tokens zum Kontext von Claude Code hinzu als mit den integrierten Webtools. <a href="../../evals/COMPARISON.md">Testaufbau</a></sub></p>

### Mehrere Dienste durchsuchen

Wähle einen Suchdienst oder frage mehrere parallel ab. soseek führt die Ranglisten zusammen und listet jede Seite nur einmal. Bei dieser Suche fanden zwei Dienste dieselbe Seite.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/search-dark.webp">
  <img src="../images/search-light.webp" width="100%" alt="Drei Suchdienste lieferten je acht Treffer. Nach dem Zusammenführen eines Duplikats blieben 23 verschiedene Seiten.">
</picture>

<sub>Drei Suchdienste lieferten je acht Treffer. Nach dem Zusammenführen eines Duplikats blieben 23 verschiedene Seiten. Bei einer parallelen Suche bestimmt der langsamste Dienst die Wartezeit. Jede Abfrage zählt zum Kontingent des jeweiligen Dienstes.</sub>

### Den entscheidenden Abschnitt lesen

Können in SQLite im WAL-Modus ein Lese- und ein Schreibvorgang gleichzeitig laufen? In diesem Beispiel gab soseek die passende Textstelle samt Abschnittsüberschrift zurück.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/passage-dark.webp">
  <img src="../images/passage-light.webp" width="100%" alt="Aus rund 32.000 Zeichen SQLite-Dokumentation gab soseek 2.277 Zeichen zurück, darunter den Abschnitt zum gleichzeitigen Lesen und Schreiben.">
</picture>

<sub>Aus rund 32.000 Zeichen SQLite-Dokumentation gab soseek 2.277 Zeichen zurück, darunter den Abschnitt zum gleichzeitigen Lesen und Schreiben. Beispiel aus dem Dezember 2026. Wie viel Text soseek zurückgibt, hängt von der Seite und der Frage ab. <a href="https://sqlite.org/wal.html#concurrency">SQLite § 2.2</a></sub>

### Die Antwort an der Quelle prüfen

Mit einem eingebundenen Recherchemodell kann soseek für dich suchen, Seiten lesen und Quellen vergleichen. Folge einer Quellenangabe, um den Originalwortlaut zu prüfen.

<a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="Ein Agent prüft eine Passwortregel anhand von drei Primärquellen. Die Antwort zitiert drei Websites. Jeder Tropfen steht für eine Quelle."></a>

<details>
<summary>In einem neuen Chat ausprobieren</summary>

> Vergleiche mit soseek die SQLite-Dokumentation mit einer zweiten Quelle. Können zwei Prozesse gleichzeitig in dieselbe SQLite-Datenbank im WAL-Modus schreiben?

**Benötigt ein Recherchemodell**

> Recherchiere mit soseek, welche Fehlerfälle man bei einer kleinen Aufgabenwarteschlange testen sollte. Gib für jede Empfehlung eine Quelle an.

[Beispiele für Agenten](../examples.md)

</details>

## Wie viel Kontext belegt soseek?

In einem Test mit Claude Code und Sonnet stellten wir fünf Fragen in derselben Sitzung. Gezeigt wird der Median der Token, die zum Kontext von Claude Code hinzukamen, einschließlich der Token zum Laden des Skills.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/context-dark.webp">
  <img src="../images/context-light.webp" width="100%" alt="Die integrierten Webwerkzeuge fügten pro Sitzung 14.413 Token hinzu. Suche und Lesen mit soseek fügten 6.678 hinzu. Die Recherche mit answer fügte 4.655 hinzu.">
</picture>

| | Token pro Sitzung | Median der Zeit pro Frage |
|---|---:|---:|
| Integrierte Webwerkzeuge | 14,413 | 11 s |
| `search` + `read` | 6,678 (−54%) | 6 s |
| `answer` | 4,655 (−68%) | 35 s |

Bei einer Frage pro Sitzung kamen mit den integrierten Webwerkzeugen im Median weniger Token hinzu als mit Suche und Lesen über soseek (1.555 gegenüber 1.724). Die Werte für answer lassen Token und Gebühren des separaten Recherchemodells außen vor.

[Testaufbau](../../evals/COMPARISON.md) · [Ein Suchdienst oder mehrere?](../../evals/COMBINED.md)

## Quellen und Kosten prüfen

Mit `soseek open` siehst du, was dein Agent nachgeschlagen hat, welche Dienste er verwendet hat und was sie berechnet haben. Der Screenshot zeigt Beispieldaten.

<a href="../ADMIN.md">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/ui/spending-en-dark.webp">
  <img src="../images/ui/spending-en-light.webp" width="100%" alt="Quellen und Kosten prüfen">
</picture>
</a>

## Weitere Informationen

[Dokumentation](../README.md) · [Installieren, aktualisieren und deinstallieren](../getting-started.md) · [Fehlerbehebung](../troubleshooting.md) · [Datenschutz und Kosten](../privacy.md) · [Selbst hosten](../../deploy/README.md) · [Mitwirken](../../CONTRIBUTING.md) · [Sicherheit](../../SECURITY.md)

Die weiterführende Dokumentation ist auf Englisch verfügbar.

<details>
<summary>Lizenz</summary>

Copyright (C) 2026 King Star. soseek ist freie Software unter der [GNU Affero General Public License, Version 3](../../LICENSE). Du darfst sie nutzen, ändern und verkaufen. Wenn du sie weitergibst oder anderen die Nutzung einer von dir geänderten Version über ein Netzwerk ermöglichst, musst du ihnen den Quellcode unter derselben Lizenz anbieten.

</details>

<sub>Die Demo zitiert das NIST und die FTC (in den USA gemeinfrei) sowie das britische NCSC (Open Government Licence v3.0). soseek ist ein unabhängiges Projekt und steht mit diesen Organisationen und den Suchdiensten in keiner Verbindung. <a href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/">OGL v3.0</a></sub>
