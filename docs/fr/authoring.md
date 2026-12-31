---
title: Markdown et HTML
description: Structurez le contenu M-Press avec Markdown, HTML, frontmatter, liens, ressources et brouillons.
order: 5
---

Les fichiers de contenu utilisent `.md` ou `.markdown`. M-Press prend en charge CommonMark plus les tableaux,
les listes de tâches, le texte barré, les notes de bas de page, les substitutions typographiques et les
identifiants de titre.

## Flux de développement

Exécutez `mpress dev` et ouvrez le site généré. Une barre de développement apparaît en
bas de chaque page. Son bouton **M** ouvre l'éditeur de projet. Utilisez l'éditeur de projet
pour modifier la configuration, exécuter les vérifications de publication, publier le site
ou rouvrir le guide du projet. Pour essayer chaque outil une fois, suivez
[Travailler en mode développement](/tutorials/dev-mode/).

Lorsque vous commencez avec `mpress contribute`, la première action d'édition ouvre **Setup**
si le checkout n'est pas sur une branche de travail. Continuez sur le checkout actuel, clonez
un dépôt, ou créez et clonez un fork GitHub. M-Press crée une branche de travail avant d'ouvrir
les outils d'édition.

Pour le flux le plus court avec un dépôt existant, clonez-le et démarrez-le avec une seule commande CLI
commande:

```sh
mpress dev --repo git@github.com:example/docs.git \
  --checkout ../docs-work \
  --branch docs/improve-site
```

L'interface de développement ouvre directement les outils d'édition parce que le checkout est déjà
sur la branche préparée. Si vous clonez ou forkez depuis **Setup** à la place, copiez la
commande `mpress dev "/path/to/checkout"` montrée lorsque la préparation se termine.

Un site publié peut offrir un flux lecteur encore plus court. L'action **Contribute**
donne au lecteur une commande unique qui télécharge M-Press et exécute
`mpress contribute <page-url>`. M-Press trouve le dépôt et le fichier source,
prépare une branche locale, ouvre la page correspondante et demande ce que le lecteur souhaite
améliorer. Voir [Contribuer depuis une page publiée](/how-to/enable-site-contributions/).

L'éditeur de projet s'ouvre dans sa propre page. **Back to site** revient à la page que vous
lisiez. Le titre du site, le schéma de couleur, la couleur d'accent et la couleur au survol se
mettent à jour lorsque vous modifiez leurs champs. Si vous partez sans enregistrer, les valeurs
précédentes reviennent. L'enregistrement valide `mpress.yaml`, reconstruit le site et conserve
les nouvelles valeurs.

Éditez le Markdown dans votre éditeur de texte habituel. M-Press surveille les fichiers du projet, reconstruit
le site et recharge le navigateur après un changement réussi. La barre de développement
et les endpoints d'écriture ne sont pas inclus dans `mpress build` la sortie.

## Écrire dans le navigateur

L'éditeur de projet affiche les outils de blog lorsque `content/blog` contient un article.
Sélectionnez **Posts** et ouvrez un article de blog. Utilisez **Write**
pour l'édition visuelle ou **Markdown** pour la source. Les deux éditeurs acceptent les fichiers
image déposés et les captures d'écran collées. L'outil d'image offre le même flux lorsque vous
préférez choisir un fichier.

Déposez une image pour l'utiliser dans tous les schémas de couleur. Déposez deux images dont les
noms de fichier contiennent `light` et `dark` pour créer une paire qui suit le thème. M-Press vous
laisse confirmer la description, le cadrage, la position, la luminosité et le nom de fichier de
l'image avant d'enregistrer les fichiers sous `static/images/`.

L'éditeur enregistre une image Markdown ordinaire pour un seul fichier. Il enregistre la forme
native `@image` pour une paire claire et sombre. Vous pouvez passer de **Write** à **Markdown**
sans perdre cette source.

## Tester une page avec Lighthouse

Ouvrez l'éditeur de projet et sélectionnez **Lighthouse audit**. M-Press teste la page
ouverte dans le navigateur et affiche des scores pour les performances, l'accessibilité,
les bonnes pratiques et le SEO. Vous pouvez utiliser le profil de test mobile ou desktop.

L'audit est optionnel. La construction et le service d'un site M-Press n'exigent pas
Node.js. L'audit utilise une commande `lighthouse` commande lorsqu'une est
disponible. Sinon, il peut exécuter Lighthouse via `npx` après que vous ayez explicitement
démarré l'audit. Les versions actuelles de Lighthouse requièrent Node.js 22 ou ultérieur et une
installation locale de Chrome ou Chromium.

Définissez `MPRESS_LIGHTHOUSE` sur le chemin ou le nom de commande d'un exécutable Lighthouse
lorsqu'il est installé dans un emplacement non standard.

## Connecter un agent à MCP

`mpress dev` inclut un serveur MCP dans le même binaire. Le terminal imprime le
endpoint et un jeton de serveur aléatoire lorsque le développement démarre:

```text
M-Press MCP:    http://localhost:3000/__mpress/mcp
MCP token:      4c21...
```

Configurez un client MCP pour utiliser Streamable HTTP et envoyer le jeton comme credential Bearer
credential:

```json
{
  "mcpServers": {
    "mpress": {
      "url": "http://localhost:3000/__mpress/mcp",
      "headers": {
        "Authorization": "Bearer 4c21..."
      }
    }
  }
}
```

Le serveur MCP peut inspecter le projet, lister et éditer les fichiers source, mettre à jour la
configuration complète, exécuter des vérifications, capturer des versions et déployer les cibles configurées.
cibles. Les écritures de fichiers et de configuration requièrent la révision renvoyée par l'
outil de lecture correspondant. M-Press crée une sauvegarde et reconstruit le site après un
changement réussi.

L'endpoint MCP n'accepte pas le token dans son URL. Envoyez le même token sur
chaque requête en utilisant l'en-tête `Authorization` header. Le redémarrage de `mpress dev` crée
un nouveau token sauf si vous fournissez un token stable avec `mpress dev --token VALUE`.

## Dates de dernière modification

Chaque page affiche la date de la dernière modification de son fichier source. Dans un dépôt Git,
cette date est celle du dernier commit du fichier. Un nouveau checkout affiche donc les mêmes dates
que le vôtre. Une traduction a la date de son propre fichier. Un fichier non suivi ou avec des
modifications non validées utilise la date du système de fichiers, comme tout fichier hors d'un dépôt.

Les serveurs de build ne récupèrent souvent que le commit le plus récent. M-Press n'a alors aucun
historique à lire : il affiche un avis et utilise les dates du système de fichiers. Récupérez
l'historique avant le build, sans le contenu des fichiers dont il n'a pas besoin :

```sh
git fetch --unshallow --filter=blob:none
```

## Frontmatter

```yaml
---
title: Build an application
description: Create and package your first application.
slug: guides/first-application
order: 20
draft: false
layout: landing
tags: [guide, beginner]
author: Documentation team
---
```

`title` est recommandé. Sans titre, M-Press utilise la première rubrique, puis
le nom de fichier. `slug` remplace la route. `order` contrôle l'ordonnancement de la
navigation générée. Les brouillons apparaissent dans `mpress dev` et `mpress build --drafts`. Ils ne
apparaissent dans une build de publication normale.

La mise en page par défaut est un article de documentation. Définissez `layout: landing` pour remplacer
les colonnes de documentation par une mise en page Markdown écrite. L'en-tête commun
reste. M-Press n'ajoute pas de rubrique automatique ni de liens de page à une page d'accueil
de destination. Voir [Créer une page d'accueil Markdown](/how-to/custom-landing-page/).

## Routes

| Source | Route |
| --- | --- |
| `index.md` | `/` |
| `installation.md` | `/installation/` |
| `guides/index.md` | `/guides/` |
| `01-guides/02-build.md` | `/guides/build/` |

Les préfixes numériques aident à ordonner les fichiers sans entrer dans l'URL publique.
`guide.md` et `guide/index.md` entrent donc en collision ; les builds stricts signalent le
problème plutôt que d'en choisir un silencieusement.

## Liens et ressources

Les liens de documentation relatifs à la racine sont généralement les plus clairs :

```md
[Install M-Press](/getting-started/)
![Application window](/images/application.png)
```

Placez l'image à `static/images/application.png`. Exécutez `mpress check` après
la construction pour détecter les cibles et fragments manquants.

## Images claires et sombres

Utilisez le composant image natif quand une image ne fonctionne pas dans les deux modes de couleur
modes :

```md
@image{light="/images/architecture-light.png" dark="/images/architecture-dark.png" alt="System architecture"}
```

Les deux fichiers restent des ressources statiques ordinaires. M-Press affiche l'image qui correspond
au mode de couleur choisi par le visiteur. Fournissez toujours un texte alternatif utile.

Ajoutez l'option `expand` lorsque les lecteurs doivent examiner une version plus
grande. Un clic sur l'image l'ouvre dans une superposition centrée. Le bouton de
fermeture, l'arrière-plan ou la touche Échap ferment la superposition.

```md
@image{src="/images/architecture.png" alt="Architecture du système" expand}
```

Ajoutez `caption` pour afficher une ligne de texte sous l'image. La légende est du
texte brut et elle est traduite avec la page. Le texte alternatif décrit toujours
l'image pour les lecteurs qui ne peuvent pas la voir, alors fournissez les deux.

```md
@image{light="/images/window-light.png" dark="/images/window-dark.png" alt="La fenêtre des réglages, avec le mode sombre activé" caption="Les réglages après le premier lancement."}
```

## Captures d’écran PAIR

Un fichier [PAIR](https://github.com/leaanthony/pair) peut contenir plusieurs
captures d’écran et leurs versions claires et sombres. M-Press 1.0.37 et les
versions suivantes peuvent afficher chacune d’elles. Changez le thème du site
ou agrandissez cet exemple pour essayer.

@image{src="/images/dialogs.pair" name="1" alt="Exportation du fichier terminée" expand}

### Regrouper les captures

Installez la commande PAIR avec Go 1.26 ou une version ultérieure sur la
machine où vous préparez les captures. Toutes les versions 1.x de PAIR
fonctionnent avec M-Press.

```sh
go install github.com/leaanthony/pair/cmd/pair@latest
```

Si la commande `pair` est introuvable, ajoutez au `PATH` le dossier indiqué
par `go env GOBIN`, ou `$(go env GOPATH)/bin` si ce paramètre est vide. Depuis
le dossier contenant `mpress.yaml`, placez les PNG originaux en 8 bits dans
`screenshots/`. Nommez chaque fichier `name.mode.png`. Pour deux écrans
nommés `login` et `settings`, fournissez les deux modes de chaque écran. Les
versions claire et sombre d’un même écran doivent avoir les mêmes dimensions
en pixels. Si une capture contient un profil de couleur, PAIR en conserve les
couleurs.

```sh
mkdir -p static/images
pair pack -o static/images/app.pair \
  screenshots/login.light.png screenshots/login.dark.png \
  screenshots/settings.light.png screenshots/settings.dark.png
pair info static/images/app.pair
```

Vérifiez que `pair info` indique les noms des deux écrans et les modes `light`
et `dark`. Pour un seul mode, regroupez des fichiers nommés simplement
`login.png` et `settings.png`.

### Afficher une capture

Utilisez le chemin public sans le préfixe `static/`. Une URL simple affiche
la première image. Ajoutez `#` et un nom pour en sélectionner une autre. Si un
fichier contient plusieurs images, indiquez toujours le nom. Sans nom, le
navigateur télécharge le fichier entier.

```md
![Sign-in screen](/images/app.pair)
![Account settings](/images/app.pair#settings)
```

Utilisez `@image` pour permettre l’agrandissement ou imposer un mode.

```md
@image{src="/images/app.pair" name="settings" alt="Account settings" expand}
@image{src="/images/app.pair" name="login" mode="dark" alt="Sign-in screen in dark mode"}
```

Omettez `mode` pour suivre le thème du lecteur. Si le mode choisi est absent,
PAIR utilise le premier mode du fichier. La valeur de `name` doit correspondre
exactement au nom enregistré. Par exemple, dans le [fichier de démonstration](/images/dialogs.pair)
ci-dessus, la capture de l’exportation terminée porte le nom `1`.

### Pages avec de nombreuses captures

Sur une page avec des captures PAIR, seule la première image se charge avec la
page. Les autres se chargent lorsque le lecteur s’en approche. M-Press inscrit les
dimensions de chaque image dans la page. Le texte ne bouge pas à l’arrivée d’une
image, et les liens vers une section restent exacts.

Ces règles s’appliquent aussi aux images PNG, GIF et WebP d’une telle page.
M-Press ne modifie pas une image s’il ne peut pas en lire les dimensions, ou si
votre HTML lui donne une classe, un style ou des dimensions. Sur une page
d’accueil (`layout: landing`), les règles ne concernent que les captures PAIR.

Pour charger avec la page une image située plus bas, écrivez-la en HTML :

```html
<img src="/images/app.pair#settings" alt="Account settings" loading="eager">
```

Si un lecteur imprime la page, le texte alternatif remplace les captures PAIR qui
ne sont pas encore chargées.

### Prévisualiser et publier

Lancez `mpress dev` et passez du thème clair au thème sombre puis au thème
système. Arrêtez la prévisualisation, puis générez le site et vérifiez les
chemins des ressources.

```sh
mpress build --strict
mpress check
```

Ajoutez le fichier `.pair` au dépôt avec votre Markdown. Seul M-Press est
nécessaire pour générer le site en intégration continue. M-Press copie le
fichier tel quel et inclut un décodeur local sur les pages qui l’utilisent.
Les serveurs qui acceptent les requêtes HTTP par plage peuvent envoyer
uniquement les blocs nécessaires. Les autres envoient le fichier entier. Si
JavaScript est désactivé ou si le décodage échoue, le texte alternatif reste visible.

## HTML ordinaire

Le HTML passe par le moteur de rendu lorsque le Markdown n'est pas suffisant :

```html
<details>
  <summary>Show advanced details</summary>
  This remains ordinary, portable HTML.
</details>
```

M-Press n'exécute pas de JSX ni de composants de framework. Un composant MDX inconnu en majuscules
tel que `&lt;ProductDemo /&gt;` devient un marqueur d'avertissement visible et un
diagnostic d'erreur. Cela évite que le contenu de migration ne disparaisse sans être remarqué.
