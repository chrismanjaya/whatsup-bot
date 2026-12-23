// Menus are <details>: they open without JavaScript. This only closes them on an outside click or Escape.
const openMenus = () => document.querySelectorAll('details.menu[open]');

document.addEventListener('click', (event) => {
  openMenus().forEach((menu) => {
    if (!menu.contains(event.target)) menu.open = false;
  });
});

document.addEventListener('keydown', (event) => {
  if (event.key !== 'Escape') return;
  openMenus().forEach((menu) => {
    menu.open = false;
    menu.querySelector('summary').focus();
  });
});

// Every link below works without JavaScript too: it opens the same page from the server.

const sameDayLinks = (day) => document.querySelectorAll(`a[data-day="${day}"]`);

// Selecting a day in the month on screen needs no request: its list is already on the page.
const selectDay = (day) => {
  const section = document.getElementById(`day-${day}`);
  if (!section) return false;

  document.querySelectorAll('.day').forEach((other) => { other.hidden = other !== section; });
  document.querySelectorAll('a[data-day][aria-current]').forEach((link) => link.removeAttribute('aria-current'));
  sameDayLinks(day).forEach((link) => link.setAttribute('aria-current', 'true'));

  // the tabs and the filter come back to this day
  document.querySelectorAll('a.keeps-day').forEach((link) => {
    const url = new URL(link.href);
    url.searchParams.set('date', day);
    link.href = url;
  });
  const input = document.querySelector('.search input[name="date"]');
  if (input) input.value = day;
  return true;
};

// Adds the older month below, so scrolling back stays on one page.
const addOlder = async (link) => {
  link.setAttribute('aria-busy', 'true');
  const response = await fetch(link.href);
  const months = new DOMParser().parseFromString(await response.text(), 'text/html').querySelector('.months');
  if (!response.ok || !months) throw new Error('no older page');
  link.replaceWith(...months.children);
};

const isPlainClick = (event) => event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;

document.addEventListener('click', (event) => {
  const link = event.target.closest('a');
  if (!link || !isPlainClick(event)) return;

  if (link.dataset.day && selectDay(link.dataset.day)) {
    event.preventDefault();
    history.replaceState(null, '', link.href);
  } else if (link.classList.contains('older')) {
    event.preventDefault();
    if (link.hasAttribute('aria-busy')) return;
    addOlder(link).catch(() => { location.href = link.href; });
  } else if (link.classList.contains('check') && getComputedStyle(document.getElementById('side')).position === 'fixed') {
    sessionStorage.setItem('reopenFilter', '1');
  }
});

// The filter pop-up stays open while several boxes are changed.
if (sessionStorage.getItem('reopenFilter')) {
  sessionStorage.removeItem('reopenFilter');
  document.getElementById('side')?.showPopover?.();
}
