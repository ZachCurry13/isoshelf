"use strict";

// Moving downloads in the open list with the keyboard, and keeping focus on
// the one that moved. The list itself is in dockitems.js.

// rememberFocus and restoreFocus keep the keyboard on the download that was
// just moved, across the list being rebuilt; after one is taken off the
// queue, on its neighbor.
function rememberFocus() {
  const active = document.activeElement;
  if (!active || !active.dataset || !active.dataset.focus || !$("dock-list").contains(active)) return null;
  const [id, act] = active.dataset.focus.split(":");
  const index = [...$("dock-list").querySelectorAll("li.queued")].indexOf(active.closest("li"));
  return { id, act, index };
}

function restoreFocus(saved) {
  if (!saved) return;
  const list = $("dock-list");
  const same = list.querySelector(`[data-focus="${saved.id}:${saved.act}"]:not(:disabled)`) ||
    list.querySelector(`[data-focus^="${saved.id}:"]:not(:disabled)`);
  if (same) {
    same.focus();
    return;
  }
  const queued = [...list.querySelectorAll("li.queued")];
  const near = saved.index >= 0 ? queued[Math.min(saved.index, queued.length - 1)] : null;
  const button = near && (near.querySelector(`[data-focus$=":${saved.act}"]:not(:disabled)`) || near.querySelector("[data-focus]:not(:disabled)"));
  (button || $("dock-toggle")).focus();
}

// announce says something to people who can't see the list move. It is the
// only way a keyboard or screen-reader user learns where a drag put an item.
function announce(text) {
  const live = $("dock-announce");
  live.textContent = "";
  setTimeout(() => { live.textContent = text; }, 50);
}

// grabbed is the download picked up with the keyboard, and where it was
// picked up from, so Escape can put it back.
let grabbed = null;

// gripFor is the keyboard way to do what dragging does (Primer's drag and
// drop pattern): Space picks the item up, the arrow keys move it, Space drops
// it, Escape puts it back, and each step is announced.
function gripFor(job, i, count) {
  const grip = el("button", {
    type: "button", class: "grip", "data-focus": `${job.id}:grip`,
    "aria-label": `Reorder ${job.name}`,
    "aria-pressed": grabbed && grabbed.id === job.id ? "true" : "false",
    "aria-description": "Press Space to pick it up, the arrow keys to move it, Space to drop it, Escape to cancel.",
    "data-tooltip": "Drag to reorder",
  }, icon("grabber-16"));
  const where = (n) => `position ${n + 1} of ${count}`;
  grip.addEventListener("keydown", async (e) => {
    if (e.key === " " || e.key === "Enter") {
      e.preventDefault();
      if (grabbed && grabbed.id === job.id) {
        grabbed = null;
        grip.setAttribute("aria-pressed", "false");
        announce(`Dropped ${job.name} at ${where(i)}.`);
      } else {
        grabbed = { id: job.id, from: i };
        grip.setAttribute("aria-pressed", "true");
        announce(`Picked up ${job.name}, ${where(i)}. Use the arrow keys to move it, Space to drop it, Escape to cancel.`);
      }
    } else if (grabbed && grabbed.id === job.id && (e.key === "ArrowUp" || e.key === "ArrowDown")) {
      e.preventDefault();
      const to = i + (e.key === "ArrowUp" ? -1 : 1);
      if (to < 0 || to >= count) return announce(`${job.name} is already ${to < 0 ? "first" : "last"}.`);
      await moveJob(job, to);
      announce(`Moved ${job.name} to ${where(to)}.`);
    } else if (grabbed && grabbed.id === job.id && e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      const back = grabbed.from;
      grabbed = null;
      await moveJob(job, back);
      announce(`Canceled. ${job.name} is back at ${where(back)}.`);
    }
  });
  return grip;
}
