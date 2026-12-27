// Run before the PAIR element upgrades so the first request uses the site's
// selected mode. The decoder handles system preference changes on its own.
{
  const root = document.documentElement;
  // The image lightbox clones these nodes, including this marker.
  for (const image of document.querySelectorAll('pair-image:not([mode])')) {
    image.setAttribute('data-mpress-theme', '');
  }
  const followTheme = () => {
    const theme = root.getAttribute('data-theme');
    for (const image of document.querySelectorAll('pair-image[data-mpress-theme]')) {
      if (theme === 'light' || theme === 'dark') image.setAttribute('mode', theme);
      else image.removeAttribute('mode');
    }
  };
  followTheme();
  new MutationObserver(followTheme).observe(root, { attributes: true, attributeFilter: ['data-theme'] });
  // A picture that can't be shown gives its space to the description inside.
  document.addEventListener('error', ({ target }) => {
    const space = target.localName === 'pair-image' && target.querySelector('canvas');
    if (space && space !== target.canvas) space.replaceWith(...space.childNodes);
  }, true);
}
