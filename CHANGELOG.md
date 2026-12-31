# Changelog

## Unreleased

## v1.0.45 — 2026-12-31

### Fixed

- Small headings, links and icons in development mode follow the colours that a project sets for development mode in its own stylesheet. In v1.0.44, they had a colour of the site instead. They were nearly invisible when a project kept development mode dark on a light site.

## v1.0.44 — 2026-12-31

### Fixed

- In the blog post editor, each code block has its own copy button inside the block. Before, the buttons of all code blocks were on top of each other over the toolbar, so a click always copied the last block. The button shows one icon, and a check mark after a click.
- Development mode can be read with every accent colour, in the light and the dark theme. When the accent colour of a project is too light for white text, the primary buttons and the active tool in the project editor have a darker background. Small headings, links, icons and the marks for required fields use the accent text colour of the site. Hints in empty fields have more contrast. Published sites do not change.

## v1.0.43 — 2026-12-31

### Added

- [Work in development mode](docs/tutorials/dev-mode.md), a tutorial in English and French with light and dark screenshots. It starts with a list of what development mode can do, and covers the project guide, live reload, the development bar, screen previews, the project editor, and the checks.

### Fixed

- In the light theme, the panels of development mode are light. Many of them had dark text on a dark background: the timing panel after Run checks, the starting points in the project guide, the publishing choices, notices, lists, menus, image dialogs, and the screens that `mpress contribute` opens over the site. Error messages, links and small print are darker, and the preview of the dark-mode logo has a dark background. The dark theme does not change.
- The home page and the features page of the documentation show the project editor in the light theme. The light screenshot showed only the list of tools, with an empty area beside it.
- The documentation describes the project editor where it still named the earlier M-Press menu and settings panel.

## v1.0.42 — 2026-12-31

### Fixed

- Every page now states the size of its PNG, GIF and WebP pictures, not only pages with PAIR screenshots, so the text no longer moves when a picture arrives. Pictures on other pages load as before.
- Admonition titles have enough contrast against their background in the light and dark themes. They are now the admonition colour mixed with the text colour.

## v1.0.41 — 2026-12-30

### Fixed

- "Last updated" comes from each page's last Git commit instead of the time its file was written, so a build from a fresh checkout no longer shows every page as updated that day. Untracked and modified files, projects outside Git and shallow clones keep the filesystem time; a shallow clone prints a notice.

## v1.0.40 — 2026-12-30

### Performance

- `mpress check site` reads each page once and checks pages on all available CPUs. On a 3,741-page site it takes 4 seconds on four cores instead of 27.
- `mpress translate check` and `translate audit` no longer lay out D2 diagrams while comparing headings. On the same site `translate check` takes 14 seconds on four cores instead of 33.

### Added

- `mpress translate check --warn` reports audit findings as warnings while missing, empty and orphaned translations still fail.
- `mpress check site --alias-host HOST` also checks absolute links to another host that serves the same site.

## v1.0.39 — 2026-12-27

### Performance

- Pages with [PAIR screenshots](docs/authoring.md#pages-with-many-screenshots) load only the first picture with the page and the others when the reader comes near them. On a page with 109 PAIR pictures and ten others, the pictures in the first screen appear after 0.7 s instead of 5.5 s on a simulated phone, and after 0.2 s instead of 1.3 s on a desktop. M-Press writes the size of each picture into such a page, so the text does not move when a picture arrives and links to a section stay exact. Pages without PAIR pictures are unchanged.

### Changed

- The PAIR decoder now comes from the PAIR Go module instead of a copy from before PAIR 1.0.0. It keeps text readable in pictures shown at less than half their size, frees the memory of waiting pictures far from the screen, and shows Display P3 colours where the browser can.

## v1.0.38 — 2026-12-23

### Added

- `@image` takes a [`caption`](docs/authoring.md#light-and-dark-images): plain text shown under the image in a figure, and translated with the page.

## v1.0.37 — 2026-12-23

### Added

- Markdown and `@image` now display [PAIR screenshots](docs/authoring.md#pair-screenshots) by name, follow the reader’s theme and support fixed modes and expansion. Only pages using PAIR load the bundled decoder.

## v1.0.36 — 2026-12-23

### Performance

- Local translation audits reuse freshly parsed Markdown and process independent files concurrently when multiple CPUs are available. Reports preserve source order and consistently identify a mismatched token when several differ.
- Large multilingual sites now distribute parsing and knowledge indexing across available CPUs. Single-CPU builds process pages and cache writes inline. Unchanged builds can reuse a verified knowledge bundle, and builds with CSS purging disabled avoid rewriting every HTML file. See the [Wails v3 measurements](audit/lean-fast-2026-09-30/wails-build.md) for timings, peak memory and reproduction steps.

## v1.0.35 — 2026-12-22

### Fixed

- A carousel keeps one height as its slides change. Hidden slides used to take no space, so a carousel of pictures with different shapes grew and shrank with each slide: its arrows moved out from under the pointer, and the page below jumped. Slides now share one place and the hidden ones keep their space, so a carousel is as tall as its tallest slide. Without scripts, every slide still shows, one after another.

### Security

- Builds use Go 1.26.12 and `golang.org/x/net` v0.64.0, which fix GO-2026-7037, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052 in `net/http`, `mime/multipart` and `x/net`.

## v1.0.34 — 2026-12-02

### Changed

- The knowledge index names each section by its position in `chunks.json` instead of repeating its 24-character ID in every posting. Those IDs barely compress, so the index is about four times smaller: for a 2,110-page, ten-language site it drops from 26.3 MB to 6.9 MB compressed, back under the 25 MiB per-file limit of static hosts such as Cloudflare Pages. Bundles built this way use knowledge schema 3, which earlier mpress versions refuse to load; schema 1 and 2 bundles, including captured versions, still load. Loading also verifies the bundle digest before decoding any artifact, and rejects a posting that names a section outside `chunks.json`.

## v1.0.33 — 2026-11-26

### Fixed

- Pages cached by one mpress binary are no longer served by another. The parse cache now names the mpress build (its version and commit, and for a build with uncommitted changes its executable), so after an upgrade every page renders with the new version instead of showing what the old one wrote, such as `@explained` code without its colours.

## v1.0.32 — 2026-11-25

### Fixed

- Explained code (`@explained`) draws its code with the same syntax colours as a code block, and its explanations render inline Markdown, so `inline code`, emphasis and links in an explanation show as such instead of as raw Markdown. Its tooltip keeps that formatting. Numbered lines show their marker in a gutter at the start of the line, so a long line no longer runs under its marker. Beads `mp-96f`.

### Security

- Builds use Go 1.26.11, which fixes GO-2026-6859 in `net/http`.

## v1.0.31 — 2026-11-06

### Fixed

- The targeted retry of a segment that failed emphasis validation now explains the CommonMark rule behind most such failures (a closing marker after punctuation and before a letter or CJK character does not close), so Chinese, Japanese and Korean pages with bold lead-ins translate.

## v1.0.30 — 2026-11-06

### Fixed

- A translation model that breaks protected content (a URL, number, inline code or emphasis marker) in one segment no longer fails the whole page. The failing segment is retranslated alone, with the validation failure attached, up to eight times per page before the page is rejected.

## v1.0.29 — 2026-11-03

### Added

- `mpress translate adopt` creates tracking state for translations that were committed as plain content, without changing any translated text. With `--since <git rev>` it pairs each translated segment with the source it was made from, so segments whose source changed afterwards stay stale and inserted ones stay missing; misaligned pages are refused and listed. `--accept-drift` adopts against the current source. Adopted segments are recorded as `adopted` (provider `adopted`, with `adoptedFrom`), claim no review, and are not replaced by `--scope all` without `--force`.
- `translate status` and `build` warn when `.gitignore` ignores the translation state directory.

## v1.0.28 — 2026-11-03

### Added

- Builds and `mpress check` warn when a `<video>` has no H.264 MP4 source (AV1-only, HEVC-only and VP9-only videos do not play on every iPad or iPhone). `mpress build` converts the first local source with ffmpeg to an H.264/AAC MP4 beside it and adds it as a fallback `<source>`; conversions are cached by content. Without ffmpeg the warning links to a platform-appropriate download. Development builds only warn.

## v1.0.27 — 2026-10-31

### Added

- Opt-in `check external` audits generated HTTP(S) references across locales, deduplicates destinations and distinguishes missing pages from inconclusive network results.
- Local `translate sync-links` previews or applies narrowly verified inline URL corrections while retaining translated prose, state and audit exceptions.

## v1.0.26 — 2026-10-30

### Security

- Update the HTML parser dependency to fix excessive processing time on crafted HTML (GO-2026-6860), restoring the CI security gate.

### Testing

- Add a focused browser regression for reader tools on a strict build: with scripts blocked at phone and desktop widths the accessibility, theme and contribution launchers are absent while content and native utility links stay usable, and with scripts enabled the theme switch, accessibility preference and contribution dialog still work. Beads `mp-b52.2.11`.

- Add a focused browser regression for the file-tab and preview-tab families on a strict build: with scripts blocked at phone and desktop widths every panel is readable under its visible label and no tab buttons are presented, while the enhanced groups keep one selected panel, click and Home/End behaviour and stay independent. Beads `mp-b52.2.11`.

- Add a focused browser regression for ordinary tabs on a strict build: with scripts blocked every panel of two independent groups is readable under its visible label and no tab buttons are presented, while the enhanced tablist still selects exactly one panel by click and supports Home/End. Add a parse-cache upgrade check for the new panel labels. Beads `mp-b52.2.11`.

- Add a focused real-browser regression for the phone documentation sidebar with JavaScript blocked: the sidebar is in normal flow with 44px touch targets, the document still scrolls, a sidebar-only `/reference/` destination opens by tap and keyboard, and the enhanced menu and search still open on the same minified build. Beads `mp-b52.2.11`.

- Add a focused real-touch browser regression for wide reader content: phone swipes inspect off-screen code, terminal, plain-table and data-table content without moving the document, after which a vertical body swipe still advances the page. Beads `mp-b52.2.4`.

- Add a focused real-touch browser regression for the phone landing primary navigation: open the 44px trigger, focus the first link, swipe an overflowing 20-link dropdown to its last configured link while the document stays put, follow it, return, dismiss by Escape and outside tap, then keep scrolling the document. Beads `mp-b52.2.4`.

### Fixed

- Hide unavailable API playground Send actions when scripts are blocked while preserving the request reference. Beads `mp-b52.2.11`.

- Hide the tutorial progress bar, completion count and reset button when JavaScript is blocked, so readers no longer see progress stuck at `0/2` or a reset control that does nothing. Authored titles, steps and native checkboxes stay unchanged, and enhanced progress, persistence and reset keep working. Beads `mp-b52.2.11`.

- Keep all testimonial quotes and attributions readable and accessible when scripts are blocked; hide inert navigation and initialise enhanced visibility correctly. Beads `mp-b52.2.11`.

- Hide the calendar month navigation buttons when JavaScript is blocked, so script-blocked readers no longer see previous/next controls that cannot change the month. Authored month grids, titles and content stay readable, and enhanced calendars keep localised labels, keyboard navigation and independent instances. Beads `mp-b52.2.11`.

- Show every authored carousel slide and hide its inert controls when JavaScript is blocked, so readers with scripts disabled keep all slide content and links; enhanced carousels keep their one-slide navigation. Beads `mp-b52.2.11`.

- Show the theme focus ring on the visible tutorial checkmark when its hidden checkbox receives keyboard focus, so keyboard readers can see which step checkbox is active. Progress tracking, component markup and the reset behaviour are unchanged. Beads `mp-b52.2.8`.

- Preserve disabled option groups in enhanced select controls: unavailable choices are skipped by keyboard and cannot be selected by pointer, while opening with an unavailable current choice focuses an enabled option. Beads `mp-b52.2.8`.

- Hide the accessibility selector, theme toggle and contribution trigger when JavaScript is blocked, so readers do not see controls that cannot change preferences or open their dialog. Native language and version popovers and the document stay unchanged; enhanced readers keep all three controls. Beads `mp-b52.2.11`.

- Keep every file-tab and preview-tab panel readable under its own label when JavaScript is blocked, instead of leaving non-first panels hidden behind inert tab buttons. The fallback is scoped to each group's direct children so nested tab groups are unaffected; enhanced tabs are unchanged. Beads `mp-b52.2.11`.

- Keep every ordinary tab panel readable under its own label when JavaScript is blocked on any screen: panels are no longer left hidden behind inert tab buttons, while the enhanced tab list, selected panel, keyboard navigation and independent tab groups keep their existing behaviour. Bumps the parse cache to `v31`. Beads `mp-b52.2.11`.

- Keep the documentation sidebar readable in normal flow when JavaScript is blocked on phones: links, touch and keyboard stay usable, the document still scrolls, and the inert sidebar and search launchers are hidden. The enhanced phone menu, search and desktop sidebar keep their existing behaviour. Beads `mp-b52.2.11`.

- Keep configured primary header links visible in normal flow when JavaScript is blocked on phones and tablets, so readers can still follow them from landing and documentation pages. The compact menu and toggle now appear only after the theme's enhancement marker runs, while the enhanced phone menu and desktop links keep their existing behaviour. Beads `mp-b52.2.19`.

- Report a lexically invalid configured custom stylesheet during a minifying build with the configured filename and a byte offset relative to the authored file, instead of only an offset into the combined generated CSS, and label minify failures in generated CSS distinctly. A failed build still preserves the published site and authored bytes, non-minifying builds accept the same source unchanged, and correcting the stylesheet recovers the intended styles. Beads `mp-b52.3.11`.

- Make the default theme's tab strip the horizontal scroll owner so phone readers can swipe to and tap later platform tabs instead of losing them off-screen; tab labels keep their width, keyboard End/Home focus scrolls the selected tab into view, and short desktop groups are unchanged. Beads `mp-b52.2.18`.

- Recognize YAML frontmatter in a Markdown file that starts with one UTF-8 byte-order mark when importing it as MPD, so metadata such as `title`, `layout`, `slug` and `draft: true` is converted instead of leaking into the body and accidentally publishing the page; interior U+FEFF characters and all accepted YAML are unchanged. Beads `mp-b52.3.12`.

- Ignore one leading UTF-8 byte-order mark when reading Markdown so a BOM-prefixed page still recognizes its YAML frontmatter (title, layout) instead of rendering the header as body text; interior markers and all accepted YAML stay unchanged, and the parse cache version is bumped. Beads `mp-b52.3.7`.

- Keep configured header links accessible on phones and tablets through a right-aligned navigation menu, including landing pages. Support keyboard focus, Escape and outside-click dismissal, and resizing back to desktop. Beads `mp-b52.2.17`.

- Keep an odd run of backslashes immediately before `@button` or `:::button` from expanding into generated button HTML, so escaped examples stay literal in reader instructions while even runs still render live buttons (and adjacent buttons are unaffected); bump the parse cache version so cached pages pick up the fix. Beads `mp-b52.3.7`.

- Preserve explicit punctuation escapes (`\*`, `\_`, `\[`, `\#`, escaped backticks and pipes) when rendering MPD back to Markdown, so authored literal stars, underscores, bracketed text and hashes stay literal through repeated format conversions instead of becoming emphasis, links or headings; bump the parse cache version so cached pages pick up the corrected rendering. Beads `mp-b52.3.8`.

- Convert each table cell independently so an unmatched literal backtick and a matched code cell of the same delimiter width stay separate cells, and escape every tick of an unmatched run so a width-2 literal stays two literal ticks. Beads `mp-b52.3.8`.

- Preserve an explicitly escaped backtick and choose a code-span delimiter wider than any internal backtick run when rendering MPD back to Markdown, so repeated conversions keep literal instructional code intact; bump the parse cache version so cached pages pick up the corrected rendering. Beads `mp-b52.3.8`.

- Keep a table cell's literal backtick next to a wider backtick code span intact during Markdown conversion by requiring the closing delimiter to match the opening width exactly, so rendered cell and code text stay literal instead of gaining stray backticks or unclosed-code warnings. Beads `mp-b52.3.8`.

- Stop rich-table conversion from escaping the rest of a row when a cell contains an unmatched backtick, so valid native tables with literal backticks or adjacent live actions convert in both directions. Keep matched single- and double-backtick code spans containing pipes intact. Beads `mp-b52.3.8`.

- Keep inline code spans that wrap across physical lines inside blockquotes and list items literal during Markdown/MPD conversion, so every example keeps its exact text and container instead of gaining escaped backticks or a soft-wrap backslash. Beads `mp-b52.3.7`.

- Preserve component syntax in inline code examples, including lists and quotes, and refresh previously cached pages on rebuild. Beads `mp-b52.3.7`.

- Preserve expandable images and preview-tab source panels when converting documentation between Markdown and MPD. Beads `mp-b52.3.8`.

- Recheck the selected project directory after a queued export waits for a running build, refusing with actionable restart guidance instead of exporting a different project installed at the old path. Preserve both directories and keep ordinary exports working after restoration. Beads `mp-b52.1.3`.

- Preserve descendant selectors in nested CSS so rules such as `& :not(...)` keep styling child elements after minification. Beads `mp-b52.3.6`.

- Preserve comment-only boundaries during CSS minification so compound selectors keep matching the intended elements. Keep real descendant whitespace, value token separation and license comments. Beads `mp-b52.3.6`.

- Preserve values and references in template interpolations and escaped identifiers during JavaScript minification. Keep binding names when their references cannot be safely analyzed, while still compacting the script. Beads `mp-b52.3.6`.

- Restore phone navigation by preventing invisible search-button text from intercepting taps on nearby controls. Preserve localized search results and keyboard focus. Beads `mp-b52.2.16`.

- Generate imported themes that keep text titles inside the header instead of letting long titles wrap over the page chrome. The full title remains the brand link's accessible name, short titles and logo branding keep their current size, and phone headers stay unchanged. Beads `mp-b52.2.15`.

- Prevent Markdown/MPD round trips from silently deleting pricing plans and testimonials. Preserve plan names, prices, links, features and recommendations alongside quotes, attribution and controls; keep native structured components and literal examples working. Existing projects receive the corrected pages on their next rebuild through the parse-cache epoch bump, without editing source or clearing caches. Beads `mp-b52.3.8`.

- Keep embedded reader-control demos working when importing Markdown: the accessibility demo now stays a real container, so its controls render and the surrounding section, prose and neighbouring components keep their boundaries instead of failing the build. Beads `mp-b52.3.8`.

- Preserve compact buttons inside prose during Markdown/MPD conversion and refresh cached pages so their labels, destinations and variants keep working. Beads `mp-b52.1.6`.

- Preserve compact button actions and appearance during Markdown/MPD conversion, keeping reader accessibility controls working and ordinary link destinations, sizes and icons intact. Retain variant precedence, quoted spaces and pipes, and literal examples. Beads `mp-b52.3.8`.

- Keep directive and tab-label examples inside backtick, tilde and longer code fences literal during Markdown-to-MPD conversion, so a valid `@note`/`:::note` container or tabs group converts instead of failing as unclosed. Real nested directives and tabs still convert, and genuinely unclosed directives are still refused. Beads `mp-b52.3.8`.

- Remove the large empty space around table search on phones so readers can reach the data with less scrolling. Preserve desktop layout and existing table controls. Beads `mp-b52.2.14`.

- Preserve interactive table rows and controls during Markdown/MPD conversion, and stop rendering an extra separator row. Keep literal code-cell pipes and ordinary table alignment intact. Beads `mp-b52.3.8`.

- Reject translation-state migrations when a saved review has changed since planning, and retain saves that collide with publication with recovery details for retry. Beads `mp-b52.1.6`.

- Preserve completed translation review saves through already-open file handles during document conversion, reporting the retained state copy for recovery and retry. Beads `mp-b52.1.6`.

- Recheck consumed documents before discarding conversion recovery copies, preserving completed saves through already-open file handles and reporting where to recover them. Beads `mp-b52.1.6`.

- Preserve completed settings saves through already-open file handles during document conversion, reporting the recovery copy when cleanup cannot safely proceed. Beads `mp-b52.1.6`.

- Preserve saved settings and guide/glossary references during document conversion, including references added outside the editor. Report unreadable or invalid saved settings before any files change; reload valid settings to retry. Beads `mp-b52.1.6`.

- Refuse development-server operations when the selected project directory has moved, been replaced or its alias has changed targets. Report how to restart instead of rebuilding another project at the old path; restoring the original directory permits retry. Beads `mp-b52.1.3`.

- Return optional configuration maps and lists as empty objects and arrays instead of JSON `null` from the authoring MCP server and REST settings endpoint, so reading, editing the title and saving the complete configuration works without client-side normalisation. Beads `mp-b52.3.10`.

- Refuse builds and exports whose static tree contains an unreadable entry, such as a dangling asset link, and keep the previous published site or archive intact instead of silently publishing an incomplete result. Projects without an optional static directory still build normally. Beads `mp-b52.1.4` (audit S04).

- Keep site settings saved at the very end of a format conversion: the final configuration publication never replaces a newer author save. The conflict is reported and the newer settings, original configuration and documents are retained. Beads `mp-b52.1.6`.

- Detect conflicting site-settings saves when converting style-guide or glossary paths, preserving newer settings and restoring the original documents. Beads `mp-b52.1.6`.

- Preserve translation approval and model changes saved during failed conversion recovery, with diagnostics that identify retained recovery copies. Beads `mp-b52.1.6`.

- Keep retained conversion recovery documents out of generated pages and reader indexes, including live preview. Beads `mp-b52.1.10`.

- Leave a failed conversion's named recovery directory untouched when the author retries: retained originals and any documents inside them keep their names, bytes, modes and aliases instead of being converted again. Ordinary hidden author directories and an explicitly selected conversion directory still convert. Beads `mp-b52.1.6`.

- Preserve edits, replaced aliases and permission changes made to generated documents during failed conversion cleanup. Report any retained recovery copy instead of deleting newly saved work. Beads `mp-b52.1.6`.

- Preserve source files and aliases recreated while a failed conversion rolls back. If restoring a consumed source encounters newly saved work, leave that work intact and report the retained recovery copy. Beads `mp-b52.1.6`.

- Refresh authoring settings and the served preview after successful configuration changes, including moving the document root when `outputDir` changes. Invalid or failed builds preserve the last usable preview, while guarded configuration snapshots and revision checks protect concurrent settings operations. Beads `mp-b52.3.2`.

- Refresh live preview after creating, deleting, renaming or editing files even when timestamps do not advance, including changes within large assets and configured navigation outside the content directory. Save bursts are coalesced, scanning errors are reported, and generated output and unrelated files do not trigger rebuilds. Beads `mp-b52.3.1`.

- Keep the localized phone search launcher correctly sized and clickable: normalize its mobile button box so the 44px target stays in the header, and keep theme, accessibility and language controls visible and usable after search closes while focus returns to the launcher. Beads `mp-b52.2.13`.

- Give repeated interactive components on one documentation page independent identities. Tabs, carousels, data tables, preview/file tabs and API playgrounds allocate document-scoped IDs during rendering, keep local ARIA and popover references paired, and report duplicate authored IDs without rewriting them. Repeated builds and concurrent page renders now produce stable bytes. Beads `mp-b52.2.7`.

- Confine version captures to the selected build output subtree. Capture pins the output directory once and reads, walks and copies only through that pinned source, so an output asset link cannot package project-private files from elsewhere in the project while a rejected capture preserves the previous verified snapshot. Internal aliases within the output and internally aliased output directories still work. Beads `mp-b52.1.7`.

- Keep version capture and removal checks inside the existing store lock, preventing transient path errors while another capture replaces the same version. Beads `mp-b52.1.7`.

## v1.0.25 — 2026-10-26

### Fixed

- Generate the configured local RSS feed from published blog posts instead of preserving an empty imported placeholder. Include escaped titles and descriptions, canonical item links and GUIDs, dates and tags; exclude drafts, future posts and translated duplicates. Beads `mp-b52.13`.

- Restore original documents, permissions, internal aliases, translation state and configuration when a format conversion encounters an ordinary filesystem error. Reject duplicate planned targets before changing files, publish new document targets with exclusive no-replace staging so a destination created while conversion runs is never overwritten, and reject a source whose content changed after planning so an author edit made during conversion is preserved instead of discarded. If rollback detects changed content or cannot restore an original, report the retained recovery copies. Filesystems without hard-link support fail safely during new-target publication. This recovery does not provide concurrent-writer isolation or crash recovery. Beads `mp-b52.1.6`.
- Rename the header menu, search, theme and accessibility control IDs to `mpress-menu-toggle`, `mpress-search-toggle`, `mpress-theme-toggle` and `mpress-accessibility-toggle` so they cannot collide with Markdown heading anchors, updating the matching CSS and runtime selectors. Beads `mp-b52.2.6`.
- Keep the last published site in place when a build fails. Builds now generate into a validated staging directory and replace the published output only after generation and strict diagnostics succeed, restoring the previous output if promotion or post-promotion indexing fails. Version and knowledge indexing still uses final output paths, and the output directory permissions are preserved. Beads `mp-b52.1.5`.
- Preserve configured custom CSS during production purging, including runtime-created classes, escaped selectors and modern at-rules. Keep cascade order and minification while removing unused built-in styles. Beads `mp-b52.3.5`.
- Confine deployment assets to the selected output and reject files changed after hashing. Reject symbolic links and other non-regular output entries, and keep deployment configuration and output reads within the project. Beads `mp-b52.1.3`.

## v1.0.24 — 2026-10-26

### Fixed

- Synchronise source-owned code blocks and layout in existing translations even when no prose needs translating. Preserve manual prose, avoid provider requests for protected-only updates, create code-only target pages, and retain no-op runs without rewriting files. Beads `mp-b52.12`.

## v1.0.23 — 2026-10-26

### Fixed

- Repair preserved bold inline-code spans beside CJK text without treating visible code as an empty span. Missing code and genuinely empty spans remain rejected. Beads `mp-b52.11`.

- Preserve the intrinsic proportions of same-origin interactive SVG objects in articles, including tall contributor grids, while keeping explicit author sizing and safely ignoring inaccessible cross-origin documents. Beads `mp-b52.10`.

## v1.0.22 — 2026-10-25

### Fixed

- Automatically repair preserved bold delimiters that stop parsing beside CJK punctuation by emitting equivalent strong tags at the same placeholder boundaries. Missing, duplicated or reordered markers and empty bold spans remain rejected, and full protected-content validation still applies. Beads `mp-b52.8`.

## v1.0.21 — 2026-10-25

### Fixed

- Use each page’s frontmatter image for Open Graph and X cards, falling back to the site social image. Emit matching absolute image URLs and select large-image cards whenever an image is available. Beads `mp-b52.7`.

## v1.0.20 — 2026-10-25

### Fixed

- Restore mobile and tablet article navigation with a native section disclosure, keyboard focus and Escape handling, scrollable touch targets, and anchors below the fixed header. Keep the article bar behind site navigation, including existing Starlight-imported themes. Beads `mp-b52.2.12`; Wails [#6338](https://github.com/wailsapp/wails/issues/6338).

### Security

- Build releases with Go 1.26.10 and update the Go networking dependencies to clear the current vulnerability gate. Beads `mp-b52.5.9`.

## Earlier changes

### Fixed

- Preserve literal class and ID tokens from inline page scripts during production CSS purging, including class lists and template strings. Pages with runtime animation classes can retain their styles while removing unused CSS.
- Mark frontmatter hero images as eager, high-priority resources with asynchronous decoding for both light and dark themes.

### Previously merged

- Closed utility popovers no longer intercept mobile touch scrolling or keyboard focus. Thanks to [@dogukanoklu](https://github.com/dogukanoklu), M-Press's first community contributor, for [PR #6](https://github.com/leaanthony/mpress/pull/6).
Changes to existing M-Press behaviour, tests and performance are recorded here.

### Fixed — 2026-10-02

- Translation checks now share one pinned root across discovery, coverage, audit and hash-pinned exceptions. Coverage and exception readers reject external files while preserving internal aliases and reviewed hashes. Borrowed handles remain owned by callers. Beads `mp-b52.1.3`; migration/conversion, deployment and metadata qualification continues.
- Authoring conversion now confines document and translation-state IO, deletion and configuration saves to its pinned project root. Exclusive temporary writes preserve permissions and unrelated `.tmp` files; explicit CLI directory selection remains supported. Five authenticated regressions reproduce external reads/overwrites and temporary-file loss. Beads `mp-b52.1.3`/`mp-b52.1.6`; whole-conversion rollback remains open.
- Translation-state migration now pins the selected previous snapshot separately from the current project, confining configuration, triplet reads and state writes. Nine boundary regressions include an external state overwrite; valid aliases, original approvals, dry-run/idempotency and borrowed ownership remain supported. Beads `mp-b52.1.3`; deployment and metadata delegates remain under audit.

- Model comparison and workload estimation now share the pinned project filesystem for source and provider inputs. Five authenticated failing-before cases include comparison sending external content to both local test providers; safe aliases, read-only sampling and workload estimates remain supported. Removed obsolete ambient input readers from production. Beads `mp-b52.1.3` remains open for check, migration/conversion, deploy and metadata delegates.

- Translation audit and refinement now confine source, target, state and provider inputs through the same pinned root, including independent review and final re-audit. Fifteen failing-before cases cover external reads and three external overwrites; internal aliases and clean-segment preservation remain supported. Removed the unused ambient atomic writer. Beads `mp-b52.1.3`; remaining delegates stay open.

- Translation planning and execution now share the pinned project filesystem across source, target, state, provider inputs and relocation cleanup. External links and provider-time parent replacements are rejected; safe internal aliases remain supported. Style-guide/glossary limits apply before allocation. Generated documentation is unchanged. Beads `mp-b52.1.3` remains in progress for remaining delegates; see [archived S03.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/S03.md).

### Fixed — 2026-10-01

- Translation review now confines source/target/state reads, page-key discovery, review-state writes and old-sidecar cleanup to the pinned project root. Authenticated regressions reject five external boundaries, including an external state overwrite; eight internal alias cases preserve reviewed state and target bytes. Other translation operations remain under audit. Beads `mp-b52.1.3`; see [archived S03.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/S03.md).

- Knowledge loading now bounds manifest/artifact bytes, gzip expansion, each bundle, the combined mounted corpus and version enumeration. Truncated/checksum-invalid streams and unsupported index schemas fail; concurrent replacement/recovery is qualified. Full current and mounted Wails bundles remain supported, with generated files unchanged and loading cost measured. Beads `mp-b52.1.8`; limits are documented in `docs/knowledge.md`.

- Knowledge sections now have distinct deterministic identities for repeated or unnamed headings. Legacy bundles are repaired in memory after digest verification; duplicate page/term IDs fail explicitly. Mounted resources remain distinct from a current release with the same version and stable across release changes. Legacy reindexing cost is measured in [archived S08.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/S08.md); resource budgets are qualified. Beads `mp-b52.1.8` is closed.

- Knowledge reads now pin project/site/version/bundle boundaries and validate all artifact filenames before reading, rejecting external links and traversal from the authenticated authoring endpoint. Internal aliases, compressed digests and version-resource behavior remain supported; generated docs are byte-identical. Beads `mp-b52.1.3`/`mp-b52.1.8`; resource and identity qualification is recorded in [archived S08.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/S08.md).

- Contribution dialogs now scroll on phones and short windows, containing touch gestures while expanded setup and instructions remain reachable. Six native touch cases qualify commands, translation, copy and Escape/close focus; embedded viewer assets were regenerated. Beads `mp-b52.2.3`; see [archived B03.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/B03.md).

- Accessibility settings now use one scrollable panel on phones and short windows. The body can shrink at other sizes; focus scroll padding keeps controls clear of clipping edges. Real touch/keyboard checks cover all settings, colour options, width/font preferences, reset and close across ten viewport/text/theme cases, including 200% text simulation. Beads `mp-b52.2.2`; see [archived B02.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/B02.md).

- Snapshot mounting now pins the verified snapshot and output boundaries, rejecting linked destinations that overwrite external or protected files. Shared reader locks coordinate list/verify/mount with capture/removal. Legacy read-only stores, version navigation and safe aliases remain supported; nested manifest-named assets are published. Ordinary and mounted docs remain byte-identical. Beads `mp-b52.1.7`; recovery/platform and build-wide coordination qualification remains open.

- Snapshot capture now confines reads and writes, owns a unique workspace and preserves the previous snapshot across copy, manifest and promotion failures. Capture/removal writers coordinate across processes; failed rollback retains a recovery backup. Capturing `v1` preserves `v1.tmp`, and nested manifest-named assets are indexed correctly. Full-corpus snapshot checksums remain identical; capture performance cost is recorded in [archived S07.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/S07.md). Beads `mp-b52.1.7` remains open for mounting and reader coordination.

- Version listing, verification and removal now use rooted artifact/snapshot boundaries, reject unsafe labels and manifest paths/schemas, and preserve source/state/output when the artifact store overlaps them. Authenticated REST/MCP regressions reproduce the original external deletion. Ordinary and version-mounted documentation output remains identical. Beads `mp-b52.1.7` is now P0 and stays in progress for capture, overwrite recovery, concurrency and mounting; see [archived S07.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/S07.md).

- Export now rejects external project-state parents before creating a workspace, uses rooted workspace cleanup and archive reads, and retains safe internal state aliases. An authenticated HTTP regression catches temporary external writes; full Wails ZIP entry contents remain unchanged. Beads `mp-b52.1.3`; export/snapshot qualification continues.

- Confined direct REST/MCP authoring file operations, uploads, backups, trees and preview/site serving to the project using rooted IO; protected preview cleanup from source, state and published-output overlap. Delegated source/cache/static/CSS/navigation inputs now use the same boundary. Safe aliases and ordinary artifacts remain covered. Beads `mp-b52.1.3` stays in progress for the remaining delegates; see [archived S03.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/S03.md).
- Extended shared build/clean/preview guards to preserve configured navigation, translation glossary, writing guide and contributor guide files outside the main content directory. Added failing-before data-preservation checks for these cases.

### Fixed — 2026-09-30

- Page routes and language components now reject traversal and nonportable path forms. Canonical route/output preflight catches duplicate, multilingual, generated-file, static and snapshot collisions before replacing the current site; cached pages and direct page writes use the same contract. Root/nested/Unicode routes and supported static overrides remain covered. Beads `mp-b52.1.2`; see [archived S02.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/S02.md) for failing-before tests, artifact equivalence and remaining qualification.
- Build and clean now share canonical output validation and rooted removal, rejecting output that overlaps source, assets, configuration, Git or persistent state. Safe internal aliases, missing output directories, export and live preview remain supported; final output symlinks are replaced without deleting their targets. Sentinel regressions and identical ordinary-doc artifact hashes qualify Beads `mp-b52.1.1`; see [archived S01.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/S01.md).
- Retained literal runtime classes from inline scripts during production CSS purging, including whitespace-separated class lists and template literals. Added failing-before regression coverage at the purge and build boundaries.
- Marked both frontmatter hero theme images eager, high priority and asynchronously decoded. Prepared in [PR #7](https://github.com/leaanthony/mpress/pull/7); public CI passed, publication and field qualification remain pending.
- Prepared Wails documentation fixes for blocking CSS and reported legacy carousel/article images. The released M-Press 1.0.18 production build now safely purges CSS with page-local animation styles: 191,986 → 123,740 bytes. Repeated cold throttled v3 LCP medians improved 9–10%; this is laboratory evidence, not a claim that the reported field outliers are resolved.
- Closed utility popovers no longer intercept mobile touch scrolling or keyboard focus; open panels remain interactive. Thanks to [@dogukanoklu](https://github.com/dogukanoklu), M-Press's first community contributor, for [PR #6](https://github.com/leaanthony/mpress/pull/6).
- Regenerated the embedded MPD viewer CSS and its HTML cache keys for the popover fix, restoring viewer reproducibility tests.
- Added browser checks against generated production CSS for popover focus, hit testing, closing transitions and touch scrolling, including builds with accessibility disabled.

### Maintenance — 2026-10-05

- Moved generated audit evidence and detailed reports to the preserved archive; retained a concise summary, portable replay scripts and browser checks. Kept the Beads export and minimal setup, removed tracked Ripwire acknowledgements, and ignored future generated audit output.

### Maintenance — 2026-10-01

- Restored the historical authoring-confinement replay after later config/server seams changed, preserving original tested behavior and requiring exact failures across all three stages. Beads `mp-b52.5.8`; the final audit gate remains open.

- Qualified image and contribution focus restoration with 60 native/script activation and close cases, each repeated twice. Corrected the private image keyboard test to use Enter and await closure; its false failure is removed while three private failing tests remain. Production modal behavior is unchanged. Beads `mp-b52.2.5`; see [archived B05.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/B05.md).

### Maintenance — 2026-09-30

- Audited current `main` at `f6ca003f255fe7636e97d63ba80e4bfcd9cffa32` under a feature freeze.
- Established Beads epic `mp-b52` with 48 prioritized work items, five workstreams, dependencies and acceptance criteria.
- Recorded public race/coverage, vet, vulnerability, strict-build, link-check, fuzz, browser touch, filesystem-safety and full Wails corpus results in the [archived audit](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30).
- Established build time/allocation, generated asset size, binary size and startup baselines for measured optimization.
- Added user-reported LCP task `mp-b52.4.12`, controlled browser measurements and theme/no-JavaScript/autoplay regression checks. See [archived LCP.md](https://github.com/taliesin-ai/mpress/blob/archive/audit-lean-fast-20260930-pre-squash-20261005/audit/lean-fast-2026-09-30/LCP.md) for implementation, evidence and remaining deployment work.

The audit baseline remains preserved; verified product fixes are recorded separately above.
