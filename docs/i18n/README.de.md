<h1 align="center">soseek</h1>

<p align="center"><strong>Anbieterübergreifende Websuche für KI-Agenten</strong></p>

<p align="center"><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.fr.md">Français</a> · <strong>Deutsch</strong> · <a href="README.es.md">Español</a> · <a href="README.pt-BR.md">Português do Brasil</a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/">Website (Englisch)</a> ·
  <a href="#schnellstart">Schnellstart</a> ·
  <a href="#agenten-einrichten">Agenten einrichten</a> ·
  <a href="../PROVIDERS.md">Anbieter (Englisch)</a> ·
  <a href="https://github.com/jstar0/soseek/releases">Releases</a>
</p>

<p align="center"><a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg" alt="Status der CI-Prüfungen"></a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="Ein Agent fragt: „Sollen wir alle 90 Tage einen Passwortwechsel vorschreiben?“ soseek antwortet mit „Nein“ und zitiert die FTC, das NIST und das britische NCSC."></a><br>
  <a href="https://soseek.jstar0.com/en/#film">▶ Demo ansehen (35 Sekunden, Englisch)</a>
</p>

Dein Agent kann einen Suchdienst auswählen oder mehrere gleichzeitig abfragen. soseek führt die Treffer zusammen, sortiert sie neu und zeigt jede Seite nur einmal an. Wenn du einen Dienst hinzufügst, kann dein Agent dessen Optionen über die Kommandozeile abrufen. Der Skill bleibt unverändert.

Um eine Einstellung nachzuschlagen, kann der Agent gezielt die passenden Abschnitte der Dokumentation lesen. Bindest du ein Modell ein, kann der Agent die gesamte Recherche an soseek übergeben. Er erhält eine Antwort mit Quellenangaben, ohne ganze Webseiten in seinen Kontext laden zu müssen.

## Schnellstart

Schick diesen Auftrag an Claude Code, Codex oder einen anderen Agenten, der auf deinem Rechner Befehle ausführen kann.

> Installiere soseek nach der Anleitung unter https://soseek.jstar0.com/install.md und probiere eine Suche aus.

Der Agent installiert das Kommandozeilenprogramm (CLI) und den Skill, richtet die Suche ein und zeigt dir ein erstes Ergebnis.

Du kannst ohne Konto lossuchen. Standardmäßig nutzt soseek Exa, Tavily und Firecrawl ohne API-Schlüssel. Jeder Dienst erhält die Suchanfragen und Seitenadressen, die er bearbeitet. Lehnt einer eine Anfrage ab, versucht soseek den nächsten.

Die Dienste begrenzen die Nutzung pro IP-Adresse. Aus VPNs, Proxys oder Rechenzentren nehmen manche ohne Schlüssel keine Anfragen an. Für mehr Suchanfragen kannst du dir einen [kostenlosen API-Schlüssel holen](../KEYS.md) und ihn mit `soseek setup` hinzufügen. Trag ihn auf der Einstellungsseite auf deinem Rechner ein, nicht im Chat.

### Selbst installieren

Führe die Befehle dort aus, wo auch dein Agent Befehle ausführt.

**macOS und Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

Falls die Shell `soseek` nicht findet, prüfe unter macOS oder Linux, ob `~/.local/bin` in `PATH` steht. Öffne unter Windows ein neues Terminal.

Installiere den Skill und öffne die Einstellungen für die Suche.

```sh
soseek skill install
soseek setup
```

Die Felder für API-Schlüssel kannst du leer lassen und gleich suchen.

```sh
soseek search "Go HTTP client timeout"
```

Ohne Schlüssel genutzte Dienste schaltest du mit `soseek setup --no-keyless` ab; danach fügst du deinen eigenen Schlüssel hinzu. Betreibt dein Team bereits soseek, installiere CLI und Skill und [verbinde dich mit dem Server](#mit-einem-server-verbinden).

## Agenten einrichten

Starte eine neue Sitzung und probiere diese Frage aus.

> Prüfe mit soseek, ob für den HTTP-Client von Go standardmäßig ein Zeitlimit gilt. Zitiere die offizielle Dokumentation.

Der [soseek-Skill](../../skills/soseek/SKILL.md) erklärt dem Agenten, wie er Suchdienste auswählt, Seiten liest und Quellen prüft. Zum Suchen und Lesen ist kein zusätzliches Modell nötig. Soll soseek selbst recherchieren und mit Quellenangaben antworten, [binde ein Modell ein](#ein-modell-einbinden).

`soseek skill install` sucht auf deinem Rechner nach den Skills-Verzeichnissen von Claude Code, Codex und anderen kompatiblen Agenten. Nutzt dein Agent ein anderes Verzeichnis, gib es an.

```sh
soseek skill install --dir PATH_TO_SKILLS
```

Ersetze `PATH_TO_SKILLS` durch das Verzeichnis, in dem dein Agent seine Skills ablegt. Führe `soseek skill install` nach jedem Update von soseek erneut aus, um auch den Skill zu aktualisieren.

Fügst du später einen Suchdienst hinzu, erfährt der Agent dessen Optionen über die CLI. Der Skill muss dafür nicht neu installiert werden.

## Suchdienste auswählen

Standardmäßig nutzt soseek zuerst Dienste mit deinem eigenen Schlüssel, ansonsten in der Reihenfolge, in der du sie hinzugefügt hast. Bei einem abgelehnten Schlüssel, einem erschöpften Kontingent, einem Timeout oder einem anderen Fehler fragt soseek den nächsten Dienst ab und zeigt an, welcher geantwortet hat. Mit `--provider` legst du dich für die Suche auf einen Dienst fest und kannst dessen spezielle Optionen nutzen. Bei einem Fehler wechselt soseek dann nicht den Dienst.

Für eine breitere Suche kannst du mehrere Dienste gleichzeitig abfragen, hier Exa und Tavily.

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
```

soseek sortiert die Seiten anhand ihrer Platzierungen in den einzelnen Trefferlisten. Taucht eine Seite mehrfach auf, erscheint sie einmal mit den Namen aller Dienste, die sie gefunden haben. Fällt ein Dienst aus, erhältst du die übrigen Treffer und einen Hinweis auf den Ausfall.

`--providers all` fragt bis zu sechs Dienste parallel ab. Die Suche wartet auf den langsamsten Dienst. Alle Gebühren zählen zum Budget. Sind mindestens zwei andere Suchdienste verfügbar, lässt soseek Grok aus. Um Grok einzubeziehen, gib den Namen ausdrücklich an, etwa mit `--providers exa,tavily,grok`.

```sh
soseek search "Go HTTP client timeout" --providers all
```

`soseek local` zeigt deine lokale Konfiguration. Für Exa, Tavily, Firecrawl, Serper, Brave, SearXNG, Jina und Grok gibt es Voreinstellungen. Unter [Dienste und Modelle](../PROVIDERS.md) siehst du, welche Dienste Seiten lesen oder Recherchen übernehmen können.

Weitere Voreinstellungen sind geplant. Dienste mit kompatibler JSON-API kannst du schon jetzt [über eine JSON-Datei hinzufügen](../PROVIDERS.md#add-another-service-without-code). Beschreibe unter `about`, was der Dienst durchsucht, etwa das Handbuch deines Teams. Das hilft dem Agenten bei der Auswahl.

## Eine Seite lesen

Kennst du die URL, gib mit `--about` an, wonach du suchst. soseek liefert passende Absätze und zugehörige Abschnittsüberschriften. Da soseek Wörter abgleicht, solltest du die Sprache der Seite verwenden.

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

## Ein Modell einbinden

Für Fragen, die mehrere Suchläufe erfordern, kannst du ein OpenAI-kompatibles Modell einbinden, das Werkzeuge aufrufen kann. Ersetze im Beispiel für OpenRouter `MODEL` durch den Modellnamen. Du kannst auch [ein Modell auf deinem Rechner verwenden](../PROVIDERS.md#research-models).

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "What failure modes should a small job service test?"
```

`research` liefert das gesammelte Material. `answer` ergänzt eine ausformulierte Antwort mit nummerierten Quellenangaben. Mit `--providers all` bezieht die erste Suche mehrere Dienste ein. Danach entscheidet das Modell, was es noch nachschlägt.

## Messergebnisse

### Wann lohnt es sich, mehrere Suchdienste abzufragen?

Wer mehrere Suchdienste gleichzeitig abfragt, muss sich nicht vorab entscheiden, welcher für die jeweilige Frage am besten geeignet ist. In unserem Test war die gemeinsame Suche besonders hilfreich, wenn eine Frage mehrere Einzelangaben verlangte.

Bei 33 Fragen mit jeweils mindestens vier gesuchten Fakten lieferten die drei Dienste zusammen **148 von 172 vorab festgelegten Fakten**. A lieferte 144, B 137 und C 120. Bei den übrigen 75 einfacheren Fragen lieferte die gemeinsame Suche 112 von 114 Fakten, einen weniger als B allein.

| Suchdienste | Fragen mit allen gesuchten Fakten | Gefundene Fakten | Gefundene Seiten | Dauer |
| --- | ---: | ---: | ---: | ---: |
| A | 92/108 | 254/286 | 7 | 0,63 s |
| B | 87/108 | 250/286 | 8 | 0,46 s |
| C | 70/108 | 221/286 | 8 | 0,68 s |
| A, B und C | 93/108 | 260/286 | 20 | 1,13 s |

Seitenzahl und Dauer sind Mediane pro Frage. Alle vier Varianten zeigten standardmäßig höchstens fünf Treffer an und lieferten dem Agenten ähnlich viel Text. Bei der gemeinsamen Suche addieren sich die Kosten der einzelnen Dienste.

Bei den 20 Fragen, die wir nie zur Verbesserung von soseek verwendet hatten, lieferten die gemeinsame Suche und A jeweils 58 von 65 Fakten. A fand bei 17 Fragen alle gesuchten Fakten, die gemeinsame Suche bei 15.

Wir haben geprüft, welche Fakten im Text für den Agenten vorkamen. Die abschließenden Antworten des Agenten haben wir nicht bewertet. Jede Variante lief einmal pro Frage. [Methode und Daten](../../evals/COMBINED.md)

### Wie viel Kontext hat Claude Code benötigt?

Bei fünf Fragen pro Sitzung wuchs der Kontext von Claude Code mit `soseek answer` im Median um **68 % weniger Tokens** als mit den integrierten Webwerkzeugen. Mit `soseek search` und `read` waren es **54 % weniger**. Beide Werte enthalten die rund 619 Tokens, die Claude Code einmal pro Sitzung zum Einlesen des soseek-Skills benötigte.

| Methode | Zusätzliche Tokens pro Sitzung, Median | Maximum pro Sitzung | Dauer pro Frage, Median | Antworten mit bestandener Prüfung |
| --- | ---: | ---: | ---: | ---: |
| `soseek answer` | 4.655 | 6.756 | 35 s | 80/80 |
| `soseek search` und `read` | 6.678 | 9.174 | 6 s | 80/80 |
| Integrierte Webwerkzeuge | 14.413 | 21.661 | 11 s | 80/80 |

Bei einer Frage pro Sitzung lag der Kontextzuwachs mit `search` und `read` im Median höher (1.724 gegenüber 1.555 Tokens), im Durchschnitt jedoch niedriger (1.911 gegenüber 2.243). In jeder neuen Sitzung wird der Skill erneut geladen.

Wir testeten Claude Code mit Sonnet in vier Durchläufen mit jeweils 20 Fragen. Keine dieser Fragen hatten wir zuvor zur Verbesserung von soseek verwendet. Die automatischen Prüfungen erfassten vorab festgelegte Fakten. Die Zahlen beziehen sich auf den Kontext von Claude Code und schließen die Tokens des Recherchemodells hinter `soseek answer` aus.

Im früheren Test vom 24. Dezember mit 13 Softwarefragen war der Aufwand für das Laden des Skills nicht enthalten. [Methode und Daten](../../evals/COMPARISON.md)

## Suchverlauf und Kosten

In der Webkonsole kannst du selbst suchen, Webseiten lesen und Fragen stellen. Öffne eine frühere Aufgabe, um die Quellen zu prüfen und für jeden Schritt den genutzten Dienst, die Dauer und die Kosten zu sehen.

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/console-dark.webp">
  <img alt="Eine Antwort in der Webkonsole. Jeder Tintentropfen steht für eine zitierte Website." src="../images/console-light.webp">
</picture>

<sub>Beispieldaten. Auf einem gemeinsam genutzten Server erfordert die Konsole Administratorrechte.</sub>

## Betrieb und Budget

- **Auf deinem Rechner.** Die CLI startet den Dienst bei Bedarf. Er lauscht nur auf einer Loopback-Adresse und beendet sich nach 10 Minuten Inaktivität. Einstellungen und Schlüssel liegen unter `~/.config/soseek`, Aufgaben und Ergebnisse unter `~/.local/state/soseek`.
- **Im Team.** Du kannst [`soseekd` selbst hosten](../../deploy/README.md) und von mehreren Rechnern aus nutzen. Jede Person erhält ein eigenes Token und Budget. Der Server verwahrt die Schlüssel der Dienste.
- **Kostenlimits.** Es gelten Obergrenzen pro Aufgabe und Tag. soseek erfasst gemeldete Gebühren, Schätzungen und für ungeklärte Kosten reservierte Beträge getrennt. Maßgeblich ist die Rechnung des Anbieters.
- **Wiederaufnahme.** Nach einem Verbindungsabbruch kannst du das Ergebnis über die Aufgaben-ID abrufen. Bleibt die Bestätigung aus, folge den Hinweisen der CLI zur Wiederaufnahme der ursprünglichen Anfrage. Gespeicherte Seiten kannst du ohne erneuten Abruf lesen. [Einige Ergebnisse werden nur kurz gespeichert](../PROVIDERS.md#results-that-are-not-kept).

## Mit einem Server verbinden

Frag die Person, die den Server verwaltet, nach der Server-URL und deinem Zugriffstoken. Ersetze die Beispiel-URL und gib das Token nach Aufforderung ein. Die Eingabe bleibt verborgen. `doctor` prüft den Zugriff ohne kostenpflichtige Dienstaufrufe.

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

Entfernte Server erfordern HTTPS. HTTP ist nur für `localhost` oder eine Loopback-IP wie `http://127.0.0.1:8080` zulässig. Hast du auch den lokalen Dienst eingerichtet, wechselst du mit `soseek local on` dorthin und mit `soseek local off` zurück zum Server.

## Aus dem Quellcode bauen

Du brauchst Go 1.27.1 oder neuer. Für die Webkonsole installierst du zusätzlich Node.js 24+ und pnpm und baust zuerst die Weboberfläche. `soseekd` brauchst du nur für einen Server.

```sh
./scripts/build-web.sh   # optional web console
go build -trimpath -o ./bin/soseek ./cmd/soseek
go build -trimpath -o ./bin/soseekd ./cmd/soseekd   # only for a server

mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

Prüfe, ob `$HOME/.local/bin` in `PATH` steht, oder rufe `./bin/soseek` direkt auf. [Das Installationsskript](../../scripts/install.sh) lädt ein veröffentlichtes Release herunter und prüft dessen Prüfsumme.

## Dokumentation

Die Dokumentation ist auf Englisch.

[Weitere CLI-Beispiele](../../README.md#cli-examples) · [Befehle](../USAGE.md) · [API-Schlüssel](../KEYS.md) · [Dienste und Modelle](../PROVIDERS.md) · [Kosten und Wiederaufnahme](../COSTS-AND-RECOVERY.md) · [Selbst hosten](../../deploy/README.md) · [Webkonsole](../ADMIN.md) · [Sichern und Wiederherstellen](../../deploy/README.md#backup-restore-upgrade) · [Entwicklung, Tests und Releases](../../README.md#development) · [Änderungsprotokoll](../../CHANGELOG.md) · [Mitwirken](../../CONTRIBUTING.md) · [Sicherheit](../../SECURITY.md) · [Quellcode](https://github.com/jstar0/soseek)

## Lizenz

Copyright (C) 2026 King Star. soseek ist freie Software unter der [GNU Affero General Public License, Version 3](../../LICENSE). Du darfst sie nutzen, ändern und verkaufen. Wenn du sie weitergibst oder anderen die Nutzung einer von dir geänderten Version über ein Netzwerk ermöglichst, musst du ihnen den Quellcode unter derselben Lizenz anbieten.

<sub>Alle Marken gehören ihren jeweiligen Inhabern. soseek ist ein unabhängiges Open-Source-Projekt. Es steht in keiner geschäftlichen Verbindung zu den Anbietern der unterstützten Dienste und wird von ihnen nicht empfohlen.</sub>
