"use strict";

// The Updates group of Settings: checking, updating by itself, what happens to
// the old file, the speed limit and the archive. The table it is part of is in
// settinglist.js.

const UPDATE_SETTINGS = {
  title: "Updates",
  short: "Updates",
  settings: [
      {
        name: "Check automatically",
        fields: ["auto_check"],
        hint: "Asks each project for its newest version when the page opens, and " +
          "remembers the answer for a day.",
        words: "automatic online check for updates network offline internet",
        control: () => switchRow("Check automatically", state && state.auto_check,
          (on) => ({ auto_check: on })),
        note: () => (state && state.checked_at)
          ? `Last asked ${timeAgo(state.checked_at)}.`
          : "",
      },
      {
        name: "Update images automatically",
        fields: ["auto_update", "auto_update_every"],
        hint: "Downloads and installs updates on a schedule, with nothing to press. " +
          "Verified the same way as when you press Update yourself.",
        words: "automatic update download schedule unattended daily weekly",
        control: () => el("div", { class: "setting-controls" },
          switchRow("Update images automatically", state && state.auto_update,
            (on) => ({ auto_update: on })),
          (state && state.auto_update)
            ? choiceRow("How often", [["day", "Every day"], ["week", "Every week"]],
              (state && state.auto_update_every) || "day", (every) => ({ auto_update_every: every }))
            : null),
        note: () => (state && state.auto_update)
          ? "Changes your folder while you aren't watching. Old files go the way the setting " +
            "below says, a pinned file stays where it is, nothing is deleted that you hadn't " +
            "already chosen to lose, and it stops before the folder is full."
          : "",
      },
      {
        name: "Update hours",
        fields: ["auto_update_window"],
        hint: "When the automatic update may start. An update you start yourself is never held back.",
        words: "hours window time of day night overnight schedule quiet bandwidth",
        available: () => state && (state.auto_update || state.notice_url),
        control: () => choiceRow("Update hours", [
          ["", "Any time"], ["1-6", "Overnight, 1:00 to 6:00"], ["22-6", "Late night, 22:00 to 6:00"],
          ["0-8", "Night and early morning, 0:00 to 8:00"], ["9-17", "During the day, 9:00 to 17:00"],
        ], (state && state.auto_update_window) || "", (auto_update_window) => ({ auto_update_window })),
        note: () => "Uses this computer's clock.",
      },
      {
        name: "Tell me about updates",
        fields: ["notice_url"],
        hint: "Posts one short message to an address you choose when the scheduled check finds updates. Leave it empty to turn it off.",
        words: "notification notify webhook ntfy message alert email phone push tell updates available",
        control: () => noticeControl(),
        note: () => (state && state.notice_error)
          ? `The last message wasn't delivered (${state.notice_error}).`
          : "Works with ntfy.sh or any address that accepts a plain-text post. The message names the images, never your folder.",
      },
      {
        name: "Make bootable by itself",
        fields: ["auto_rename"],
        hint: "Renames the files that only need a new name, like FydeOS's .bin to .img on a Ventoy drive, " +
          "after each scan. It never unpacks anything: that stays a button.",
        words: "automatic make bootable rename fix bin img ventoy",
        control: () => switchRow("Make bootable by itself", state && state.auto_rename, (on) => ({ auto_rename: on })),
        note: () => (state && state.auto_rename)
          ? "Changes names in your folder while you aren't watching. The file's content is checked first, as for the button."
          : "",
      },
      {
        name: "Replaced files",
        fields: ["old_files"],
        hint: "For every image. To keep one exact file whatever happens, pin it " +
          "in its own panel.",
        words: "what happens to the file an update replaces replace archive delete keep both old copies updates pin pinned",
        control: () => choiceRow("Replaced files", [
          ["replace", "Replace it"],
          ["archive", "Move it to the archive"],
          ["keep", "Keep both"],
        ], (state && state.old_files) || "replace", (old_files) => ({ old_files })),
      },
      {
        name: "Download speed limit",
        fields: ["download_limit"],
        hint: "The most of your internet connection isoshelf may use. Choose No limit " +
          "to use all you have; with a limit it also downloads more than one image at once when there is room.",
        words: "download speed limit bandwidth megabits mbit throttle slow internet parallel several at once",
        control: () => {
          // A pick-one list, so it saves the way every other setting here does.
          // A value set some other way (an older copy, the config file) is
          // kept in the list rather than quietly replaced.
          const now = (state && state.download_limit) || 0;
          const speeds = [10, 25, 50, 100, 200, 300, 500, 1000];
          if (now && !speeds.includes(now)) speeds.push(now);
          speeds.sort((a, b) => a - b);
          return choiceRow("Download speed limit",
            [["0", "No limit"], ...speeds.map((n) => [String(n), `${n.toLocaleString()} Mbit/s`])],
            String(now), (value) => ({ download_limit: Number(value) }));
        },
        note: () => "Only downloads from the internet are limited. Copying from another isoshelf on your network is not.",
      },
      {
        name: "Dismissed updates",
        fields: ["dismissed"],
        hint: "Updates you asked not to be shown, for a while or for good. Undo brings one back.",
        words: "dismiss dismissed hide ignore skip never update snooze undo",
        available: () => dismissedEntries().length > 0,
        control: () => dismissedControl(),
      },
      {
        name: "Empty archive automatically",
        fields: ["archive_after"],
        hint: "Delete archived files once they have waited this long. Off unless " +
          "you choose a number: the archive is how a removal is undone.",
        words: "archive empty the archive by itself delete timer days automatic old removed space free",
        control: () => choiceRow("Empty archive automatically", [
          [0, "Never"],
          [7, "After 7 days"],
          [30, "After 30 days"],
          [90, "After 90 days"],
        ], (state && state.archive_after) || 0,
          (archive_after) => ({ archive_after: Number(archive_after) })),
        // Said before it happens, not after: this is the one thing isoshelf
        // does by itself that throws something away.
        note: () => {
          if (!state || !state.archive_after) return "";
          if (!state.archive_due) {
            return `Nothing in the archive has waited ${state.archive_after} days yet.`;
          }
          return `${plural(state.archive_due, "file")} in the archive ` +
            `${state.archive_due === 1 ? "has" : "have"} waited longer than ` +
            `${state.archive_after} days and will be deleted, freeing ` +
            `${formatBytes(state.archive_due_bytes)}. Restore anything you want to keep first.`;
        },
      },
  ],
};


// noticeControl is the address box for "Tell me about updates", saved by its
// own button because a half-typed address mustn't be saved as you type.
function noticeControl() {
  const box = el("input", {
    type: "url", "aria-label": "Address to post to", placeholder: "https://ntfy.sh/your-topic",
    value: (state && state.notice_url) || "", class: "records-dir",
  });
  return el("div", { class: "setting-controls" }, box,
    el("button", { type: "button", class: "btn small", onclick: () => saveSetting({ notice_url: box.value }) }, "Save"));
}
