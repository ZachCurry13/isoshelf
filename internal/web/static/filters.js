"use strict";

// The Filter menu and its chips: kinds, architectures and what to show,
// and whether an image passes them. The rows are in images.js.

// ---- Filters ---------------------------------------------------------------

const KINDS = [
  ["desktop", "Desktop"],
  ["gaming", "Gaming and handhelds"],
  ["server", "Server and homelab"],
  ["boards", "Raspberry Pi and other boards"],
  ["security", "Security and privacy"],
  ["rescue", "Rescue and tools"],
  ["windows", "Windows"],
  ["other", "Other"],
];

const ARCHES = [
  ["x86_64", "64-bit (x86_64)"],
  ["x86", "32-bit (x86)"],
  ["arm64", "ARM 64-bit"],
  ["arm", "ARM 32-bit"],
  ["multi", "Multi"],
];

// What an architecture is called on a badge, and what it is called in full.
//
// The badge used to show the catalog's own word for it, which for 32-bit
// images is "x86" - and "x86" reads to most people as the ordinary kind,
// which is to say 64-bit. The catalog was never wrong (every x86 entry says
// "(32-bit)" in its name); the badge was. So the badge says the bit width, and
// the full name is in the details panel (no tooltip: Primer puts them only on
// things you can press).
const ARCH_BADGE = {
  "x86_64": "64-bit",
  "x86": "32-bit",
  "arm64": "ARM64",
  "arm": "ARM32",
  "multi": "Multi",
};
const ARCH_FULL = Object.fromEntries(ARCHES);

// archBadge draws one, or nothing when there is no architecture to show.
//
// Ordinary 64-bit PC images get none (v0.7.0): nearly every row said
// "64-bit", which told nobody anything and hid the rows where it matters.
// always is for the few places choosing between the two is the point, like
// naming a file.
function archBadge(arch, always) {
  if (!arch || (arch === "x86_64" && !always)) return null;
  return el("span", { class: "label" },
    ARCH_BADGE[arch] || arch);
}

const SHOW = [
  ["updates", "Updates available"],
  ["manual", "Can't be downloaded here"],
  ["duplicates", "Possible duplicates"],
  ["favorites", "Favorites"],
  ["older", "Older versions"],
  ["caution", "Has a caution"],
];

// cantDownload says isoshelf can see or link to this image but won't fetch it:
// there is no checksum on the project's own site to check a download against,
// or its download has to be done by hand.
function cantDownload(item) {
  return Boolean(item.entry) && Boolean(item.updates) && item.updates !== "download";
}

// noDownloadWhy says why there is no Update button, in words.
function noDownloadWhy(item) {
  return item.updates === "manual"
    ? "isoshelf only links to this one: the project doesn't publish what isoshelf needs to check a download " +
      "(a checksum on its own site), or its download page has to be used by hand."
    : "isoshelf can see the newest version, but the project doesn't publish a checksum on its own site " +
      "that a download could be checked against, so isoshelf won't fetch it. Get it from the project's " +
      "page, then put the file in this folder (or add it from your computer) and isoshelf will recognize it.";
}

// renderFilters fills the Filter menu with what this folder actually holds,
// and shows every filter that is on as a chip above the list.
function renderFilters() {
  const box = $("filter-items");
  box.replaceChildren();
  if (!state.report) return;
  const items = state.report.items;
  const has = (pick) => items.some(pick);

  const group = (title, boxes) => boxes.length
    ? el("div", { class: "filter-group" }, el("div", { class: "filter-title" }, title), boxes)
    : null;

  // A group with nothing in it is null, and append would write that as a word.
  box.append(...[
    group("Show", SHOW.filter(([key]) => {
      if (key === "updates") return has((it) => it.status === "update available" && !isDismissed(it));
      if (key === "manual") return has(cantDownload);
      if (key === "favorites") return has((it) => it.entry && (state.tracks[it.entry] || {}).starred);
      if (key === "older") return has(isOlder);
      if (key === "duplicates") return has(isDuplicate);
      return has((it) => cautionOf(it));
    }).map(([key, label]) => filterBox(label, view.show[key], (on) => {
      view.show[key] = on;
    }))),
    group("Kind", KINDS.filter(([kind]) => has((it) => (it.category || "other") === kind))
      .map(([kind, label]) => filterBox(label, view.kinds.includes(kind), (on) => {
        view.kinds = on ? [...view.kinds, kind] : view.kinds.filter((k) => k !== kind);
      }))),
    group("Architecture", ARCHES.filter(([arch]) => has((it) => it.arch === arch))
      .map(([arch, label]) => filterBox(label, view.arches.includes(arch), (on) => {
        view.arches = on ? [...view.arches, arch] : view.arches.filter((a) => a !== arch);
      }))),
  ].filter(Boolean));

  const count = activeFilters().length;
  const badge = $("filter-count");
  badge.hidden = count === 0;
  badge.textContent = count;
  setAvailable($("filter-clear"), count > 0, "No filters are on.");
  renderChips();
}

function filterBox(label, checked, set) {
  return el("label", { class: "check" },
    el("input", {
      type: "checkbox",
      checked: checked || undefined,
      onchange: (e) => {
        set(e.target.checked);
        saveView();
        renderFilters();
        renderRows();
      },
    }),
    label);
}

// activeFilters lists what is filtering the list right now: each one gets a
// chip, so a short list always says why it is short.
function activeFilters() {
  const chips = [];
  if (view.status) {
    chips.push({ label: statusWord(view.status), off: () => { view.status = ""; } });
  }
  for (const [key, label] of SHOW) {
    if (view.show[key]) chips.push({ label, off: () => { view.show[key] = false; } });
  }
  for (const [kind, label] of KINDS) {
    if (view.kinds.includes(kind)) chips.push({ label, off: () => { view.kinds = view.kinds.filter((k) => k !== kind); } });
  }
  for (const [arch, label] of ARCHES) {
    if (view.arches.includes(arch)) chips.push({ label, off: () => { view.arches = view.arches.filter((a) => a !== arch); } });
  }
  const query = $("search").value.trim();
  if (query) chips.push({ label: `“${query}”`, off: () => { $("search").value = ""; } });
  return chips;
}

function renderChips() {
  const box = $("chips");
  const chips = activeFilters();
  box.hidden = chips.length === 0;
  // Nothing may be handed to replaceChildren in place of a node: unlike el,
  // it doesn't skip a null but writes the word "null" on the page.
  box.replaceChildren(...[
    ...chips.map((chip) => el("button", {
      type: "button", class: "chip-off", title: "Stop filtering by this",
      onclick: () => {
        chip.off();
        saveView();
        renderFilters();
        renderRows();
      },
    }, chip.label, el("span", { class: "x" }, icon("x-16")))),
    // Missing images are shown to be got back, so the list offers that.
    view.status === "missing" && downloadableMissing().length
      ? el("button", {
          type: "button", class: "btn small", onclick: downloadMissing,
        }, "Download all")
      : null,
    // Older versions are shown to be cleared, so the list offers that.
    view.show.older && state.report
      ? el("button", {
          type: "button", class: "btn small", disabled: scanning(),
          onclick: () => reviewOlder(state.report.items.filter(shown)),
        }, "Review and clear")
      : null,
    chips.length > 1
      ? el("button", { type: "button", class: "linkish", onclick: clearFilters }, "Clear all")
      : null,
  ].filter(Boolean));
}

function clearFilters() {
  resetFilters();
  saveView();
  renderFilters();
  renderRows();
}

function resetFilters() {
  view.status = "";
  view.kinds = [];
  view.arches = [];
  for (const [key] of SHOW) view.show[key] = false;
  $("search").value = "";
}

// shown says whether the search and the filters leave this image in the list.
function shown(item) {
  const query = $("search").value.trim().toLowerCase();
  const haystack = `${item.name} ${item.path || ""} ${item.entry || ""} ${item.family || ""}`.toLowerCase();
  const starred = item.entry && (state.tracks[item.entry] || {}).starred;
  return (!view.status || item.status === view.status) &&
    (!query || haystack.includes(query)) &&
    (!view.kinds.length || view.kinds.includes(item.category || "other")) &&
    (!view.arches.length || view.arches.includes(item.arch)) &&
    (!view.show.updates || (item.status === "update available" && !isDismissed(item))) &&
    (!view.show.manual || cantDownload(item)) &&
    (!view.show.favorites || starred) &&
    (!view.show.older || isOlder(item)) &&
    (!view.show.duplicates || isDuplicate(item)) &&
    (!view.show.caution || cautionOf(item));
}
