---
title: Travailler en mode développement
description: Configurez un site dans votre navigateur, modifiez des pages avec rechargement automatique et trouvez les liens cassés avant la publication.
order: 3
---

Le mode développement affiche votre site dans le navigateur pendant que vous y
travaillez. Il vous donne aussi les outils pour concevoir, vérifier et publier le site.

## Ce que vous pouvez faire

- **Voyez chaque modification en une seconde environ.** Enregistrez une page dans votre
  éditeur de texte, et le navigateur [affiche le résultat](/tutorials/dev-mode/#edit-a-page).

- **Concevez le site en direct.** Changez le titre et les couleurs
  [dans un formulaire](/tutorials/dev-mode/#set-up-the-site). La page les affiche avant l'enregistrement.

- **Passez à la taille d'un téléphone ou d'une tablette en un clic.**
  L'[aperçu](/tutorials/dev-mode/#preview-a-small-screen) affiche la page comme sur un petit écran.

- **Trouvez les liens cassés avant vos lecteurs.** Sélectionnez
  [**Run checks**](/tutorials/dev-mode/#find-a-broken-link) pour vérifier les liens et les fichiers de tout le
  site.

- **Écrivez des articles de blog dans le navigateur.** Ajoutez un premier article à
  `content/blog`, et [un éditeur](/authoring/#write-in-the-browser) apparaît. Déposez une
  capture claire et une capture sombre : chaque lecteur voit celle de son thème.

- **Travaillez avec un agent IA.**
  [Connectez un agent](/authoring/#connect-an-agent-with-mcp), et il peut modifier des
  pages, changer des réglages et lancer les vérifications. Vous voyez ses modifications
  arriver dans le navigateur.

- **Traduisez le site.** Ajoutez une langue, et M-Press affiche les passages à traduire.
  Codex, Claude Code, OpenRouter ou OpenAI peuvent [les traduire](/translation/).

- **Évaluez une page avec Lighthouse.**
  L'[audit](/authoring/#test-a-page-with-lighthouse) note les performances,
  l'accessibilité, les bonnes pratiques et le SEO. Il nécessite Chrome, et Node.js 22 ou
  une version ultérieure.

- **Publiez depuis le navigateur.** Envoyez le site vers votre compte
  [Cloudflare Pages ou Netlify](/deployment/), ou téléchargez-le dans un fichier ZIP.

Vous écrivez les pages dans votre propre éditeur de texte. Les réglages et les articles
de blog ont aussi des éditeurs dans le navigateur. Le site publié ne contient aucun de ces
outils.

## Démarrer le mode développement

Ce tutoriel utilise les quatre premières fonctionnalités dans un nouveau projet. Vous avez
besoin de l'exécutable `mpress`. Voir
[Installer M-Press](/tutorials/first-site/#install-m-press).

Exécutez ces commandes :

```sh
mpress init try-mpress
cd try-mpress
mpress dev
```

La première ligne que M-Press affiche contient l'adresse du site :

```text
M-Press site:   http://localhost:3000
```

Ouvrez cette adresse dans votre navigateur. Gardez le terminal ouvert pendant que vous
travaillez.

@note{type="info" title="Si le port 3000 est occupé"}
Si un autre programme utilise le port 3000, M-Press s'arrête avec une erreur.
Choisissez un autre port, par exemple `mpress dev --port 3001`.
@end

## Configurer le site

La première visite d'un nouveau projet ouvre le guide du projet :

@image{src="/images/dev-mode.pair" name="guide" alt="Le guide du projet, en anglais, avec ses quatre étapes : choisir un point de départ, configurer le site, modifier du Markdown et valider le résultat" expand}

1. Sélectionnez **Start setup**.
2. Sélectionnez **Continue** pour garder les pages d'exemple.
3. Sélectionnez **Open quick setup**.
4. Dans **Site title**, saisissez `Product documentation`. Le titre en haut de la page
   change pendant que vous écrivez.
5. Sélectionnez **Save and rebuild**. M-Press écrit le titre dans `mpress.yaml`.
6. Sélectionnez **Continue to validation**.
7. Sélectionnez **Finish setup**. La page d'accueil de votre site s'ouvre.

Quick setup contient aussi la description, l'URL publique et les couleurs du site :

@image{src="/images/dev-mode.pair" name="settings" alt="Quick setup avec le nouveau titre du site dans le formulaire et en haut de la page" expand}

## Modifier une page

1. Ouvrez `content/index.md` dans votre éditeur de texte.
2. Remplacez le premier paragraphe par `Welcome to the product documentation.`
3. Enregistrez le fichier.

Le navigateur affiche le nouveau texte après environ une seconde. Vous n'avez pas besoin
de recharger la page.

@image{src="/images/dev-mode.pair" name="page" alt="La page d'accueil avec le nouveau texte et la barre de développement en bas" expand}

## Lire la barre de développement

La barre de développement reste en bas de chaque page :

@image{src="/images/dev-mode.pair" name="bar" alt="La barre de développement avec le bouton M, l'état du build, le nombre de pages, la durée du build, le nombre d'erreurs, trois tailles d'aperçu et Run checks"}

| Partie de la barre | Fonction |
| --- | --- |
| **M** | Ouvre l'éditeur de projet. |
| **Ready** (prêt) | Affiche l'état du build. |
| **3 pages · 30ms** (pages et durée) | Affiche le nombre de pages et la durée du dernier build. |
| **No build errors** (aucune erreur) | Affiche le nombre d'erreurs du dernier build. |
| Icônes de téléphone, de tablette et d'écran | Affichent la page sur une largeur de 390 pixels, de 768 pixels ou de toute la fenêtre. |
| **Run checks** (exécuter les vérifications) | Construit le site pour la publication et vérifie ses liens et ses fichiers. |

## Prévisualiser un petit écran

1. Dans la barre de développement, sélectionnez l'icône de téléphone.
2. Lisez la page sur une largeur de 390 pixels.
3. Sélectionnez l'icône d'écran pour revenir à la largeur complète.

@image{src="/images/dev-mode.pair" name="phone" alt="La page d'accueil dans l'aperçu de 390 pixels, avec l'icône de téléphone sélectionnée dans la barre de développement" expand}

## Ouvrir l'éditeur de projet

L'éditeur de projet contient les réglages et les outils de votre projet :

1. Dans la barre de développement, sélectionnez **M**. L'éditeur de projet affiche le
   fichier source de la page que vous lisiez.
2. Sélectionnez **Site**. L'éditeur de projet affiche le titre que vous avez saisi.
3. Sélectionnez **Back to site** pour revenir à la page.

@image{src="/images/dev-mode.pair" name="editor" alt="L'éditeur de projet avec les détails du site ouverts et la liste des réglages et des outils sur le côté" expand}

La liste sur le côté contient ces groupes :

| Groupe | Contenu |
| --- | --- |
| **Essentials** (essentiel) | Le fichier source de la page, les détails du site, le logo, les couleurs et la recherche |
| **Content** (contenu) | Les liens et les langues |
| **Quality and delivery** (qualité et livraison) | Le menu d'accessibilité, les vérifications, l'audit Lighthouse, la base de connaissances et les outils de publication |
| **Advanced** (avancé) | Les répertoires du projet et la mise en page |
| **Help** (aide) | Le guide du projet |

D'autres entrées apparaissent lorsque votre projet les utilise. Par exemple, **Blog**
apparaît lorsque `content/blog` contient un article.

Une page de réglages modifie `mpress.yaml` seulement lorsque vous sélectionnez
**Save and rebuild**.

## Trouver un lien cassé

Ajoutez ce paragraphe à `content/index.md`. Le paragraphe contient un lien vers une page
qui n'existe pas :

```md
Read the [release notes](/release-notes/).
```

Enregistrez le fichier. Ensuite, sélectionnez **Run checks** dans la barre de développement.

Le rapport affiche la page et le lien sans cible :

@image{src="/images/dev-mode.pair" name="checks" alt="Le rapport de Run checks : index.html contient un lien vers /release-notes/, dont la cible est introuvable" expand}

Maintenant, réparez la page :

1. Supprimez le paragraphe de `content/index.md`.
2. Enregistrez le fichier.

M-Press exécute de nouveau les vérifications. Le rapport affiche **The generated site is
ready to publish.**

## Construire le site pour les lecteurs

Appuyez sur Ctrl+C dans le terminal pour arrêter le mode développement. Ensuite, exécutez
ces commandes :

```sh
mpress build --strict
mpress check
```

Le répertoire `site/` contient maintenant le site pour vos lecteurs. Ce répertoire ne
contient ni la barre de développement, ni l'éditeur de projet, ni les brouillons.

Vous avez configuré, modifié et vérifié un site en mode développement.

## Continuer

- [Essayer les autres fonctionnalités](/tutorials/dev-mode/#what-you-can-do) dans votre propre projet.
- [Lire la référence de configuration](/configuration/).
- [Déployer le site](/deployment/).
