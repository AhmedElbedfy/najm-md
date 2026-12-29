// Light, dark or the system's own. Runs before the first paint, so a kept choice never flashes.
// Only that choice is stored, in this browser, and it is never sent anywhere.
(() => {
  const KEY = 'najm-tone', DARK = '(prefers-color-scheme: dark)', root = document.documentElement;
  let tone = 'system';
  try { const kept = localStorage.getItem(KEY); if (kept === 'light' || kept === 'dark') tone = kept; } catch {}

  // Pictures and the browser's bar colour choose by media query, so a choice rewrites that query.
  const fit = el => {
    const media = el.dataset.media ??= el.media;
    if (!media.includes('prefers-color-scheme')) return;
    const want = tone === 'system' ? media
      : media.includes('dark') === (tone === 'dark') ? media.replace(/ and \(prefers.*|\(prefers.*/, '') || 'all' : 'not all';
    if (el.media !== want) el.media = want;
  };
  const show = () => {
    if (tone === 'system') delete root.dataset.tone; else root.dataset.tone = tone;
    document.querySelectorAll('source[media], meta[media]').forEach(fit);
    document.querySelectorAll('[data-tone]').forEach(b => b !== root && b.setAttribute('aria-pressed', b.dataset.tone === tone));
  };

  root.classList.add('js');
  if (tone !== 'system') {
    show();
    const early = new MutationObserver(() => document.querySelectorAll('source[media], meta[media]').forEach(fit));
    early.observe(root, { childList: true, subtree: true });
    addEventListener('DOMContentLoaded', () => early.disconnect());
  }
  addEventListener('DOMContentLoaded', () => {
    show();
    document.querySelectorAll('button[data-tone]').forEach(b => b.addEventListener('click', () => {
      tone = b.dataset.tone;
      try { tone === 'system' ? localStorage.removeItem(KEY) : localStorage.setItem(KEY, tone); } catch {}
      show();
    }));
  });
})();
