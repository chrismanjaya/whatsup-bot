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

// Pickers for the expense form. The browser's own fields stay in the form, hidden, and hold the values.

const make = (tag, className, text = '') => {
  const element = document.createElement(tag);
  if (tag === 'button') element.type = 'button';
  element.className = className;
  element.textContent = text;
  return element;
};

const makeIcon = (path) => {
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('width', '20');
  svg.setAttribute('height', '20');
  svg.setAttribute('aria-hidden', 'true');
  svg.append(document.createElementNS('http://www.w3.org/2000/svg', 'path'));
  svg.firstChild.setAttribute('d', path);
  return svg;
};

// Replaces the label by a plain box, because a click in a label would go to the hidden field.
const replaceField = (field, button) => {
  const label = field.closest('label');
  const box = make('div', label.className);
  box.append(...label.childNodes);
  label.replaceWith(box);
  field.hidden = true;
  field.required = false; // a hidden field can't show the browser's own message; the server checks it
  button.dataset.name = box.querySelector('.hidden-label').textContent;
  if (field.getAttribute('aria-invalid')) {
    button.setAttribute('aria-invalid', 'true');
    button.setAttribute('aria-describedby', 'form-error');
  }
  field.after(button);
  return box;
};

// Puts a pop-up under its button, or above it when there is no room, and always on screen.
const place = (popup, anchor) => {
  const gap = 8;
  const from = anchor.getBoundingClientRect();
  const { offsetWidth: width, offsetHeight: height } = popup;
  const below = from.bottom + 4;
  const top = below + height + gap <= innerHeight ? below : from.top - height - 4;
  popup.style.left = `${Math.max(gap, Math.min(from.left, innerWidth - width - gap))}px`;
  popup.style.top = `${Math.max(gap, Math.min(top, innerHeight - height - gap))}px`;
};

const pickCategory = (select) => {
  const button = make('button', 'picker');
  const box = replaceField(select, button);
  const grid = make('div', 'category-grid');
  grid.hidden = true;
  box.after(grid);

  const toggle = (isOpen) => {
    grid.hidden = !isOpen;
    button.setAttribute('aria-expanded', String(isOpen));
  };
  const show = () => {
    const option = select.selectedOptions[0];
    const tile = make('span', `tile-icon tone-${option.dataset.tone}`);
    tile.append(makeIcon(option.dataset.path));
    button.replaceChildren(tile, make('span', '', option.label), makeIcon('M7 10l5 5 5-5'));
    button.setAttribute('aria-label', `${button.dataset.name}: ${option.label}`);
    [...grid.children].forEach((chip, i) => chip.setAttribute('aria-pressed', String(i === select.selectedIndex)));
  };

  [...select.options].forEach((option, i) => {
    const chip = make('button', `tone-${option.dataset.tone}`, option.label);
    chip.addEventListener('click', () => {
      select.selectedIndex = i;
      select.dispatchEvent(new Event('input', { bubbles: true }));
      show();
      toggle(false);
      button.focus();
    });
    grid.append(chip);
  });
  button.addEventListener('click', () => {
    toggle(grid.hidden);
    if (!grid.hidden) grid.scrollIntoView({ block: 'nearest' });
  });
  grid.addEventListener('keydown', (event) => {
    if (event.key !== 'Escape') return;
    event.preventDefault(); // only the grid closes, not the form
    toggle(false);
    button.focus();
  });
  toggle(false);
  show();
};

// Days are yyyy-mm-dd, counted in UTC so that no time zone can shift them.
const toDate = (day) => new Date(`${day}T00:00:00Z`);
const toDay = (date) => date.toISOString().slice(0, 10);
const addDays = (day, count) => {
  const date = toDate(day);
  date.setUTCDate(date.getUTCDate() + count);
  return toDay(date);
};
const addMonths = (day, count) => {
  const date = toDate(`${day.slice(0, 7)}-01`);
  date.setUTCMonth(date.getUTCMonth() + count);
  return toDay(date);
};
const format = (day, options) => toDate(day).toLocaleDateString('en-GB', { timeZone: 'UTC', ...options });
const longDay = (day, today) => {
  const year = day.slice(0, 4) === today.slice(0, 4) ? {} : { year: 'numeric' };
  return `${format(day, { weekday: 'long' })}, ${format(day, { day: 'numeric', month: 'long', ...year })}`;
};

const pickDate = (input) => {
  const today = input.max;
  const button = make('button', 'picker');
  const box = replaceField(input, button);
  const popup = make('div', 'date-pop');
  popup.setAttribute('popover', '');
  popup.setAttribute('role', 'group');
  popup.setAttribute('aria-label', 'Choose a date');
  box.append(popup);
  button.setAttribute('aria-haspopup', 'true');

  const show = () => {
    const text = input.value ? longDay(input.value, today) : 'Choose a date';
    button.textContent = text;
    button.setAttribute('aria-label', `${button.dataset.name}: ${text}`);
  };

  const step = (label, path, month, isOff) => {
    const arrow = make('button', 'round');
    arrow.append(makeIcon(path));
    arrow.setAttribute('aria-label', label);
    arrow.disabled = isOff;
    arrow.addEventListener('click', () => {
      draw(month);
      const same = popup.querySelector(`[aria-label="${label}"]`);
      (same.disabled ? popup.querySelector('.date-days button:enabled') : same)?.focus();
    });
    return arrow;
  };

  const draw = (month) => {
    const first = `${month.slice(0, 7)}-01`;
    const head = make('div', 'date-head');
    head.append(
      make('strong', '', format(first, { month: 'long', year: 'numeric' })),
      step('Previous month', 'M15 6l-6 6 6 6', addMonths(first, -1), addDays(first, -1) < input.min),
      step('Next month', 'M9 6l6 6-6 6', addMonths(first, 1), addMonths(first, 1) > today),
    );
    const days = make('div', 'date-days');
    days.append(...'SMTWTFS'.split('').map((letter) => make('span', '', letter)));
    const start = addDays(first, -toDate(first).getUTCDay());
    for (let i = 0; i < 42; i += 1) {
      const day = addDays(start, i);
      const weekday = toDate(day).getUTCDay();
      const cell = make('button', 'date', String(Number(day.slice(8))));
      cell.classList.toggle('is-today', day === today);
      cell.classList.toggle('is-weekend', weekday === 0 || weekday === 6);
      cell.classList.toggle('is-outside', day.slice(0, 7) !== first.slice(0, 7));
      cell.dataset.value = day;
      cell.disabled = day > today || day < input.min;
      cell.setAttribute('aria-label', longDay(day, today));
      if (day === input.value) cell.setAttribute('aria-current', 'true');
      days.append(cell);
    }
    popup.replaceChildren(head, days);
  };

  const focusDay = (day) => popup.querySelector(`[data-value="${day}"]`)?.focus();

  popup.addEventListener('click', (event) => {
    const day = event.target.closest('[data-value]')?.dataset.value;
    if (!day) return;
    input.value = day;
    input.dispatchEvent(new Event('input', { bubbles: true }));
    show();
    popup.hidePopover();
    button.focus();
  });
  popup.addEventListener('keydown', (event) => {
    const count = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -7, ArrowDown: 7 }[event.key];
    const from = event.target.dataset.value;
    if (!count || !from) return;
    event.preventDefault();
    const day = addDays(from, count);
    if (day > today || day < input.min) return;
    if (day.slice(0, 7) !== from.slice(0, 7)) draw(day);
    focusDay(day);
  });
  button.popoverTargetElement = popup; // a second click closes it
  popup.addEventListener('toggle', (event) => {
    if (event.newState !== 'open') return;
    place(popup, button);
    focusDay(input.value);
  });
  popup.addEventListener('beforetoggle', (event) => {
    if (event.newState === 'open') draw(input.value || today);
  });
  show();
};

const improveForm = (sheet) => {
  const select = sheet.querySelector('select[name="category"]');
  if (select) pickCategory(select);
  const input = sheet.querySelector('input[type="date"]');
  if (input && 'popover' in input) pickDate(input);
};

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
  improveForm(sheet);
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
  if (!form.matches('.sheet form, .quick, .quick-pop, .toast form')) return;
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

// Clicking a day in the calendar asks what was bought. On a phone the field under the calendar does that.
const quickPop = document.querySelector('.quick-pop');

const openQuick = (cell) => {
  const { lastDay } = cell.parentElement.dataset;
  const { day } = cell.dataset;
  if (!quickPop?.showPopover || day > lastDay || !matchMedia('(min-width: 900px)').matches) return false;

  quickPop.elements.date.value = day;
  quickPop.elements.text.value = '';
  quickPop.querySelector('strong').textContent = longDay(day, lastDay);
  if (!quickPop.matches(':popover-open')) quickPop.showPopover();
  place(quickPop, cell.querySelector('.number'));
  quickPop.elements.text.focus();
  return true;
};

quickPop?.querySelector('.text-action').addEventListener('click', () => {
  const body = new URLSearchParams(new FormData(quickPop));
  body.set('more', '1');
  send(quickPop.action, body).catch(() => showNotice(offlineText));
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
  } else if (link.dataset.day) {
    const isSelected = selectDay(link.dataset.day);
    if (isSelected) history.replaceState(null, '', link.href);
    const isAsking = link.classList.contains('cell') && openQuick(link);
    if (isSelected || isAsking) event.preventDefault();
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

// without a dialog the form is the page itself
document.querySelectorAll('main > .sheet').forEach(improveForm);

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
