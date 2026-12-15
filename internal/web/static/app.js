"use strict";

// The page itself: what isoshelf has told it, how it asks, and what gets
// drawn when the answer changes. Each part of the page has its own file
// beside this one - drawing (render.js), sizes and dates (format.js), the
// list (images.js), downloads (downloads.js), updating
// and identifying (actions.js), the folder chooser (folders.js), the archive
// and history (archive.js) and Settings (settings.js). They are plain
// scripts sharing the same names, loaded in the order index.html lists them.

// Statuses in the order the report sorts them, with their color class.
const STATUSES = [
  ["checksum mismatch", "s-bad"],
  ["update available", "s-update"],
  ["EOL", "s-eol"],
  ["not bootable", "s-warn"],
  ["missing", "s-missing"],
  ["unrecognized", "s-muted"],
  ["check failed", "s-bad"],
  ["unknown", "s-muted"],
  ["not checked", "s-muted"],
  ["manual", "s-manual"],
  ["up to date", "s-ok"],
];
const STATUS_CLASS = Object.fromEntries(STATUSES);

const UPDATES_LABEL = {
  "download": "Update checks and downloads",
  "check-only": "Update checks",
  "manual": "Download page link",
};

const $ = (id) => document.getElementById(id);

let state = null;
let catalog = null;
let statusFilter = null;
let pollTimer = null;
let autoScanned = false;
// drawn is drawnKey of the state the page last drew in full; lastScan the
// scan time the catalog was fetched for.
let drawn = "";
let lastScan;

// What the list shows, kept in the browser between visits. Filters live in
// one menu and show up as chips, so it is always clear why the list is short.
const view = {
  sort: "attention",
  desc: false,
  show: { updates: false, manual: false, favorites: false, older: false, caution: false },
  kinds: [],
  arches: [],
  status: "",
};

function loadView() {
  let saved = {};
  try {
    saved = JSON.parse(localStorage.getItem("isoshelf.view") || "{}");
  } catch {
    // A browser that will not remember settings is fine; the defaults apply.
  }
  Object.assign(view, saved, { show: { ...view.show, ...(saved.show || {}) } });
  // Older versions kept each filter on its own; carry those over once.
  if (saved.category) view.kinds = [saved.category];
  if (saved.arch) view.arches = [saved.arch];
  if (saved.updatesOnly) view.show.updates = true;
  if (saved.favoritesOnly) view.show.favorites = true;
  if (saved.olderOnly) view.show.older = true;
  // "Recently changed" became "Recently added": a copied file keeps its old
  // change date, so it never answered the question people were asking.
  if (view.sort === "modified") view.sort = "added";
  delete view.category;
  delete view.arch;
  delete view.updatesOnly;
  delete view.favoritesOnly;
  delete view.olderOnly;
  $("sort").value = view.sort;
}

function saveView() {
  try {
    localStorage.setItem("isoshelf.view", JSON.stringify(view));
  } catch {
    // Not being able to remember the choice does not matter.
  }
}

// ---- Talking to isoshelf -------------------------------------------------

async function api(method, path, body) {
  const options = { method, headers: { "X-Isoshelf": "1" } };
  if (body !== undefined) {
    options.headers["Content-Type"] = "application/json";
    options.body = JSON.stringify(body);
  }
  let response;
  try {
    response = await fetch(path, options);
  } catch {
    throw new Error("isoshelf isn't responding. Check that it is still running, then reload the page.");
  }
  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    throw new Error(data.error || `isoshelf answered with an error (${response.status} ${response.statusText}). Reload the page and try again.`);
  }
  return data;
}

async function refresh() {
  try {
    state = await api("GET", "/api/state");
  } catch (err) {
    // Restarting into an update, isoshelf is away for a moment on purpose.
    if (selfUpdating()) {
      schedule(1000);
      return;
    }
    showNotice(err.message, true);
    schedule(5000);
    return;
  }
  if (selfArrived()) return;
  // A new scan changes which catalog images are already here.
  if (state.updated_at !== lastScan) {
    lastScan = state.updated_at;
    catalog = null;
  }
  // A mistake while drawing must never stop the page from updating.
  try {
    // Downloads can run for an hour, and the page asks how they're doing
    // twice a second. Redrawing everything each time would close open menus
    // and lose the button that had focus, so only the moving parts move
    // unless something else changed.
    if (drawnKey(state) === drawn) renderMoving();
    else render();
  } catch (err) {
    showNotice(`Something went wrong while drawing the page: ${err.message}`, true);
  }
  if (state.run || downloading() || selfUpdating()) {
    schedule(selfUpdating() ? 1000 : 600);
    return;
  }
  if (state.target && !state.report && !state.error && !autoScanned) {
    autoScanned = true;
    start("scan");
  } else if (!state.target && !$("picker").open) {
    openPicker();
  }
}

function schedule(ms) {
  clearTimeout(pollTimer);
  pollTimer = setTimeout(refresh, ms);
}

async function start(kind) {
  try {
    await api("POST", `/api/${kind}`);
    catalog = null;
  } catch (err) {
    showNotice(err.message, true);
  }
  refresh();
}

// ---- Wiring ----------------------------------------------------------------

document.addEventListener("DOMContentLoaded", () => {
  markTab = followScroll();
  // A control marked aria-disabled (setAvailable) stays reachable but does nothing.
  document.addEventListener("click", (e) => {
    if (e.target.closest('[aria-disabled="true"]')) { e.preventDefault(); e.stopImmediatePropagation(); }
  }, true);
  // An open menu is pinned to the window; scrolling would leave it behind.
  document.addEventListener("scroll", closeMenus, true);
  window.addEventListener("resize", closeMenus);
  $("choose").addEventListener("click", openPicker);
  $("refresh").addEventListener("click", () => start("check"));
  $("cancel").addEventListener("click", async () => {
    try { await api("POST", "/api/cancel"); } catch (err) { showNotice(err.message, true); }
  });
  $("profile").addEventListener("change", (e) => {
    if (e.target.getAttribute("aria-disabled") === "true") { e.target.value = state.profile || "ventoy"; return; }
    changeProfile(e.target.value);
  });
  $("dock-toggle").addEventListener("click", () => {
    dockOpen = !dockOpen;
    renderDock();
  });
  $("dock-stop").addEventListener("click", stopDownloads);
  $("dock-clear").addEventListener("click", clearFinished);
  document.addEventListener("keydown", (e) => {
    if (e.key !== "Escape" || document.querySelector("dialog:modal")) return;
    // A menu sits on top of everything else, so it goes first - otherwise
    // Escape closed the panel underneath and left the menu hanging over it.
    if (document.querySelector("details.menu[open]")) {
      closeMenus();
    } else if (settingsOpen) {
      closeSettings();
    } else if (detailsOpen) {
      closeDetails();
    } else if (dockOpen) {
      dockOpen = false;
      renderDock();
    }
  });
  wireMenu($("filter"));
  $("filter-done").addEventListener("click", () => { $("filter").open = false; });
  $("filter-clear").addEventListener("click", clearFilters);
  $("search").addEventListener("input", () => { renderChips(); renderRows(); });
  $("details-close").addEventListener("click", closeDetails);
  $("what-mean").addEventListener("click", showMeanings);
  $("archive-empty").addEventListener("click", emptyRemoved);
  loadView();
  // Picking a sort from the list means the way that option is worded:
  // "largest first" is already the right way round.
  $("sort").addEventListener("change", (e) => {
    view.sort = e.target.value;
    view.desc = false;
    saveView();
    renderRows();
  });
  $("more-search").addEventListener("input", renderCatalog);
  for (const id of ["more-category", "more-arch", "more-sort", "more-updates", "more-fits", "more-popular"]) {
    $(id).addEventListener("change", renderCatalog);
  }
  $("identify-search").addEventListener("input", renderIdentifyCatalog);
  $("identify-forget").addEventListener("click", () => confirmIdentity("", ""));
  $("mine-save").addEventListener("click", saveMyName);
  $("picker-go").addEventListener("click", () => browse($("picker-input").value.trim()));
  $("picker-input").addEventListener("keydown", (e) => {
    if (e.key === "Enter") { e.preventDefault(); browse($("picker-input").value.trim()); }
  });
  $("picker-use").addEventListener("click", useFolder);
  wireUpload();
  $("picker-refresh").addEventListener("click", () => browse(pickerPath));
  refresh();
  // Keep "checked 5 min ago" fresh.
  setInterval(() => { if (state && !state.run && !downloading()) render(); }, 60000);
});
