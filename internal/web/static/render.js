"use strict";

// Drawing the page from what isoshelf last said: the whole of it when the
// state changes, only the moving parts while something runs. The state and
// the wiring are in app.js.

// ---- Rendering -----------------------------------------------------------

function el(tag, attrs = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(attrs)) {
    if (value === undefined || value === null || value === false) continue;
    if (key === "class") node.className = value;
    else if (key.startsWith("on")) node.addEventListener(key.slice(2), value);
    else node.setAttribute(key, value === true ? "" : value);
  }
  for (const child of children.flat()) {
    if (child === null || child === undefined) continue;
    node.append(child instanceof Node ? child : document.createTextNode(String(child)));
  }
  return node;
}

// drawnKey is the state minus the parts that move on their own: progress and
// free space. When it hasn't changed, renderMoving is enough.
function drawnKey(s) {
  const { run, space, downloads, ...rest } = s;
  let queue = downloads;
  if (downloads && downloads.running) {
    // The running downloads' progress moves twice a second and is drawn by
    // renderDockProgress. Leaving it in here would redraw the whole page
    // that often, closing any open menu, which is the very thing this key
    // exists to avoid.
    const running = downloads.running.map((job) => {
      const { stage, done, total, speed, ...rest } = job;
      return rest;
    });
    queue = { ...downloads, running };
  }
  return JSON.stringify([rest, queue, run ? run.kind : null]);
}

// renderMoving updates only what changes while something runs.
function renderMoving() {
  renderSpace();
  renderRun();
  renderDockProgress();
}

// freshness says when the list was last brought up to date. Scanning and
// checking are two different questions - what is in the folder, and what the
// projects have published - and the answer to the second can be older,
// because an answer from earlier today is used as it stands.
function freshness() {
  if (!state.updated_at) return "";
  if (!state.report || !state.report.checked) return `Scanned ${timeAgo(state.updated_at)}`;
  return `Checked ${timeAgo(state.checked_at || state.updated_at)}`;
}

function renderSpace() {
  const parts = [];
  // What the images themselves take up, which is the number someone
  // deciding what to clear actually wants. A folder can hold plenty else.
  const used = imageBytes();
  if (used) parts.push(`${formatBytes(used)} in images`);
  if (state.space && state.space.total) {
    parts.push(`${formatBytes(state.space.free)} free of ${formatBytes(state.space.total)}`);
  }
  $("space").textContent = parts.join(" · ");
}

// imageBytes is how much room the images in this folder use. Entries with no
// file - an image isoshelf expected but didn't find - count for nothing.
function imageBytes() {
  if (!state.report) return 0;
  return state.report.items.reduce((sum, it) => sum + (it.path ? it.size || 0 : 0), 0);
}

// scanning is true while a scan or check runs; state.run is that and nothing
// else now, since a download has its own slot. Downloads are different: the
// page stays usable while they run, and more can be added to the queue - a
// scan included.
function scanning() {
  return Boolean(state.run);
}

// downloading is true while an image is coming down. Only the few things that
// pull the ground out from under it - switching folders, emptying the archive
// - wait for that.
function downloading() {
  return downloads().running.length > 0;
}

function render() {
  drawn = drawnKey(state);
  // A scan holds up another scan; switching folders waits for downloads and
  // for a file still arriving from this computer, as the server does.
  const busy = scanning();
  const engaged = busy || downloading() || uploading();
  $("version").textContent = state.version;
  // The tab's name. Somebody running one isoshelf on their desktop and
  // another on their NAS has two tabs otherwise called the same thing, and
  // the one that can change a whole household's drive is the one worth
  // being able to pick out.
  document.title = state.server ? "isoshelf server" : "isoshelf";
  // The look is settings.js's business, and so is the panel itself.
  applyAppearance(state.appearance);
  renderSettings();

  renderSelfUpdate();

  // On a server the folder card is one line; the folder is in Settings.
  $("folder-card").classList.toggle("compact", Boolean(state.server && state.target));
  // The folder is the title of the page: its own name large, the rest of the
  // path beside it. On a server the path isn't shown (it is in Settings).
  const [parentPath, folderName] = state.server && state.target
    ? ["", "Images on this server"] : folderTitle(state.target);
  $("target-parent").textContent = parentPath;
  $("target-name").textContent = folderName;
  $("profile").value = state.profile || "ventoy";
  const wait = "Wait for what isoshelf is doing to finish.";
  setAvailable($("profile"), !engaged && Boolean(state.target), engaged ? wait : "Choose a folder first.");
  setAvailable($("choose"), !engaged, wait);
  setAvailable($("refresh"), !busy && Boolean(state.target), busy ? wait : "Choose a folder first.");
  $("updated-at").textContent = freshness();
  renderSpace();
  renderRun();
  renderDock();

  if (state.error) showNotice(state.error, true);
  else if (flash && Date.now() < flash.until) showNotice(flash.message, false);
  else if (state.warnings.length) showNotice(state.warnings.join(" "), false, "warning");
  else $("notice").hidden = true;

  renderJump();
  renderFirstRun();
  renderTodo();
  renderFilters();
  renderRows();
  renderFooter();
  renderCatalog();
  renderArchive();
  renderHistory();
  renderDetails();
  sayHowTheCheckWent();
  sayWhetherTheyMatched();
}

function renderRun() {
  const run = state.run;
  // Downloads have their own bar at the bottom of the page.
  $("run").hidden = !run;
  if (!run) return;
  let text = "Scanning the folder…";
  let fraction = null;
  if (run.stage === "hashing") {
    // Only images whose filename never changes need this, and only once
    // each, but on a USB drive it is minutes of reading.
    const which = run.items > 1 ? ` (${run.item} of ${run.items})` : "";
    text = `Checking what ${run.file} is${which} — this happens once per image`;
    if (run.total > 0) fraction = run.done / run.total;
  } else if (run.stage === "checking") {
    text = "Checking for updates…";
    if (run.total > 0) {
      text = `Checking for updates (${run.done} of ${run.total})…`;
      fraction = run.done / run.total;
    }
  } else if (run.stage === "saving") {
    text = "Saving…";
  }
  $("run-text").textContent = text;
  $("run-bar").classList.toggle("indeterminate", fraction === null);
  $("run-fill").style.width = fraction === null ? "" : `${Math.round(fraction * 100)}%`;
}
