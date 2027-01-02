<h1 align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/sources-dark.webp">
  <img src="../images/sources-light.webp" width="100%" alt="soseek">
</picture>
</h1>

<p align="center"><strong>Interrogez plusieurs services à la fois. Renvoyez à votre agent les passages qui l’intéressent.</strong></p>

<p align="center">
  <a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://github.com/jstar0/soseek/releases"><img src="https://img.shields.io/github/v/release/jstar0/soseek?label=soseek" alt="soseek"></a>
  <a href="../getting-started.md"><img src="https://img.shields.io/badge/macOS%20%C2%B7%20Linux%20%C2%B7%20Windows-545863" alt="macOS, Linux, Windows"></a>
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/AGPL--3.0-545863" alt="AGPL-3.0"></a>
</p>

<p align="center"><a href="https://soseek.jstar0.com/en/">Site officiel</a>　·　<a href="#start">Démarrage rapide</a>　·　<a href="../README.md">Documentation</a>　·　<a href="https://soseek.jstar0.com/en/#film">Voir la démo de 35 secondes</a></p>

<p align="center"><sub><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="../../docs/i18n/README.zh-TW.md">繁體中文</a> · <a href="../../docs/i18n/README.ja.md">日本語</a> · <a href="../../docs/i18n/README.ko.md">한국어</a> · <b>Français</b> · <a href="../../docs/i18n/README.de.md">Deutsch</a> · <a href="../../docs/i18n/README.es.md">Español</a> · <a href="../../docs/i18n/README.pt-BR.md">Português do Brasil</a></sub></p>

soseek fournit à Claude Code, à Codex et à d’autres agents un outil en ligne de commande et une compétence (skill). L’agent peut effectuer des recherches et lire des pages sans modèle supplémentaire. Connectez un modèle pour confier toute une recherche à soseek et obtenir une réponse sourcée.

<a name="start"></a>

## Démarrage rapide

Envoyez ce message à un agent capable d’exécuter des commandes sur votre ordinateur.

```text
Installe soseek en suivant ce guide, puis lance une recherche de test.
https://soseek.jstar0.com/install.md
```

Vous pouvez commencer sans créer de compte. Par défaut, Exa, Tavily ou Firecrawl reçoit les requêtes et les URL qu’il traite. L’accès gratuit est limité par adresse IP. [Confidentialité et coûts](../privacy.md) · [Obtenir une clé API](../KEYS.md)

<details>
<summary>Installation manuelle</summary>

**macOS / Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

Ouvrez un nouveau terminal, installez la compétence et configurez la recherche. Saisissez vos clés API uniquement sur votre ordinateur.

```sh
soseek skill install
soseek setup
```

Pour désactiver l’accès sans clé, remplacez `soseek setup` par `soseek setup --no-keyless`.

[Installer, mettre à jour et désinstaller](../getting-started.md) · [Dépannage](../troubleshooting.md)

</details>

**À essayer dans une nouvelle conversation**

> Utilise soseek pour vérifier le délai d’attente par défaut du client HTTP de Go. Cite la documentation officielle et ajoute un lien vers elle.

[Exemples pour les agents](../examples.md) · [Services et modèles](../PROVIDERS.md)

## De la question à la source

<div align="center"><video src="https://github.com/user-attachments/assets/4f33106c-e51e-482d-8c1f-f337b704bf1f" controls></video></div>

<p align="center"><sub><a href="https://soseek.jstar0.com/en/#film">Voir la démo de 35 secondes</a><br>À cinq questions par session, le nombre médian de tokens ajoutés au contexte de Claude Code était inférieur de 68 % avec <code>soseek answer</code> par rapport aux outils web intégrés. <a href="../../evals/COMPARISON.md">Protocole de test</a></sub></p>

### Interroger plusieurs services

Choisissez un moteur de recherche ou interrogez-en plusieurs en parallèle. soseek combine leurs classements et n’affiche chaque page qu’une fois. Dans cet exemple, deux services ont trouvé la même page.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/search-dark.webp">
  <img src="../images/search-light.webp" width="100%" alt="Trois services ont renvoyé huit résultats chacun. Après suppression d’un doublon, il restait 23 pages distinctes.">
</picture>

<sub>Trois services ont renvoyé huit résultats chacun. Après suppression d’un doublon, il restait 23 pages distinctes. En parallèle, la recherche attend le service le plus lent. Chaque requête compte dans le quota du service interrogé.</sub>

### Lire le passage utile

Dans SQLite en mode WAL, une lecture et une écriture peuvent-elles avoir lieu simultanément ? Dans cet exemple, soseek a extrait le passage qui répond à la question en conservant le titre de la section.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/passage-dark.webp">
  <img src="../images/passage-light.webp" width="100%" alt="Sur les quelque 32 000 caractères de la documentation SQLite, soseek en a renvoyé 2 277, dont le passage sur les lectures et écritures simultanées.">
</picture>

<sub>Sur les quelque 32 000 caractères de la documentation SQLite, soseek en a renvoyé 2 277, dont le passage sur les lectures et écritures simultanées. Exemple de décembre 2026. La quantité de texte renvoyée dépend de la page et de la question. <a href="https://sqlite.org/wal.html#concurrency">SQLite § 2.2</a></sub>

### Remonter de la réponse à la source

Une fois un modèle de recherche connecté, soseek peut chercher, lire et comparer les sources pour vous. Suivez une référence pour vérifier le texte original.

<a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="Un agent vérifie une règle sur les mots de passe à partir de trois sources primaires. La réponse cite trois sites web. Chaque goutte représente une source."></a>

<details>
<summary>À essayer dans une nouvelle conversation</summary>

> Utilise soseek pour comparer la documentation de SQLite à une autre source. Deux opérations d’écriture peuvent-elles s’exécuter en même temps sur la même base de données en mode WAL ?

**Nécessite un modèle de recherche**

> Utilise soseek pour rechercher quels scénarios de panne une petite file de tâches devrait tester. Donne une source pour chaque recommandation.

[Exemples pour les agents](../examples.md)

</details>

## Quelle place la recherche prend-elle dans le contexte ?

Lors d’un test avec Claude Code et Sonnet, nous avons posé cinq questions dans la même session. Les chiffres indiquent la médiane des jetons ajoutés au contexte de Claude Code, en comptant ceux nécessaires au chargement de la compétence.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/context-dark.webp">
  <img src="../images/context-light.webp" width="100%" alt="Les outils web intégrés ont ajouté 14 413 jetons par session. La recherche et la lecture avec soseek en ont ajouté 6 678. En déléguant à answer, 4 655 jetons ont été ajoutés.">
</picture>

| | Jetons par session | Temps médian par question |
|---|---:|---:|
| Outils web intégrés | 14,413 | 11 s |
| `search` + `read` | 6,678 (−54%) | 6 s |
| `answer` | 4,655 (−68%) | 35 s |

Avec une seule question par session, les outils intégrés ont utilisé moins de jetons à la médiane que la recherche et la lecture avec soseek (1 555 contre 1 724). Les chiffres d’answer excluent les jetons et les frais du modèle de recherche distinct.

[Protocole de test](../../evals/COMPARISON.md) · [Un seul service ou plusieurs ?](../../evals/COMBINED.md)

## Vérifier les sources et les dépenses

Lancez `soseek open` pour voir ce que votre agent a recherché, quels services il a utilisés et ce qu’ils ont facturé. La capture d’écran montre des données d’exemple.

<a href="../ADMIN.md">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/ui/spending-en-dark.webp">
  <img src="../images/ui/spending-en-light.webp" width="100%" alt="Vérifier les sources et les dépenses">
</picture>
</a>

## En savoir plus

[Documentation](../README.md) · [Installer, mettre à jour et désinstaller](../getting-started.md) · [Dépannage](../troubleshooting.md) · [Confidentialité et coûts](../privacy.md) · [Auto-hébergement](../../deploy/README.md) · [Contribuer](../../CONTRIBUTING.md) · [Sécurité](../../SECURITY.md)

La documentation complémentaire est disponible en anglais.

<details>
<summary>Licence</summary>

Copyright (C) 2026 King Star. soseek est un logiciel libre distribué sous [licence publique générale GNU Affero, version 3](../../LICENSE). Vous pouvez l’utiliser, le modifier et le vendre. Si vous le distribuez ou si vous donnez à d’autres personnes accès par le réseau à une version que vous avez modifiée, vous devez leur proposer le code source sous la même licence.

</details>

<sub>La démo cite le NIST et la FTC (domaine public aux États-Unis) ainsi que le NCSC britannique (Open Government Licence v3.0). soseek est un projet indépendant sans lien avec ces organismes ni avec les fournisseurs de services. <a href="https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/">OGL v3.0</a></sub>
