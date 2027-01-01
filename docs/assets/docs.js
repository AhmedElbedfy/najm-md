// Small progressive-enhancement script for Najm's docs & site.
// The pages remain fully readable and usable with JavaScript turned off.
// Adds: the section being read, copy buttons, the filter of the guide's list of
// signs, and closing the menus after a choice.
(() => {
  const isRtl = document.documentElement.dir === 'rtl';

  // 1. Copy buttons on example cards
  const copyLabel = isRtl ? 'نسخ' : 'Copy';
  const copiedLabel = isRtl ? 'تم النسخ' : 'Copied';

  // Said by screen readers: the button's own name stays as it is
  const said = document.createElement('p');
  said.className = 'vh';
  said.setAttribute('role', 'status');
  if (document.querySelector('.copy-btn')) document.body.appendChild(said);

  document.querySelectorAll('.copy-btn').forEach(btn => {
    btn.addEventListener('click', async () => {
      const card = btn.closest('.ex-card');
      const pre = card && card.querySelector('.typed pre');
      if (!pre) return;

      const text = pre.textContent;
      let ok = false;

      if (navigator.clipboard && navigator.clipboard.writeText) {
        try {
          await navigator.clipboard.writeText(text);
          ok = true;
        } catch {}
      }

      if (!ok) {
        const ta = document.createElement('textarea');
        ta.value = text;
        ta.setAttribute('readonly', '');
        ta.className = 'vh';
        document.body.appendChild(ta);
        ta.select();
        try { ok = document.execCommand('copy'); } catch {}
        ta.remove();
      }

      if (ok) {
        btn.classList.add('is-copied');
        btn.textContent = copiedLabel;
        said.textContent = copiedLabel;
        setTimeout(() => {
          btn.classList.remove('is-copied');
          btn.textContent = copyLabel;
          said.textContent = '';
        }, 1600);
      }
    });
  });

  // 2. Quick-reference filter on #sheet
  const filterInput = document.getElementById('sign-filter');
  const filterEmpty = document.getElementById('filter-empty');
  if (filterInput) {
    const groups = Array.from(document.querySelectorAll('.ref-group'));
    const applyFilter = () => {
      const q = filterInput.value.trim().toLowerCase();
      let shownTotal = 0;

      groups.forEach(group => {
        const items = Array.from(group.querySelectorAll('.ref-list li'));
        let groupShown = 0;

        items.forEach(li => {
          const match = !q || li.textContent.toLowerCase().includes(q);
          li.classList.toggle('is-hidden', !match);
          if (match) groupShown += 1;
        });

        group.classList.toggle('is-hidden', groupShown === 0);
        shownTotal += groupShown;
      });

      if (filterEmpty) {
        filterEmpty.classList.toggle('is-shown', shownTotal === 0);
      }
    };

    filterInput.addEventListener('input', applyFilter);
    filterInput.addEventListener('search', applyFilter);
  }

  // 3. The menu and the list of sections on phones: one open at a time, closed
  // by a choice, a press outside or Escape
  const drops = Array.from(document.querySelectorAll('.site-menu, .jump-nav'));
  drops.forEach(drop => {
    drop.addEventListener('toggle', () => {
      if (drop.open) drops.forEach(other => { if (other !== drop) other.open = false; });
    });
    drop.addEventListener('click', event => {
      if (event.target.closest('a')) drop.open = false;
    });
    // Leaving it with the Tab key closes it, so it never covers what has the focus
    drop.addEventListener('focusout', event => {
      if (event.relatedTarget && !drop.contains(event.relatedTarget)) drop.open = false;
    });
  });
  document.addEventListener('pointerdown', event => {
    drops.forEach(drop => { if (!drop.contains(event.target)) drop.open = false; });
  });
  document.addEventListener('keydown', event => {
    const drop = event.key === 'Escape' && drops.find(d => d.open);
    if (drop) {
      drop.open = false;
      drop.querySelector('summary').focus();
    }
  });

  // 4. The section being read, marked in the side panel and named in the bar on phones
  const sidebar = document.querySelector('.sidebar');
  const navLinks = Array.from(
    document.querySelectorAll('.sidebar a[href^="#"], .jump-panel a[href^="#"]')
  );
  const targets = Array.from(new Set(navLinks.map(a => a.getAttribute('href').slice(1))))
    .map(id => document.getElementById(id)).filter(Boolean);
  if (targets.length > 0) {
    const jumpCurrent = document.querySelector('.jump-current');
    let now = null;
    let waiting = false;

    const mark = () => {
      waiting = false;
      const line = Math.max(innerHeight * 0.3, 150);
      const atEnd = scrollY > 0 && innerHeight + scrollY >= document.documentElement.scrollHeight - 2;
      const passed = targets.filter(el => el.getBoundingClientRect().top <= line);
      const at = atEnd ? targets[targets.length - 1] : passed[passed.length - 1] || targets[0];
      if (at === now) return;
      now = at;
      navLinks.forEach(a => {
        if (a.getAttribute('href') !== `#${at.id}`) {
          a.removeAttribute('aria-current');
          return;
        }
        a.setAttribute('aria-current', 'location');
        if (jumpCurrent) jumpCurrent.textContent = a.querySelector('.side-name').textContent;
        // A long panel scrolls along, so the marked line stays in sight
        if (sidebar && sidebar.contains(a)) {
          const box = sidebar.getBoundingClientRect();
          const own = a.getBoundingClientRect();
          if (own.top < box.top + 40 || own.bottom > box.bottom - 40) {
            sidebar.scrollTop += own.top - box.top - box.height / 2;
          }
        }
      });
    };
    const soon = () => {
      if (!waiting) { waiting = true; requestAnimationFrame(mark); }
    };
    addEventListener('scroll', soon, { passive: true });
    addEventListener('resize', soon);
    mark();
  }
})();
