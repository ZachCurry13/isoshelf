"use strict";

// Sets: a named group of images kept in isoshelf, such as "Lab kit", that can
// fill any folder. Made from the open folder's images, filled through the same
// preview as a drive's list (drivelist.js), so nothing is fetched until the
// plan has been shown and ticked. Only the names of the images are kept; the
// files always come from their projects' own sites.

// setOptions are the Fill from choices for the sets.
function setOptions() {
  return ((state && state.sets) || []).map((s) =>
    el("option", { value: `set:${s.name}` }, `Set: ${s.name} (${s.count})`));
}

// chosenSet is the name of the set a Fill from choice stands for, or "".
function chosenSet(value) {
  return value.startsWith("set:") ? value.slice(4) : "";
}

async function saveAsSet() {
  const name = el("input", { type: "text", class: "records-dir", maxlength: "60", "aria-label": "Set name", placeholder: "Lab kit" });
  const answer = await ask(
    "Save as set",
    "A set remembers which images this folder has, so you can fill another folder with them later. A set with the same name is replaced.",
    [
      { label: "Cancel", value: null },
      {
        label: "Save set", value: true, primary: true,
        run: async () => {
          if (!name.value.trim()) {
            showNotice("Give the set a name.", true);
            return false;
          }
          state.sets = await api("POST", "/api/sets", { name: name.value });
        },
      },
    ], el("label", { class: "field-row" }, el("span", { class: "field-label" }, "Set name"), name));
  if (answer) {
    flashNotice(`Saved the set ${name.value.trim()}.`);
    await refresh();
  }
}

async function deleteSet(name) {
  const go = await ask("Delete set",
    `Only the set ${name} goes: its name and list. No image in any folder is touched.`,
    [{ label: "Cancel", value: null }, { label: "Delete set", value: true, danger: true }]);
  if (!go) return;
  try {
    await api("POST", "/api/sets/delete", { name });
  } catch (err) {
    showNotice(err.message, true);
  }
  await refresh();
}
