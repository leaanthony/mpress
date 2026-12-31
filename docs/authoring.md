---
title: Markdown and HTML
description: Structure M-Press content with Markdown, HTML, frontmatter, links, assets, and drafts.
order: 5
---

Content files use `.md` or `.markdown`. M-Press supports CommonMark plus tables,
task lists, strikethrough, footnotes, typographic substitutions, and automatic
heading IDs.

## Development workflow

Run `mpress dev` and open the generated site. A development bar appears at the
bottom of every page. Its **M** button opens the project editor. Use the project
editor to change the configuration, run release checks, publish the site, or open
the project guide again. To try each tool once, follow
[Work in development mode](/tutorials/dev-mode/).

When you start with `mpress contribute`, the first editing action opens **Setup**
if the checkout is not on a work branch. Continue in the current checkout, clone a
repository, or create and clone a GitHub fork. M-Press creates a work branch before
it opens the editing tools.

For the shortest existing-repository workflow, clone and start it from one CLI
command:

```sh
mpress dev --repo git@github.com:example/docs.git \
  --checkout ../docs-work \
  --branch docs/improve-site
```

The development UI opens editing tools directly because the checkout is already
on the prepared branch. If you clone or fork from **Setup** instead, copy the
single `mpress dev "/path/to/checkout"` command shown when preparation finishes.

A published site can provide an even shorter reader workflow. The **Contribute**
action gives the reader one command that downloads M-Press and runs
`mpress contribute <page-url>`. M-Press finds the repository and source file,
prepares a local branch, opens the matching page, and asks what the reader wants
to improve. See [Contribute from a published page](/how-to/enable-site-contributions/).

The project editor opens as a page of its own. **Back to site** returns to the page
that you were reading. Site title, colour scheme, accent colour, and hover colour
update as you change their fields. If you leave without saving, the earlier values
return. Saving validates `mpress.yaml`, rebuilds the site, and keeps the new values.

Edit Markdown in your normal text editor. M-Press watches project files, rebuilds
the site, and reloads the browser after a successful change. The development bar
and write endpoints are not included in `mpress build` output.

## Write in the browser

The project editor shows the blog tools when `content/blog` contains a post. Select
**Posts** and open a blog post. Use **Write** for visual editing or **Markdown** for
the source. Both editors accept dropped image files and pasted screenshots. The image
tool provides the same workflow when you prefer to choose a file.

Drop one image to use it in every colour scheme. Drop two images whose filenames
contain `light` and `dark` to create a theme-aware pair. M-Press lets you confirm
the image description, crop, position, brightness, and filename before it saves
the files under `static/images/`.

The editor saves an ordinary Markdown image for one file. It saves the native
`@image` form for a light and dark pair. You can move between **Write** and
**Markdown** without losing that source.

## Test a page with Lighthouse

Open the project editor and select **Lighthouse audit**. M-Press tests the page
that is open in the browser and reports scores for performance, accessibility,
best practices, and SEO. You can use the mobile or desktop test profile.

The audit is optional. Building and serving an M-Press site does not require
Node.js. The audit uses a globally installed `lighthouse` command when one is
available. Otherwise, it can run Lighthouse through `npx` after you explicitly
start the audit. Current Lighthouse releases require Node.js 22 or later and a
local Chrome or Chromium installation.

Set `MPRESS_LIGHTHOUSE` to the path or command name of a Lighthouse executable
when it is installed in a non-standard location.

## Connect an agent with MCP

`mpress dev` includes an MCP server in the same binary. The terminal prints the
endpoint and a random server token when development starts:

```text
M-Press MCP:    http://localhost:3000/__mpress/mcp
MCP token:      4c21...
```

Configure an MCP client to use Streamable HTTP and send the token as a bearer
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

The MCP server can inspect the project, list and edit source files, update the
complete configuration, run checks, capture versions, and deploy configured
targets. File and configuration writes require the revision returned by the
corresponding read tool. M-Press creates a backup and rebuilds the site after a
successful change.

The MCP endpoint does not accept the token in its URL. Send the same token on
every request using the `Authorization` header. Restarting `mpress dev` creates
a new token unless you supply a stable token with `mpress dev --token VALUE`.

## Last updated dates

Each page shows when its source file last changed. In a Git repository that is
the committer date of the file's last commit, so a fresh checkout shows the same
dates as your own. A translation has the date of its own file. A file that is
untracked or has uncommitted changes uses the filesystem time, as does every file
outside a repository.

Build servers often fetch only the newest commit. M-Press then has no history to
read: it prints a notice and uses filesystem times. Fetch the history before the
build, without the file contents it does not need:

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

`title` is recommended. Without a title, M-Press uses the first heading and then
the filename. `slug` overrides the route. `order` controls generated navigation
ordering. Drafts appear in `mpress dev` and `mpress build --drafts`. They do not
appear in a normal release build.

The default layout is a documentation article. Set `layout: landing` to replace
the documentation columns with an authored Markdown layout. The common header
remains. M-Press does not add an automatic heading or page links to a landing
layout. See [Create a Markdown landing page](/how-to/custom-landing-page/).

## Routes

| Source | Route |
| --- | --- |
| `index.md` | `/` |
| `installation.md` | `/installation/` |
| `guides/index.md` | `/guides/` |
| `01-guides/02-build.md` | `/guides/build/` |

Numeric prefixes help order files without becoming part of the public URL.
`guide.md` and `guide/index.md` therefore collide; strict builds report the
problem rather than picking one silently.

## Links and assets

Root-relative documentation links are usually the clearest:

```md
[Install M-Press](/getting-started/)
![Application window](/images/application.png)
```

Place the image at `static/images/application.png`. Run `mpress check` after
building to catch missing targets and fragments.

## Light and dark images

Use the native image component when one image does not work in both colour
modes:

```md
@image{light="/images/architecture-light.png" dark="/images/architecture-dark.png" alt="System architecture"}
```

Both files remain ordinary static assets. M-Press shows the image that matches
the visitor's selected colour mode. Always provide useful alternative text.

Add the `expand` option when readers need to inspect a larger version. Clicking
the image opens it in a centred overlay. Readers can close the overlay with its
close button, the background, or the Escape key.

```md
@image{src="/images/architecture.png" alt="System architecture" expand}
```

Add `caption` to show a line of text under the image. The caption is plain
text and is translated with the page. The alternative text still describes the
image for readers who cannot see it, so give both.

```md
@image{light="/images/window-light.png" dark="/images/window-dark.png" alt="The settings window, with dark mode turned on" caption="Settings after the first launch."}
```

## PAIR screenshots

One [PAIR](https://github.com/leaanthony/pair) file can hold several screenshots
and their light and dark versions. M-Press 1.0.37 and later can display any
of them. Change the site theme or expand this example to see it in action.

@image{src="/images/dialogs.pair" name="1" alt="Completed file export" expand}

### Pack your screenshots

Install the PAIR command with Go 1.26 or later on the machine where you prepare
screenshots. Every 1.x release of PAIR works with M-Press.

```sh
go install github.com/leaanthony/pair/cmd/pair@latest
```

If `pair` is missing from your `PATH`, add the directory printed by
`go env GOBIN`, or `$(go env GOPATH)/bin` if that setting is empty.
From the folder containing
`mpress.yaml`, put your original 8-bit PNGs in `screenshots/`. Name each file
`name.mode.png`. For two screens called `login` and `settings`, provide both
modes for each screen. The light and dark versions of a screen must have the
same pixel dimensions. If a screenshot has a colour profile, PAIR keeps its
colours.

```sh
mkdir -p static/images
pair pack -o static/images/app.pair \
  screenshots/login.light.png screenshots/login.dark.png \
  screenshots/settings.light.png screenshots/settings.dark.png
pair info static/images/app.pair
```

Check that `pair info` lists both screen names and the `light` and `dark`
modes. For a single mode, pack plain names such as `login.png` and
`settings.png` together.

### Display a screenshot

Use the public path without the `static/` prefix. A plain URL shows the first
image. Append `#` and a name to select another one. Always give the name if a
file holds several images. Without a name, the browser downloads the whole file.

```md
![Sign-in screen](/images/app.pair)
![Account settings](/images/app.pair#settings)
```

Use `@image` for an expandable screenshot or to pin a mode.

```md
@image{src="/images/app.pair" name="settings" alt="Account settings" expand}
@image{src="/images/app.pair" name="login" mode="dark" alt="Sign-in screen in dark mode"}
```

Omit `mode` to follow the reader's theme. If the selected mode is absent,
PAIR uses the first mode in the file. The `name` value must match a stored
name exactly. For example, the [demo file](/images/dialogs.pair) above stores
its completed export under the name `1`.

### Pages with many screenshots

On a page with PAIR screenshots, only the first picture loads with the page. The
others load when the reader comes near them. M-Press writes the size of each
picture into the page. The text does not move when a picture arrives, and links
to a section stay exact.

The same applies to the PNG, GIF, and WebP pictures on such a page. Every other
page gets their sizes too, and its pictures load as before. M-Press does not change a picture if it cannot read the size, or if your HTML gives the
picture a class, a style, or a size. On a landing page, the rules apply only to
PAIR screenshots.

To load a later picture with the page, write it in HTML:

```html
<img src="/images/app.pair#settings" alt="Account settings" loading="eager">
```

If a reader prints the page, the alt text replaces PAIR screenshots that have not
loaded yet.

### Preview and publish

Run `mpress dev` and switch between light, dark and system themes. Stop the
preview, then build the site and check the asset paths.

```sh
mpress build --strict
mpress check
```

Commit the `.pair` file alongside your Markdown. CI only needs M-Press to
build the site. M-Press copies the file unchanged and includes a local
decoder on pages that use it. Servers with HTTP range support can send
just the required blocks. Other servers send the whole file. If JavaScript
is disabled or decoding fails, readers see the alt text.

## Ordinary HTML

HTML passes through the renderer when Markdown is not sufficient:

```html
<details>
  <summary>Show advanced details</summary>
  This remains ordinary, portable HTML.
</details>
```

M-Press does not execute JSX or framework components. An unknown uppercase MDX
component such as `&lt;ProductDemo /&gt;` becomes a visible warning marker and an
error diagnostic. This prevents migration content from vanishing unnoticed.
