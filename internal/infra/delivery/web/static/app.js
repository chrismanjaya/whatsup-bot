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
    event.preventDefault(); // only the menu closes, not the window it is in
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

// The side panels can be hidden, for a wider calendar. A cookie tells the server, so the next page comes without them.
const panels = ['no-side', 'no-days'];

const showPanelState = () => document.querySelectorAll('.bar [data-panel]').forEach((button) => {
  const isHidden = document.documentElement.classList.contains(button.dataset.panel);
  button.setAttribute('aria-expanded', String(!isHidden));
  button.dataset.tip = `${isHidden ? 'Show' : 'Hide'} panel`;
});

const togglePanel = (name, isHidden) => {
  const { classList } = document.documentElement;
  classList.toggle(name, isHidden);
  const hidden = panels.filter((panel) => classList.contains(panel)).join('.');
  document.cookie = `panels=${hidden}; Path=/; Max-Age=31536000; SameSite=Lax${location.protocol === 'https:' ? '; Secure' : ''}`;
  showPanelState();
};

document.addEventListener('click', (event) => {
  const button = event.target.closest('[data-panel]');
  if (!button) return;
  togglePanel(button.dataset.panel);
  // the button that closes a panel goes away with it
  if (!button.offsetWidth) document.querySelector(`.bar [data-panel="${button.dataset.panel}"]`).focus();
});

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

// Works out what was typed as an amount: 11.000+22rb*2. Returns null when it makes no sense or is not above zero.
// Numbers are read like the server does: dots or commas group thousands, or mark decimals.
const readNumber = (text, unit) => {
  const factor = { k: 1e3, rb: 1e3, ribu: 1e3, jt: 1e6, juta: 1e6 }[unit] ?? 1;
  if (/^[1-9]\d{0,2}([.,]\d{3})+$/.test(text)) return Number(text.replace(/[.,]/g, '')) * factor;
  if (/^\d+([.,]\d+)?$/.test(text)) return Number(text.replace(',', '.')) * factor;
  return NaN;
};

const calculate = (text) => {
  const source = text.toLowerCase().replace(/\s+/g, '');
  const tokens = source.match(/\d[\d.,]*(?:ribu|juta|rb|jt|k)?|[-+*/()]/g) ?? [];
  if (!tokens.length || tokens.join('') !== source) return null;

  let at = 0;
  const value = () => {
    const token = tokens[at];
    at += 1;
    if (token === '(') {
      const inside = sum();
      if (tokens[at] !== ')') return NaN;
      at += 1;
      return inside;
    }
    const [, number, unit] = /^([\d.,]+)(\D*)$/.exec(token ?? '') ?? [];
    return number ? readNumber(number, unit) : NaN;
  };
  const product = () => {
    let result = value();
    while (tokens[at] === '*' || tokens[at] === '/') {
      at += 1;
      result = tokens[at - 1] === '*' ? result * value() : result / value();
    }
    return result;
  };
  const sum = () => {
    let result = product();
    while (tokens[at] === '+' || tokens[at] === '-') {
      at += 1;
      result = tokens[at - 1] === '+' ? result + product() : result - product();
    }
    return result;
  };

  const result = Math.round(sum());
  return at === tokens.length && Number.isSafeInteger(result) && result > 0 ? result : null;
};

const plainSigns = (text) => text.replace(/[×x]/gi, '*').replace(/[÷:]/g, '/').replace(/−/g, '-');
const withDots = (amount) => String(amount).replace(/\B(?=(\d{3})+$)/g, '.');
const hasSign = (text) => /[-+*/]/.test(plainSigns(text));

const calculatorKeys = ['C', '(', ')', '÷', '7', '8', '9', '×', '4', '5', '6', '−', '1', '2', '3', '+', '0', '000', '⌫', '='];
const keyNames = { C: 'Clear', '÷': 'Divide', '×': 'Times', '−': 'Minus', '+': 'Plus', '⌫': 'Delete the last one', '=': 'Use the result' };

// A small calculator, because the number keyboard of a phone may have no + or =.
const addCalculator = (input) => {
  const button = make('button', 'round');
  button.append(makeIcon('M6 3h12v18H6zM9 7h6M9 12h.01M12 12h.01M15 12h.01M9 16h.01M12 16h.01M15 16h.01'));
  button.setAttribute('aria-label', 'Calculator');
  button.dataset.tip = 'Calculator';
  input.after(button);

  const popup = make('div', 'calculator');
  popup.setAttribute('popover', '');
  popup.setAttribute('role', 'group');
  popup.setAttribute('aria-label', 'Calculator');
  const typed = document.createElement('output');
  const answer = make('p', '');
  const keys = make('div', 'calculator-keys');
  popup.append(typed, answer, keys);
  input.closest('label').after(popup);

  let text = '';
  const show = (note = '') => {
    typed.textContent = text.replace(/\d[\d.]*/g, (number) => withDots(number.replaceAll('.', ''))) || '0';
    const result = hasSign(text) ? calculate(plainSigns(text)) : null;
    answer.textContent = note || (result ? `= Rp ${withDots(result)}` : '');
  };
  const press = (key) => {
    if (key === '=') {
      const result = calculate(plainSigns(text));
      if (!result) {
        show("That isn't an amount above zero");
        return;
      }
      input.value = withDots(result);
      input.dispatchEvent(new Event('input', { bubbles: true }));
      popup.hidePopover();
      button.focus();
      return;
    }
    if (key === 'C') text = '';
    else if (key === '⌫') text = text.slice(0, -1);
    else if (text.length < 100) text += key;
    show();
  };

  calculatorKeys.forEach((key) => {
    const isNumber = /\d/.test(key);
    const keyButton = make('button', key === '=' ? 'is-result' : isNumber ? '' : 'is-sign', key);
    if (keyNames[key]) keyButton.setAttribute('aria-label', keyNames[key]);
    keyButton.addEventListener('click', () => press(key));
    keys.append(keyButton);
  });
  popup.addEventListener('keydown', (event) => {
    if (event.metaKey || event.ctrlKey || event.altKey) return;
    const key = { '*': '×', x: '×', '/': '÷', '-': '−', Backspace: '⌫', Enter: '=' }[event.key] ?? event.key;
    if (!calculatorKeys.includes(key)) return;
    event.preventDefault();
    press(key);
  });
  button.popoverTargetElement = popup;
  popup.addEventListener('beforetoggle', (event) => {
    if (event.newState !== 'open') return;
    // carry on from the amount in the field, unless it has something the keys can't type
    text = /^[\d.]*$/.test(input.value) ? input.value.replaceAll('.', '') : '';
    show();
  });
  popup.addEventListener('toggle', (event) => {
    if (event.newState !== 'open') return;
    place(popup, button);
    keys.lastChild.focus();
  });
};

// Saving is only possible once something differs from what was there.
const firstValues = new WeakMap();
const valuesOf = (form) => new URLSearchParams(new FormData(form)).toString();
const checkChanges = (form) => {
  if (firstValues.has(form)) form.querySelector('footer .button').disabled = valuesOf(form) === firstValues.get(form);
};

const improveForm = (sheet) => {
  const select = sheet.querySelector('select[name="category"]');
  if (select) pickCategory(select);
  const input = sheet.querySelector('input[type="date"]');
  if (input && 'popover' in input) pickDate(input);
  const amount = sheet.querySelector('input[name="amount"]');
  if (amount && 'popover' in amount) addCalculator(amount);
  const form = sheet.querySelector('form[data-edits]');
  if (form) {
    firstValues.set(form, valuesOf(form));
    checkChanges(form);
  }
};

// Windows can be dragged by the bar at their top, to see what is behind them. On a phone they stay at the bottom.
const isWide = () => matchMedia('(min-width: 900px)').matches;

const moveTo = (popup, left, top) => {
  const limit = (value, room) => `${Math.max(0, Math.min(value, room))}px`;
  popup.style.margin = '0';
  popup.style.left = limit(left, innerWidth - popup.offsetWidth);
  popup.style.top = limit(top, innerHeight - popup.offsetHeight);
};

const resetPlace = (popup) => ['margin', 'left', 'top'].forEach((name) => popup.style.removeProperty(name));

const makeDraggable = (popup, bar) => {
  const grip = make('span', 'grip');
  grip.append(makeIcon('M5 10h14M5 14h14'));
  bar.classList.add('drag-bar');
  bar.prepend(grip);

  bar.addEventListener('pointerdown', (event) => {
    if (event.button !== 0 || !isWide() || event.target.closest('a, button, .menu')) return;
    event.preventDefault();
    const from = popup.getBoundingClientRect();
    const offset = { x: event.clientX - from.left, y: event.clientY - from.top };
    const move = (at) => moveTo(popup, at.clientX - offset.x, at.clientY - offset.y);
    const stop = () => {
      bar.classList.remove('is-dragging');
      bar.removeEventListener('pointermove', move);
    };
    bar.setPointerCapture(event.pointerId); // the bar hears the pointer outside it too
    bar.classList.add('is-dragging');
    bar.addEventListener('pointermove', move);
    bar.addEventListener('lostpointercapture', stop, { once: true });
  });
};

// A moved window stays on screen when it grows, or when the browser window shrinks.
const checkPlace = (popup) => {
  if (!popup.style.left || !popup.offsetWidth) return;
  if (isWide()) moveTo(popup, parseFloat(popup.style.left), parseFloat(popup.style.top));
  else resetPlace(popup);
};

const keepOnScreen = (popup) => new ResizeObserver(() => checkPlace(popup)).observe(popup);
addEventListener('resize', () => document.querySelectorAll('dialog').forEach(checkPlace));

// While something is added, the calendar shows where it will land, with what is typed so far.
const removePlaceholder = () => document.querySelector('.chip.is-new')?.remove();

const putPlaceholder = (day, text = '', tone = 'tone-auto') => {
  const cell = document.querySelector(`.cell[data-day="${day}"]`);
  let chip = document.querySelector('.chip.is-new');
  if (!cell) { // a day of another month
    chip?.remove();
    return null;
  }
  if (!chip) {
    chip = make('span', '');
    chip.append(make('span', ''));
  }
  chip.className = `chip is-new ${tone}`;
  chip.firstChild.textContent = text.trim() || '(No title)';
  const number = cell.querySelector('.number');
  if (number.nextSibling !== chip) number.after(chip);
  return chip;
};

const showPlaceholder = (sheet) => {
  const { description, date, category } = sheet.querySelector('form:not([data-edits])')?.elements ?? {};
  if (!description || !date) {
    removePlaceholder();
    return null;
  }
  return putPlaceholder(date.value, description.value, `tone-${category.selectedOptions[0].dataset.tone}`);
};

// Opens next to the day, on the side with room, so the day stays in view.
const placeBeside = (popup, cell) => {
  const gap = 8;
  const day = cell.getBoundingClientRect();
  const right = day.right + gap;
  const left = right + popup.offsetWidth <= innerWidth ? right : day.left - popup.offsetWidth - gap;
  moveTo(popup, left, Math.min(day.top, innerHeight - popup.offsetHeight - gap));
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
    dialog.addEventListener('close', removePlaceholder);
    // a click beside the form closes it, unless something was typed
    dialog.addEventListener('mousedown', (event) => {
      if (event.target === dialog && !dialog.dataset.changed) dialog.close();
    });
    document.body.append(dialog);
    keepOnScreen(dialog);
  }
  const wasOpen = dialog.open;
  dialog.replaceChildren(sheet);
  makeDraggable(dialog, sheet.querySelector('header'));
  improveForm(sheet);
  const placeholder = showPlaceholder(sheet);
  dialog.classList.toggle('is-beside', Boolean(placeholder));
  if (!wasOpen) {
    delete dialog.dataset.changed;
    resetPlace(dialog);
    document.getElementById('side')?.hidePopover?.();
    dialog.showModal();
    if (placeholder && isWide()) placeBeside(dialog, placeholder.closest('.cell'));
  }
  const field = dialog.querySelector('[autofocus]');
  // without a field, the window itself: the browser would pick the first button and circle it
  if (!field) sheet.tabIndex = -1;
  (field ?? sheet).focus();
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

// Going to another page swaps the content in place, so the screen never goes blank. The server still makes every page.
// Whatever can't be swapped, like the sign-in page, is opened the normal way.

const loadingDelay = 200; // a fast answer needs no loading bar
let visiting = null;

const saveScroll = () => history.replaceState({ ...history.state, scroll: scrollY }, '');

// Finds the same control on the new page, so the keyboard carries on from where it was.
const controlKey = (element) => [element.tagName, element.classList[0], element.dataset.day ?? element.dataset.key ?? (element.textContent.trim() || element.ariaLabel || element.name)].join('|');

const swapPage = (page) => {
  const focused = document.activeElement;
  const focusKey = focused?.matches('a, button, summary, input') && !focused.closest('dialog') ? controlKey(focused) : null;
  const sideScroll = document.getElementById('side')?.scrollTop ?? 0;

  document.title = page.title;
  document.body.replaceChildren(...page.body.childNodes);
  setUpPage();

  const side = document.getElementById('side');
  if (side) side.scrollTop = sideScroll;
  const control = focusKey && [...document.querySelectorAll('a, button, summary, input')].find((other) => controlKey(other) === focusKey);
  if (control) {
    control.focus({ preventScroll: true });
    if (control.type === 'search') control.setSelectionRange(control.value.length, control.value.length); // Backspace carries on from the end
  }
  announcer.textContent = '';
  setTimeout(() => { announcer.textContent = document.title; }, 100);
};

const assetsOf = (page) => [...page.querySelectorAll('head script, head link')].map((asset) => asset.getAttribute('src') ?? asset.getAttribute('href')).join();

// kind: 'link' adds a step to the history, 'back' follows the browser's own step, 'saved' shows what was just changed.
const visit = async (url, kind = 'link') => {
  visiting?.abort();
  const current = new AbortController();
  visiting = current;
  const loading = setTimeout(() => document.documentElement.classList.add('is-loading'), loadingDelay);
  try {
    const response = await fetch(url, { signal: current.signal });
    const page = await parsePage(response);
    if (current.signal.aborted) return;
    // a new version of the website needs its own script and styles
    if (!response.ok || !page.querySelector('.shell') || assetsOf(page) !== assetsOf(document)) {
      location.href = url;
      return;
    }
    if (kind !== 'back') {
      const next = new URL(response.url);
      const samePlace = next.pathname === location.pathname;
      const scroll = samePlace && kind === 'saved' ? scrollY : 0;
      saveScroll();
      if (samePlace && (kind === 'saved' || next.search === location.search)) history.replaceState({ scroll }, '', next);
      else history.pushState({ scroll }, '', next);
    }
    const { scroll } = history.state ?? {};
    swapPage(page);
    scrollTo({ top: scroll ?? 0, behavior: 'instant' });
  } catch (error) {
    if (current.signal.aborted) return;
    if (kind !== 'link') location.href = url;
    else showNotice("Couldn't open the page. Check your connection and try again.");
  } finally {
    clearTimeout(loading);
    if (visiting === current) {
      visiting = null;
      document.documentElement.classList.remove('is-loading');
    }
  }
};

// Each step in the history remembers how far it was scrolled.
history.scrollRestoration = 'manual';
let scrollTimer = 0;
addEventListener('scroll', () => {
  clearTimeout(scrollTimer);
  scrollTimer = setTimeout(saveScroll, 350);
}, { passive: true });

addEventListener('popstate', () => {
  clearTimeout(scrollTimer);
  visit(location.href, 'back');
});

// Tells a screen reader which page was opened. It is outside the body, which is replaced.
const announcer = document.createElement('div');
announcer.className = 'hidden-label';
announcer.setAttribute('role', 'status');
document.documentElement.append(announcer);

// Sends a change. The server answers with where to go next, or with the form and what is wrong in it.
const send = async (url, body) => {
  const response = await fetch(url, { method: 'POST', body, headers: { 'X-Requested-With': 'fetch' } });
  if (response.status === 204) {
    await visit(response.headers.get('Location'), 'saved');
    return true;
  }
  const page = await parsePage(response);
  if (!showSheet(page)) showNotice(page.querySelector('h1')?.textContent ?? 'Something went wrong');
  return false;
};

// On a phone the filter is a pop-up, which stays open while it is being changed.
const visitInFilter = async (url) => {
  const isOpen = document.getElementById('side').matches(':popover-open');
  await visit(url);
  const side = document.getElementById('side');
  if (isOpen && side && !side.matches(':popover-open')) side.showPopover();
};

// The date picker below the month stays open while going from month to month.
const visitInMonthMenu = async (link) => {
  const { ariaLabel } = link;
  await visit(link.href);
  const menu = document.querySelector('.month-menu');
  if (!menu) return;
  menu.open = true;
  // the arrow keeps the focus, for the next press
  menu.querySelector(`.mini-head a[aria-label="${ariaLabel}"]`).focus({ preventScroll: true });
};

const searchURL = (form) => {
  const values = new URLSearchParams(new FormData(form));
  if (!values.get('q').trim()) values.delete('q');
  return `${form.action}?${values}`;
};

// Emptying the search field shows everything again, without pressing Enter.
document.addEventListener('input', async (event) => {
  const input = event.target;
  if (!input.matches('.search input[type="search"]') || input.value || !new URLSearchParams(location.search).get('q')) return;
  await visitInFilter(searchURL(input.form));
  const next = document.querySelector('.search input[type="search"]');
  if (!next || next === input) return;
  next.value = input.value; // typed while the page was on its way
  next.focus({ preventScroll: true });
});

const offlineText = "Couldn't save. Check your connection and try again.";

document.addEventListener('submit', async (event) => {
  const form = event.target;
  if (form.matches('.search')) {
    event.preventDefault();
    visit(searchURL(form));
    return;
  }
  if (!form.matches('.sheet form, .toast form')) return;
  event.preventDefault();
  if (form.hasAttribute('aria-busy')) return; // a double tap must not save twice

  form.setAttribute('aria-busy', 'true');
  let isLeaving = false;
  try {
    isLeaving = await send(form.action, new URLSearchParams(new FormData(form)));
  } catch {
    showNotice(offlineText);
  }
  if (!isLeaving) form.removeAttribute('aria-busy');
});

// Clicking a day in the calendar opens the form for that day. On a phone it only selects the day, to show its list; the + button adds to it.
const addOn = (cell) => {
  const { day } = cell.dataset;
  const add = document.querySelector('.create');
  if (!add || day > cell.parentElement.dataset.lastDay || !isWide()) return false;

  const url = new URL(add.href);
  url.searchParams.set('date', day);
  putPlaceholder(day); // at once, while the form is on its way
  openSheet(url.href).catch(() => { location.href = url.href; });
  return true;
};

const isAmount = (input) => input.matches('.sheet input[name="amount"]');

const calculationError = "That calculation isn't an amount above zero.";

// Leaves what the server said about another field.
const showCalculationError = (form, isWrong) => {
  const error = form.querySelector('.field-error');
  if (isWrong) error.textContent = calculationError;
  else if (error.textContent === calculationError) error.textContent = '';
};

// Puts the result in the amount field, or says that there is none.
const calculateField = (input) => {
  const [text] = input.value.split('=');
  const result = calculate(plainSigns(text));
  input.value = result ? withDots(result) : text;
  showCalculationError(input.form, !result);
};

// The placeholder follows the form. The pickers send these events too.
['input', 'change'].forEach((type) => document.addEventListener(type, (event) => {
  const sheet = event.target.closest('dialog .sheet');
  if (sheet) showPlaceholder(sheet);
}));

// An amount can be a calculation, worked out by typing =. Otherwise it gets dots while it is typed: 45000 becomes 45.000. Anything else, like 45rb, is left alone.
document.addEventListener('input', (event) => {
  const input = event.target;
  if (isAmount(input)) {
    showCalculationError(input.form, false);
    if (input.value.includes('=')) calculateField(input);
    else if (input.selectionStart === input.value.length && /^\d[\d.]*$/.test(input.value)) input.value = withDots(input.value.replaceAll('.', ''));
  }
  if (input.form) checkChanges(input.form);
});

// Leaving the field or pressing Enter works it out too, so a forgotten = doesn't matter.
document.addEventListener('change', (event) => {
  const input = event.target;
  if (!isAmount(input) || !hasSign(input.value)) return;
  calculateField(input);
  checkChanges(input.form);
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
    if (selectDay(link.dataset.day)) history.replaceState(history.state, '', link.href);
  } else if (link.dataset.day) {
    const menu = link.closest('.month-menu');
    if (menu) menu.open = false;
    const isSelected = selectDay(link.dataset.day);
    if (isSelected) history.replaceState(history.state, '', link.href);
    // "2 more" shows the list of the day instead of adding to it
    const isMore = Boolean(event.target.closest('.more'));
    if (isMore) togglePanel('no-days', false);
    const isAsking = !isMore && link.classList.contains('cell') && addOn(link);
    event.preventDefault();
    if (!isSelected && !isAsking) visit(link.href);
  } else if (link.classList.contains('older')) {
    event.preventDefault();
    if (link.hasAttribute('aria-busy')) return;
    addOlder(link).catch(() => { location.href = link.href; });
  } else if (document.querySelector('.shell') && link.origin === location.origin) {
    event.preventDefault();
    if (link.matches('.check, .only')) visitInFilter(link.href);
    else if (link.matches('.month-menu .mini-head a')) visitInMonthMenu(link);
    else visit(link.href);
  }
});

// What was just done is said once: not again after a reload, and not for ever.
const setUpToast = () => {
  const toast = document.querySelector('.toast');
  if (!toast) return;
  const url = new URL(location.href);
  ['done', 'id', 'from'].forEach((name) => url.searchParams.delete(name));
  history.replaceState(history.state, '', url);

  const hide = () => {
    if (toast.matches(':hover, :focus-within')) setTimeout(hide, 3000);
    else toast.remove();
  };
  setTimeout(hide, 10000);
};

// Runs for every page, opened normally or swapped in.
const setUpPage = () => {
  showPanelState();
  // without a dialog the form is the page itself
  document.querySelectorAll('main > .sheet').forEach(improveForm);
  setUpToast();
};

setUpPage();
if (history.state?.scroll) scrollTo({ top: history.state.scroll, behavior: 'instant' });
