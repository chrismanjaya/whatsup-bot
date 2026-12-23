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

  const quick = document.querySelector('.quick');
  if (quick) {
    quick.elements.date.value = day;
    quick.hidden = section.hasAttribute('data-future');
  }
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

// The expense form is a page of its own. Here it opens in a dialog on top of the current page instead.

const showSheet = (page) => {
  const sheet = page.querySelector('.sheet');
  if (!sheet) return false;

  let dialog = document.querySelector('dialog');
  if (!dialog) {
    dialog = document.createElement('dialog');
    dialog.setAttribute('aria-labelledby', 'sheet-title');
    dialog.addEventListener('input', () => { dialog.dataset.changed = '1'; });
    // a click beside the form closes it, unless something was typed
    dialog.addEventListener('mousedown', (event) => {
      if (event.target === dialog && !dialog.dataset.changed) dialog.close();
    });
    document.body.append(dialog);
  }
  dialog.replaceChildren(sheet);
  if (!dialog.open) {
    delete dialog.dataset.changed;
    document.getElementById('side')?.hidePopover?.();
    dialog.showModal();
  }
  const field = dialog.querySelector('[autofocus]');
  field?.focus();
  field?.select(); // a wrong amount is replaced by typing
  return true;
};

const parsePage = async (response) => new DOMParser().parseFromString(await response.text(), 'text/html');

const openSheet = async (url) => {
  if (!showSheet(await parsePage(await fetch(url)))) throw new Error('no form');
};

const showNotice = (text) => {
  document.querySelector('.toast')?.remove();
  const toast = document.createElement('div');
  toast.className = 'toast';
  toast.setAttribute('role', 'alert');
  toast.textContent = text;
  (document.querySelector('dialog[open]') ?? document.body).append(toast);
};

// Sends a change. The server answers with where to go next, or with the form and what is wrong in it.
const send = async (url, body) => {
  const response = await fetch(url, { method: 'POST', body, headers: { 'X-Requested-With': 'fetch' } });
  if (response.status === 204) {
    location.href = response.headers.get('Location');
    return true;
  }
  const page = await parsePage(response);
  if (!showSheet(page)) showNotice(page.querySelector('h1')?.textContent ?? 'Something went wrong');
  return false;
};

const offlineText = "Couldn't save. Check your connection and try again.";

document.addEventListener('submit', async (event) => {
  const form = event.target;
  if (!form.matches('.sheet form, .quick, .toast form')) return;
  event.preventDefault();
  if (form.hasAttribute('aria-busy')) return; // a double tap must not save twice

  const button = event.submitter ?? form.querySelector('button');
  form.setAttribute('aria-busy', 'true');
  let isLeaving = false;
  try {
    isLeaving = await send(button.hasAttribute('formaction') ? button.formAction : form.action, new URLSearchParams(new FormData(form)));
  } catch {
    showNotice(offlineText);
  }
  if (!isLeaving) form.removeAttribute('aria-busy');
});

// Shows an amount with dots while it is typed: 45000 becomes 45.000. Anything else, like 45rb, is left alone.
document.addEventListener('input', (event) => {
  const input = event.target;
  if (!input.matches('.sheet input[name="amount"]') || input.selectionStart !== input.value.length) return;
  if (!/^\d[\d.]*$/.test(input.value)) return;
  input.value = input.value.replaceAll('.', '').replace(/\B(?=(\d{3})+$)/g, '.');
});

// Dragging an entry to another day. Without a mouse, the form does the same.
let dragged = null;

const dropCell = (event) => {
  const cell = event.target.closest?.('.cell');
  if (!dragged || !cell || cell.contains(dragged)) return null;
  return cell.dataset.day <= cell.parentElement.dataset.lastDay ? cell : null;
};

const markDrop = (cell) => {
  document.querySelectorAll('.cell.is-drop').forEach((other) => other.classList.toggle('is-drop', other === cell));
  cell?.classList.add('is-drop');
};

document.addEventListener('dragstart', (event) => {
  const chip = event.target.closest?.('[data-move]');
  if (!chip) return;
  dragged = chip;
  event.dataTransfer.effectAllowed = 'move';
  event.dataTransfer.setData('text/plain', chip.title);
  chip.classList.add('is-dragged');
});

document.addEventListener('dragover', (event) => {
  if (!dragged) return;
  const cell = dropCell(event);
  if (cell) event.preventDefault(); // allows the drop
  markDrop(cell);
});

document.addEventListener('drop', (event) => {
  const cell = dropCell(event);
  if (!cell) return;
  event.preventDefault();
  send(dragged.dataset.move, new URLSearchParams({ date: cell.dataset.day })).catch(() => showNotice(offlineText));
});

document.addEventListener('dragend', () => {
  dragged?.classList.remove('is-dragged');
  dragged = null;
  markDrop(null);
});

document.addEventListener('click', (event) => {
  const link = event.target.closest('a');
  if (!link || !isPlainClick(event)) return;

  const chip = event.target.closest('[data-sheet]');
  if (chip) openSheet(chip.dataset.sheet).catch(() => { location.href = chip.dataset.sheet; });

  if (link.classList.contains('opens-sheet')) {
    event.preventDefault();
    openSheet(link.href).catch(() => { location.href = link.href; });
    return;
  }
  const dialog = link.classList.contains('closes-sheet') && link.closest('dialog');
  if (dialog) {
    event.preventDefault();
    dialog.close();
    return;
  }

  if (chip) {
    event.preventDefault();
    if (selectDay(link.dataset.day)) history.replaceState(null, '', link.href);
  } else if (link.dataset.day && selectDay(link.dataset.day)) {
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

// What was just done is said once: not again after a reload, and not for ever.
if (document.querySelector('.toast')) {
  const url = new URL(location.href);
  ['done', 'id', 'from'].forEach((name) => url.searchParams.delete(name));
  history.replaceState(null, '', url);

  const toast = document.querySelector('.toast');
  const hide = () => {
    if (toast.matches(':hover, :focus-within')) setTimeout(hide, 3000);
    else toast.remove();
  };
  setTimeout(hide, 10000);
}
