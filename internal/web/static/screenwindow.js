"use strict";

// The floating window the test screen sits in: moved by its title bar, kept
// on the page, and minimized to the title bar so the rest of the page can be
// used while a test boots. Resizing is the browser's own (the corner). On a
// phone the stylesheet fills the screen or shows a bar, and nothing moves.

const narrowScreen = () => matchMedia("(max-width: 767px)").matches;

// place puts the window at x, y, never off the page.
function place(box, x, y) {
  const r = box.getBoundingClientRect();
  box.style.left = `${Math.max(0, Math.min(x, innerWidth - r.width))}px`;
  box.style.top = `${Math.max(0, Math.min(y, innerHeight - r.height))}px`;
  box.style.right = "auto";
  box.style.bottom = "auto";
}

function floatScreen(box, bar, minimize) {
  box.classList.remove("min");
  minimize.textContent = "Minimize";
  // Where the stylesheet put it, held by its top left corner from now on, so
  // that resizing from the other corner behaves.
  if (!narrowScreen()) {
    const r = box.getBoundingClientRect();
    place(box, r.left, r.top);
  }
  minimize.onclick = () => {
    const min = box.classList.toggle("min");
    minimize.textContent = min ? "Restore" : "Minimize";
    if (!narrowScreen()) {
      const r = box.getBoundingClientRect();
      // Back to full size may not fit where the bar was.
      place(box, r.left, r.top);
    }
  };
  bar.onpointerdown = (e) => {
    if (narrowScreen() || e.target.closest("button")) return;
    const r = box.getBoundingClientRect();
    const dx = e.clientX - r.left, dy = e.clientY - r.top;
    bar.setPointerCapture(e.pointerId);
    bar.onpointermove = (m) => place(box, m.clientX - dx, m.clientY - dy);
    bar.onpointerup = bar.onpointercancel = () => { bar.onpointermove = null; };
  };
  window.onresize = () => {
    if (!box.open || narrowScreen()) return;
    const r = box.getBoundingClientRect();
    place(box, r.left, r.top);
  };
}
