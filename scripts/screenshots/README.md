Screenshots captured from the actual built site in the Codex browser on 2026-09-18.
Desktop tutorial: /tutorials/first-site/, viewport 1280x720, light/dark via theme button.
Accessibility: /tutorials/first-site/ in a 1200x960 iframe viewport, Accessibility settings open, Reading tab; full-page capture cropped to the complete panel (560x768 at 506,54). No menu controls synthesized or composited.
Mobile: / in a 390x680 iframe viewport, light/dark via theme button; native browser capture cropped to the iframe bounds (390x680 at 0,0).
Raster conversion and crop only. No generated artwork or recreated UI.

The tutorial Output tab is captured separately from a site built with the exact
content/index.md and mpress.yaml shown in docs/tutorials/first-site.md. It uses
a 1280x720 browser viewport in both themes.

To refresh: build the docs, serve the static output locally, use the real theme
button, and capture the browser. For a constrained viewport, embed the same
local page in a borderless iframe with the dimensions above and crop only its
bounds. Open Accessibility settings in the taller viewport before capturing it.
Keep all of the Reading panel visible, including Bionic reading and Reset settings.

Development mode: static/images/dev-mode.pair holds seven pictures in light and dark,
captured in Chrome from M-Press v1.0.41 on 2026-12-31. They follow the steps in
docs/tutorials/dev-mode.md on a new project from `mpress init`, in that order. Both
themes show the same page state: change only the browser's colour scheme between the
two captures, and do not reload. The window is 1040 pixels wide at a device scale of 2.
Its height is 830 for guide, 860 for editor, 440 for checks, and 680 for settings, page
and phone. The checks window ends above the timing panel, because the light theme did not
show that panel clearly before v1.0.43. The bar picture is a capture of the development
bar alone, in a window 760 pixels wide. No picture is edited or recreated.

To refresh them, save each picture as NAME.light.png and NAME.dark.png. Check that no
picture shows a local path. Then pack all of them into one file:

    pair pack -o static/images/dev-mode.pair *.light.png *.dark.png
