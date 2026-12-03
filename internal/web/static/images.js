"use strict";

// Your images: the statuses in plain words and the rows themselves. The
// filters and their chips are filters.js; the line saying what wants doing
// is summary.js; the panel that opens when a row is clicked is details.js.

// ---- Statuses in plain words ----------------------------------------------

// What the page calls each status, and what it means. The report keeps its
// own words for the command line and for scripts; only the page speaks
// plainly, and every status explains itself when you hover or tap it.
const STATUS_WORDS = {
  "update available": ["Update available", "A newer version is published. isoshelf can download it, verify it, and put it in place."],
  "up to date": ["Up to date", "This is the newest version the project publishes."],
  "EOL": ["End of life", "This release stopped getting security fixes. Fine to keep for a virtual machine, an old PC, or tinkering."],
  "not bootable": ["Won't boot from here", "An image, but not in a format this folder's boot menu can use."],
  "manual": ["Download manually", "This project publishes no checksum, so isoshelf can't verify a download of it. Get this one from its download page, which is one click away."],
  "missing": ["Missing", "You usually keep this image here, but the file isn't in the folder."],
  "unrecognized": ["Unrecognized", "isoshelf doesn't know what this file is. It can try to identify it, or you can name it yourself."],
  "checksum mismatch": ["Checksum mismatch", "The file doesn't match the checksum the project publishes - usually a broken download, sometimes a changed file."],
  "unverified": ["Unverified", "The project publishes no checksum for this file, so nothing can prove it arrived intact."],
  "check failed": ["Couldn't check", "isoshelf couldn't reach the project this time. The note says what went wrong."],
  "unknown": ["Not identified", "isoshelf hasn't worked out enough about this file to say what it is."],
  "not checked": ["Not checked yet", "Press Check now and isoshelf will ask each project what the newest version is."],
};

function statusWord(status) {
  return (STATUS_WORDS[status] || [status])[0];
}

function statusHelp(status) {
  return (STATUS_WORDS[status] || [])[1] || "";
}

// showMeanings lists every status and what it means, for anyone who wants
// the whole key rather than one explanation at a time.
function showMeanings() {
  const dialog = $("ask");
  $("ask-title").textContent = "What the statuses mean";
  const text = $("ask-text");
  text.replaceChildren(el("dl", { class: "meanings" },
    Object.entries(STATUS_WORDS).flatMap(([status, [word, help]]) => [
      el("dt", {}, el("span", { class: `pill ${STATUS_CLASS[status] || "s-muted"}` }, word)),
      el("dd", {}, help),
    ])));
  const buttons = $("ask-buttons");
  buttons.replaceChildren(el("button", { type: "button", class: "btn primary", onclick: () => dialog.close() }, "Close"));
  dialog.showModal();
}

// isOlder is a file you could clear because a newer version of the same
// image is here too. A pinned one isn't: somebody decided to keep it.
function isOlder(item) {
  return Boolean(item.older && item.path && !isPinned(item));
}

function renderRows() {
  $("rows").removeAttribute("aria-busy");
  const savedFocus = rememberRowFocus();
  const rows = $("rows");
  rows.replaceChildren();
  const empty = $("empty");
  if (!state.report) {
    empty.hidden = false;
    empty.className = "empty";
    empty.replaceChildren(state.target
      ? blankslate("Nothing scanned yet", "Refresh reads the folder and lists the images in it.",
        el("button", { type: "button", class: "btn primary", onclick: () => start("check") }, "Refresh"))
      : blankslate("Choose a folder", "isoshelf lists, checks and updates the images in the folder you choose.",
        el("button", { type: "button", class: "btn primary", onclick: openPicker }, "Choose folder")));
    $("shown").textContent = "";
    return;
  }

  const items = sortItems(state.report.items.filter(shown));

  for (const item of items) rows.append(renderRow(item));
  restoreRowFocus(savedFocus);
  // Like the key on a menu: only there when something in the list has the mark.
  $("legend").hidden = !items.some((item) => cautionOf(item));

  const total = state.report.items.length;
  $("shown").textContent = items.length === total ? plural(total, "image") : `${items.length} of ${plural(total, "image")}`;

  empty.hidden = items.length > 0;
  empty.replaceChildren();
  if (items.length === 0) {
    if (total === 0) {
      empty.append(blankslate("No images in this folder", "Add some from the catalog, or drop a file onto this page.",
        el("button", { type: "button", class: "btn primary", onclick: () => jumpTo("more") }, "Add images")));
    } else {
      empty.append(blankslate("No images match",
        `None of the ${plural(total, "image")} here match ${activeFilters().map((c) => c.label).join(", ")}.`,
        el("button", { type: "button", class: "btn primary", onclick: clearFilters }, "Clear filters")));
    }
  }
}

const STATUS_ORDER = STATUSES.map(([status]) => status);

// compareVersions reads versions the way people do: 22.10 is newer than 22.4.
function compareVersions(a, b) {
  const partsOf = (v) => (v || "").split(/[^a-zA-Z0-9]+/).flatMap((part) => part.match(/\d+|[a-zA-Z]+/g) || []);
  const left = partsOf(a), right = partsOf(b);
  for (let i = 0; i < Math.max(left.length, right.length); i++) {
    const x = left[i], y = right[i];
    if (x === undefined) return -1;
    if (y === undefined) return 1;
    const bothNumbers = /^\d+$/.test(x) && /^\d+$/.test(y);
    if (bothNumbers && Number(x) !== Number(y)) return Number(x) - Number(y);
    if (!bothNumbers && x !== y) return x < y ? -1 : 1;
  }
  return 0;
}

// Each sorter puts the most useful end first, so "descending" means the
// reverse of what the column's name suggests: largest, newest, most urgent.
function sorters() {
  const byName = (a, b) => a.name.localeCompare(b.name) || (a.path || "").localeCompare(b.path || "");
  const starred = (item) => (item.entry && (state.tracks[item.entry] || {}).starred ? 0 : 1);
  // A dismissed update sorts with the ones that are up to date (#56).
  const rank = (item) => STATUS_ORDER.indexOf(isDismissed(item) ? "up to date" : item.status);
  const text = (value) => (value || "").toLowerCase();
  return {
    attention: (a, b) => rank(a) - rank(b) || byName(a, b),
    favorites: (a, b) => starred(a) - starred(b) || rank(a) - rank(b) || byName(a, b),
    name: byName,
    size: (a, b) => (b.size || 0) - (a.size || 0) || byName(a, b),
    version: (a, b) => compareVersions(b.version, a.version) || byName(a, b),
    latest: (a, b) => compareVersions(b.latest, a.latest) || byName(a, b),
    file: (a, b) => text(a.path).localeCompare(text(b.path)) || byName(a, b),
    added: (a, b) => new Date(b.added || 0) - new Date(a.added || 0) || byName(a, b),
  };
}

// blank says whether a row has nothing to compare in this column: an image
// that isn't in the folder has no file, size or version. Those always sort
// last, whichever way round the column is, because a list that starts with
// blanks is a list you have to scroll past.
const BLANK = {
  size: (item) => !item.path || !item.size,
  version: (item) => !item.version,
  latest: (item) => !item.latest,
  file: (item) => !item.path,
  added: (item) => !item.added,
};

function sortItems(items) {
  const all = sorters();
  const compare = all[view.sort] || all.attention;
  const isBlank = BLANK[view.sort] || (() => false);

  const filled = [], blanks = [];
  for (const item of items) (isBlank(item) ? blanks : filled).push(item);
  filled.sort(compare);
  if (view.desc) filled.reverse();
  blanks.sort(all.name);
  return [...filled, ...blanks];
}


