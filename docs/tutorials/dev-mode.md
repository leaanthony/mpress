---
title: Work in development mode
description: Set up a site in your browser, edit pages with live reload, and find broken links before you publish.
order: 3
---

Development mode shows your site in the browser while you work on it. It also gives
you the tools to design, check, and publish the site.

## What you can do

- **See every change in about a second.** Save a page in your text editor, and the
  browser [shows the result](/tutorials/dev-mode/#edit-a-page).

- **Design the site live.** Change the title and the colours
  [in a form](/tutorials/dev-mode/#set-up-the-site). The page shows them before you save.

- **Switch to phone or tablet size with one click.** The
  [preview](/tutorials/dev-mode/#preview-a-small-screen) shows the page as a small
  screen does.

- **Catch broken links before your readers do.** Select
  [**Run checks**](/tutorials/dev-mode/#find-a-broken-link) to test the
  links and files of the whole site.

- **Write blog posts in the browser.** Add a first post to `content/blog`, and
  [an editor](/authoring/#write-in-the-browser) appears. Drop in a light and a dark
  screenshot, and each reader sees the one for their theme.

- **Work with an AI agent.** [Connect an agent](/authoring/#connect-an-agent-with-mcp),
  and it can edit pages, change settings, and run the checks. You see its changes
  arrive in the browser.

- **Translate the site.** Add a language, and M-Press shows the passages that need a
  translation. Codex, Claude Code, OpenRouter, or OpenAI can
  [translate them](/translation/).

- **Score a page with Lighthouse.** The
  [audit](/authoring/#test-a-page-with-lighthouse) rates performance, accessibility,
  best practices, and SEO. It needs Chrome, and Node.js 22 or later.

- **Publish from the browser.** Send the site to your
  [Cloudflare Pages or Netlify](/deployment/) account, or download it as a ZIP file.

You write pages in your own text editor. Settings and blog posts also have editors in
the browser. The published site contains none of these tools.

## Start development mode

This tutorial uses the first four features on a new project. You need the `mpress`
executable. See [Install M-Press](/tutorials/first-site/#install-m-press).

Run these commands:

```sh
mpress init try-mpress
cd try-mpress
mpress dev
```

The first line that M-Press prints contains the address of the site:

```text
M-Press site:   http://localhost:3000
```

Open the address in your browser. Keep the terminal open while you work.

@note{type="info" title="If port 3000 is in use"}
If another program uses port 3000, M-Press stops with an error. Choose a different
port, for example `mpress dev --port 3001`.
@end

## Set up the site

The first visit to a new project opens the project guide:

@image{src="/images/dev-mode.pair" name="guide" alt="The project guide with its four steps: choose a starting point, configure the site, edit Markdown, and validate the output" expand}

1. Select **Start setup**.
2. Select **Continue** to keep the example pages.
3. Select **Open quick setup**.
4. In **Site title**, enter `Product documentation`. The title at the top of the
   page changes while you type.
5. Select **Save and rebuild**. M-Press writes the title to `mpress.yaml`.
6. Select **Continue to validation**.
7. Select **Finish setup**. The home page of your site opens.

Quick setup also contains the description, the public URL, and the colours of the
site:

@image{src="/images/dev-mode.pair" name="settings" alt="Quick setup with the new site title in the form and at the top of the page" expand}

## Edit a page

1. Open `content/index.md` in your text editor.
2. Replace the first paragraph with `Welcome to the product documentation.`
3. Save the file.

The browser shows the new text after about one second. You do not need to reload
the page.

@image{src="/images/dev-mode.pair" name="page" alt="The home page with the new text and the development bar at the bottom" expand}

## Read the development bar

The development bar stays at the bottom of every page:

@image{src="/images/dev-mode.pair" name="bar" alt="The development bar with the M button, the build state, the page count, the build time, the error count, three preview sizes, and Run checks"}

| Part of the bar | Purpose |
| --- | --- |
| **M** | Opens the project editor. |
| **Ready** | Shows the state of the build. |
| **3 pages · 30ms** | Shows the number of pages and the time of the last build. |
| **No build errors** | Shows the number of errors in the last build. |
| Phone, tablet, and monitor icons | Show the page at a width of 390 pixels, 768 pixels, or the full window. |
| **Run checks** | Builds the site for publication, and checks its links and files. |

## Preview a small screen

1. In the development bar, select the phone icon.
2. Read the page at a width of 390 pixels.
3. Select the monitor icon to return to the full width.

@image{src="/images/dev-mode.pair" name="phone" alt="The home page in the 390-pixel preview, with the phone icon selected in the development bar" expand}

## Open the project editor

The project editor contains the settings and the tools of your project:

1. In the development bar, select **M**. The project editor shows the source file of
   the page that you were reading.
2. Select **Site**. The project editor shows the title that you entered.
3. Select **Back to site** to return to the page.

@image{src="/images/dev-mode.pair" name="editor" alt="The project editor with the site details open and the list of settings and tools at the side" expand}

The list at the side has these groups:

| Group | Contents |
| --- | --- |
| **Essentials** | The source file of the page, the site details, the logo, the colours, and the search |
| **Content** | The links and the languages |
| **Quality and delivery** | The accessibility menu, the checks, the Lighthouse audit, the knowledge base, and the publishing tools |
| **Advanced** | The project directories and the page layout |
| **Help** | The project guide |

More entries appear when your project uses them. For example, **Blog** appears when
`content/blog` contains a post.

A settings page changes `mpress.yaml` only when you select **Save and rebuild**.

## Find a broken link

Add this paragraph to `content/index.md`. The paragraph links to a page that does not
exist:

```md
Read the [release notes](/release-notes/).
```

Save the file. Then select **Run checks** in the development bar.

The report shows the page and the link without a target:

@image{src="/images/dev-mode.pair" name="checks" alt="The Run checks report: index.html links to /release-notes/, and the target is not found" expand}

Now repair the page:

1. Remove the paragraph from `content/index.md`.
2. Save the file.

M-Press runs the checks again. The report shows **The generated site is ready to
publish.**

## Build the site for readers

Press Ctrl+C in the terminal to stop development mode. Then run these commands:

```sh
mpress build --strict
mpress check
```

The `site/` directory now contains the site for your readers. The directory does not
contain the development bar, the project editor, or drafts.

You have set up, edited, and checked a site in development mode.

## Continue

- [Try the other features](/tutorials/dev-mode/#what-you-can-do) in your own project.
- [Read the configuration reference](/configuration/).
- [Deploy the site](/deployment/).
