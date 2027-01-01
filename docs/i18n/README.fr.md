<h1 align="center">soseek</h1>

<p align="center"><strong>Recherche web fédérée pour les agents IA</strong></p>

<p align="center"><a href="../../README.md">English</a> · <a href="../../README.zh-CN.md">简体中文</a> · <a href="README.zh-TW.md">繁體中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <strong>Français</strong> · <a href="README.de.md">Deutsch</a> · <a href="README.es.md">Español</a> · <a href="README.pt-BR.md">Português do Brasil</a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/">Site officiel (en anglais)</a> ·
  <a href="#démarrage-rapide">Démarrage rapide</a> ·
  <a href="#configuration-de-lagent">Configuration de l’agent</a> ·
  <a href="../PROVIDERS.md">Services compatibles (en anglais)</a> ·
  <a href="https://github.com/jstar0/soseek/releases">Versions</a>
</p>

<p align="center"><a href="https://github.com/jstar0/soseek/actions/workflows/ci.yml"><img src="https://github.com/jstar0/soseek/actions/workflows/ci.yml/badge.svg" alt="État de l’intégration continue"></a></p>

<p align="center">
  <a href="https://soseek.jstar0.com/en/#film"><img src="../images/overview-en.webp" width="100%" alt="Un agent demande : « Faut-il obliger les utilisateurs à changer de mot de passe tous les 90 jours ? » soseek répond « Non » et cite la FTC, le NIST et le NCSC britannique."></a><br>
  <a href="https://soseek.jstar0.com/en/#film">▶ Voir la démo de 35 secondes (en anglais)</a>
</p>

Votre agent peut choisir un service de recherche ou en interroger plusieurs à la fois. soseek regroupe et classe les résultats en ne gardant qu’une entrée par page. Quand vous ajoutez un service, l’agent peut consulter ses options en ligne de commande sans mettre à jour la compétence (skill).

Pour vérifier un réglage, l’agent peut se limiter aux passages pertinents de la documentation. Si vous connectez un modèle, il peut aussi confier toute la recherche à soseek. Il reçoit alors une réponse avec ses sources, sans charger les pages entières dans son contexte.

## Démarrage rapide

Envoyez ce message à Claude Code, Codex ou un autre agent capable d’exécuter des commandes sur votre ordinateur.

> Suis les instructions de https://soseek.jstar0.com/install.md pour m’installer soseek, puis essaie une recherche.

L’agent installe l’outil en ligne de commande (CLI) et la compétence, configure la recherche et vous montre ce qu’il a trouvé.

Vous pouvez commencer à chercher sans créer de compte. Par défaut, soseek peut utiliser Exa, Tavily et Firecrawl sans clé API. Chaque service reçoit les requêtes et les adresses des pages qu’il traite. Si l’un refuse une requête, soseek essaie le suivant.

Chaque service limite l’utilisation par adresse IP. Certains refusent les requêtes sans clé provenant d’un VPN, d’un proxy ou d’un centre de données. Pour faire plus de recherches, [obtenez une clé API gratuite](../KEYS.md), puis ajoutez-la avec `soseek setup`. Collez-la dans la page de réglages ouverte sur votre ordinateur, pas dans la conversation.

### Installer soseek vous-même

Exécutez ces commandes dans l’environnement qu’utilise votre agent.

**macOS et Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.sh | sh
```

**Windows PowerShell**

```powershell
Invoke-RestMethod https://raw.githubusercontent.com/jstar0/soseek/main/scripts/install.ps1 | Invoke-Expression
```

Si le terminal ne trouve pas `soseek`, vérifiez sous macOS ou Linux que `~/.local/bin` figure dans `PATH`. Sous Windows, ouvrez un nouveau terminal.

Installez la compétence et ouvrez les réglages de recherche.

```sh
soseek skill install
soseek setup
```

Vous pouvez laisser les clés vides et lancer une recherche.

```sh
soseek search "Go HTTP client timeout"
```

Pour désactiver l’accès sans clé, exécutez `soseek setup --no-keyless`, puis ajoutez votre propre clé. Si votre équipe utilise déjà soseek, installez la CLI et la compétence, puis [connectez-vous au serveur](#connexion-à-un-serveur).

## Configuration de l’agent

Ouvrez une nouvelle session et posez cette question.

> Utilise soseek pour vérifier si le client HTTP de Go impose un délai d’attente par défaut. Cite la documentation officielle.

La [compétence soseek](../../skills/soseek/SKILL.md) indique à l’agent comment choisir un service, lire des pages et vérifier les sources. La recherche et la lecture ne nécessitent aucun autre modèle. Pour que soseek mène lui-même une recherche et rédige une réponse avec ses sources, [connectez un modèle](#connecter-un-modèle).

`soseek skill install` recherche sur votre ordinateur les répertoires de compétences de Claude Code, de Codex et d’autres agents compatibles. Si votre agent en utilise un autre, indiquez-le.

```sh
soseek skill install --dir PATH_TO_SKILLS
```

Remplacez `PATH_TO_SKILLS` par le répertoire où votre agent range ses compétences. Après une mise à jour de soseek, relancez `soseek skill install` pour mettre aussi à jour la compétence.

Quand vous ajoutez un service de recherche, l’agent découvre ses options avec la CLI, sans réinstaller la compétence.

## Choisir les services de recherche

Par défaut, soseek utilise d’abord les services pour lesquels vous avez ajouté une clé, puis suit l’ordre d’ajout. En cas de refus de la clé, de quota épuisé, de dépassement du délai ou d’erreur, soseek essaie le service suivant et indique lequel a répondu. Avec `--provider`, vous pouvez utiliser les options propres à un service et désactiver le basculement pour cette recherche.

Pour élargir la recherche, interrogez plusieurs services à la fois, ici Exa et Tavily.

```sh
soseek search "Go HTTP client timeout" --providers exa,tavily
```

soseek classe les pages selon leur position dans les résultats de chaque service. Une même page n’apparaît qu’une fois, avec le nom de tous les services qui l’ont trouvée. Si un service échoue, soseek le signale et renvoie les autres résultats.

`--providers all` interroge jusqu’à six services en parallèle. Il faut attendre le plus lent et les frais de chacun sont déduits du budget. Si au moins deux autres services sont disponibles, Grok est écarté. Pour l’inclure, nommez-le explicitement, par exemple avec `--providers exa,tavily,grok`.

```sh
soseek search "Go HTTP client timeout" --providers all
```

`soseek local` affiche la configuration locale. Des préréglages sont disponibles pour Exa, Tavily, Firecrawl, Serper, Brave, SearXNG, Jina et Grok. Consultez [Services et modèles](../PROVIDERS.md) pour savoir lesquels permettent de lire des pages ou de mener une recherche approfondie.

D’autres préréglages sont prévus. Si un service dispose d’une API JSON compatible, vous pouvez déjà [l’ajouter avec un fichier JSON](../PROVIDERS.md#add-another-service-without-code). Indiquez dans `about` ce qu’il permet de consulter, par exemple le guide interne de votre équipe. Cette précision aide l’agent à choisir le bon service.

## Lire une page

Si vous connaissez l’URL, indiquez avec `--about` ce que vous cherchez. soseek renvoie les passages correspondants et les titres des sections associées. La sélection repose sur les mots employés, donc utilisez la langue de la page.

```sh
soseek read https://go.dev/doc/go1.27 --about "new packages, FIPS standard"
```

## Connecter un modèle

Pour les questions qui exigent plusieurs recherches, connectez un modèle compatible avec l’API OpenAI et capable d’appeler des outils. Dans cet exemple avec OpenRouter, remplacez `MODEL` par le nom du modèle. Vous pouvez aussi [exécuter un modèle sur votre ordinateur](../PROVIDERS.md#research-models).

```sh
soseek local add openai --model MODEL --base-url https://openrouter.ai/api/v1
soseek answer "What failure modes should a small job service test?"
```

`research` renvoie les éléments recueillis par le modèle. `answer` fournit aussi une réponse avec des références numérotées. Avec `--providers all`, la première recherche interroge plusieurs services. Le modèle décide ensuite des recherches à poursuivre.

## Mesures de performance

### Quand est-il utile d’interroger plusieurs services de recherche ?

Interroger plusieurs services à la fois évite d’avoir à deviner lequel conviendra le mieux à chaque question. Dans notre test, la recherche combinée s’est révélée particulièrement utile lorsqu’une question demandait plusieurs renseignements.

Sur 33 questions qui demandaient au moins quatre renseignements chacune, les trois services réunis ont fourni **148 des 172 éléments de réponse** recensés à l’avance. A en a fourni 144, B 137 et C 120. Sur les 75 autres questions, plus simples, la recherche combinée a fourni 112 des 114 éléments attendus, soit un de moins que B seul.

| Services | Questions avec tous les éléments attendus | Éléments trouvés | Pages trouvées | Durée |
| --- | ---: | ---: | ---: | ---: |
| A | 92/108 | 254/286 | 7 | 0,63 s |
| B | 87/108 | 250/286 | 8 | 0,46 s |
| C | 70/108 | 221/286 | 8 | 0,68 s |
| A, B et C | 93/108 | 260/286 | 20 | 1,13 s |

Le nombre de pages et la durée sont des médianes par question. Les quatre configurations affichaient par défaut cinq résultats au maximum et transmettaient à l’agent un volume de texte comparable. Les frais des services interrogés s’additionnent.

Sur les 20 questions que nous n’avions jamais utilisées pour améliorer soseek, la recherche combinée et A ont fourni chacun 58 des 65 éléments attendus. A a fourni tous les éléments pour 17 questions, contre 15 pour la recherche combinée.

Nous avons vérifié quels éléments figuraient dans le texte transmis à l’agent, sans évaluer ses réponses finales. Chaque configuration a été testée une fois par question. [Méthode et données](../../evals/COMBINED.md)

### Combien de contexte Claude Code a-t-il utilisé ?

Pour des sessions de cinq questions, la médiane du nombre de tokens ajoutés au contexte de Claude Code était **inférieure de 68 % avec `soseek answer`** et **de 54 % avec `soseek search` et `read`** par rapport aux outils web intégrés. Ces chiffres incluent les quelque 619 tokens utilisés pour charger le skill soseek une fois par session.

| Méthode | Tokens ajoutés par session, médiane | Maximum par session | Durée par question, médiane | Réponses ayant passé les vérifications |
| --- | ---: | ---: | ---: | ---: |
| `soseek answer` | 4 655 | 6 756 | 35 s | 80/80 |
| `soseek search` et `read` | 6 678 | 9 174 | 6 s | 80/80 |
| Outils web intégrés | 14 413 | 21 661 | 11 s | 80/80 |

Avec une question par session, `search` et `read` ont ajouté davantage de tokens en médiane (1 724 contre 1 555), mais moins en moyenne (1 911 contre 2 243). Le skill est chargé à chaque nouvelle session.

Nous avons testé Claude Code avec Sonnet en quatre séries de 20 questions que nous n’avions jamais utilisées pour améliorer soseek. Les vérifications automatiques portaient sur des faits définis à l’avance. Les chiffres mesurent le contexte de Claude Code et excluent les tokens du modèle de recherche utilisé par `soseek answer`.

Le test précédent, réalisé le 24 décembre sur 13 questions relatives aux logiciels, ne tenait pas compte du chargement du skill. [Méthode et données](../../evals/COMPARISON.md)

## Historique et dépenses

La console web vous permet de lancer une recherche, de lire une page ou de poser une question. Ouvrez une tâche passée pour vérifier ses sources et consulter les services utilisés, la durée et le coût de chaque étape.

```sh
soseek open
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../images/console-dark.webp">
  <img alt="Une réponse dans la console web. Chaque goutte d’encre représente un site cité." src="../images/console-light.webp">
</picture>

<sub>Données fictives. Sur un serveur partagé, l’accès à la console nécessite des droits d’administration.</sub>

## Fonctionnement

- **Sur votre ordinateur.** La CLI démarre le service à la demande. Il écoute uniquement sur une adresse de bouclage et s’arrête après 10 minutes d’inactivité. Les paramètres et les clés sont dans `~/.config/soseek`, les tâches et les résultats dans `~/.local/state/soseek`.
- **En équipe.** [Hébergez `soseekd`](../../deploy/README.md) pour votre équipe ou pour plusieurs ordinateurs. Chaque personne dispose de son propre jeton et de son budget. Le serveur conserve les clés des services.
- **Budget.** soseek applique un plafond par tâche et par jour. Il distingue les frais déclarés par les services, les estimations et les montants réservés en attente de confirmation. La facture du prestataire fait foi.
- **Reprise.** Après une déconnexion, récupérez le résultat avec l’identifiant de la tâche. Si l’accusé de réception s’est perdu, suivez les indications de la CLI pour reprendre la requête initiale. Les pages enregistrées restent consultables sans nouvel appel. [Certains résultats expirent rapidement](../PROVIDERS.md#results-that-are-not-kept).

## Connexion à un serveur

Demandez l’URL du serveur et votre jeton personnel à la personne qui l’administre. Remplacez l’URL de l’exemple et saisissez le jeton à l’invite. Il reste masqué. `doctor` vérifie l’accès sans appeler de service payant.

```sh
soseek auth login --server https://soseek.example.com
soseek doctor --json
soseek capabilities --json
```

Les connexions distantes exigent HTTPS. HTTP est accepté uniquement pour `localhost` ou une adresse IP de bouclage comme `http://127.0.0.1:8080`. Si vous avez aussi configuré le service local, `soseek local on` vous y connecte et `soseek local off` vous ramène au serveur.

## Compiler les sources

Utilisez Go 1.27.1 ou une version ultérieure. Pour inclure la console, installez Node.js 24+ et pnpm, puis compilez la partie web en premier. Le binaire `soseekd` ne sert que sur un serveur.

```sh
./scripts/build-web.sh   # optional web console
go build -trimpath -o ./bin/soseek ./cmd/soseek
go build -trimpath -o ./bin/soseekd ./cmd/soseekd   # only for a server

mkdir -p "$HOME/.local/bin"
install -m 0755 ./bin/soseek "$HOME/.local/bin/soseek"
```

Vérifiez que `$HOME/.local/bin` figure dans `PATH` ou exécutez directement `./bin/soseek`. [Le script d’installation](../../scripts/install.sh) télécharge une version publiée et vérifie sa somme de contrôle.

## Documentation

Ces documents sont en anglais.

[Exemples avancés](../../README.md#cli-examples) · [Commandes](../USAGE.md) · [Clés API](../KEYS.md) · [Services et modèles](../PROVIDERS.md) · [Coûts et reprise](../COSTS-AND-RECOVERY.md) · [Auto-hébergement](../../deploy/README.md) · [Console web](../ADMIN.md) · [Sauvegarde et restauration](../../deploy/README.md#backup-restore-upgrade) · [Développement, tests et publication](../../README.md#development) · [Historique des versions](../../CHANGELOG.md) · [Contribuer](../../CONTRIBUTING.md) · [Sécurité](../../SECURITY.md) · [Code source](https://github.com/jstar0/soseek)

## Licence

Copyright (C) 2026 King Star. soseek est un logiciel libre distribué sous [licence publique générale GNU Affero, version 3](../../LICENSE). Vous pouvez l’utiliser, le modifier et le vendre. Si vous le distribuez ou si vous donnez à d’autres personnes accès par le réseau à une version que vous avez modifiée, vous devez leur proposer le code source sous la même licence.

<sub>Les marques appartiennent à leurs propriétaires respectifs. soseek est un projet open source indépendant, sans affiliation avec les fournisseurs des services pris en charge ni approbation de leur part.</sub>
