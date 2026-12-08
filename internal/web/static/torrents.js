"use strict";

// Sending an image's official torrent to a qBittorrent on another machine.
// The project's own torrent is the only kind isoshelf offers. isoshelf tags
// what it sends, and when qBittorrent says it has finished, copies the file
// into the folder through the same checksum check as a download; "move" mode
// then removes the torrent and its files from qBittorrent, only if the
// project's checksum matched. qBittorrent's login is kept in the settings
// file in the clear, which the setting says.

async function sendTorrent(item) {
  try {
    const sent = await api("POST", "/api/torrent/send", { entry: item.entry });
    flashNotice(`Sent ${sent.sent} to qBittorrent. It will be copied in when it finishes.`);
  } catch (err) {
    showNotice(err.message, true);
  }
  await refresh();
}

// torrentButton is in an image's details, for an image whose project
// publishes a torrent and when qBittorrent is set up.
function torrentButton(item) {
  const t = state.torrent || {};
  if (!item.entry || !item.torrent || !t.address) return null;
  return el("button", {
    type: "button", class: "btn", disabled: scanning(),
    onclick: () => sendTorrent(item),
  }, "Send to qBittorrent");
}

async function saveTorrent(box, fields) {
  const body = Object.fromEntries(Object.entries(fields).map(([k, input]) => [k, input.value]));
  try {
    state.torrent = await api("POST", "/api/torrent/config", body);
    fields.password.value = "";
    flashNotice(body.address ? "qBittorrent saved." : "qBittorrent is off.");
    render();
  } catch (err) {
    // The one field isoshelf can name as wrong is marked, and cleared as
    // soon as it is typed in again.
    if (/address/i.test(err.message)) {
      fields.address.setAttribute("aria-invalid", "true");
      fields.address.oninput = () => fields.address.removeAttribute("aria-invalid");
      fields.address.focus();
    }
    showNotice(err.message, true);
  }
}

async function testTorrent() {
  try {
    const r = await api("POST", "/api/torrent/test");
    flashNotice(`Connected to qBittorrent (web API ${r.version}).`);
  } catch (err) {
    showNotice(err.message, true);
  }
}

function torrentControl() {
  const t = state.torrent || {};
  const input = (label, value, extra) => el("input", { type: "text", class: "records-dir", "aria-label": label, value: value || "", ...extra });
  const fields = {
    address: input("qBittorrent address", t.address, { placeholder: "http://192.168.1.20:8080" }),
    user: input("qBittorrent username", t.user, { autocomplete: "off" }),
    password: input("qBittorrent password", "", {
      type: "password", autocomplete: "new-password", placeholder: t.has_password ? "Saved. Leave blank to keep it" : "Password",
    }),
    tag: input("Tag for torrents isoshelf sends", t.tag, { placeholder: "isoshelf" }),
    our_path: input("Finished files folder", t.our_path, { placeholder: "Empty if it is the same path" }),
  };
  fields.mode = el("select", { "aria-label": "When a torrent has finished" },
    el("option", { value: "seed", selected: t.mode !== "move" || undefined }, "Copy it in and keep seeding"),
    el("option", { value: "move", selected: t.mode === "move" || undefined }, "Copy it in, then remove it from qBittorrent"));
  const row = (label, control, caption) => el("label", { class: "field-row" },
    el("span", { class: "field-label" }, label), control, caption ? el("span", { class: "muted" }, caption) : null);
  const use = t.always ? "always" : t.slow_under ? "slow" : "";
  const option = (value, now, text) => el("option", { value, selected: value === now || undefined }, text);
  fields.use = el("select", { "aria-label": "Adding and updating" },
    option("", use, "Download directly"),
    option("slow", use, "Download directly, use the torrent if it’s slow"),
    option("always", use, "Use the torrent when there is one"));
  const under = String(t.slow_under || 25);
  fields.slow_under = el("select", { "aria-label": "Slow means under" },
    [...new Set(["5", "10", "25", "50", "100", under])].sort((a, b) => a - b).map((n) => option(n, under, `${n} Mbit/s`)));
  const slowRow = row("Slow means under", fields.slow_under, "For a full minute. isoshelf then sends the torrent and stops its own download.");
  slowRow.hidden = use !== "slow";
  fields.use.addEventListener("change", () => { slowRow.hidden = fields.use.value !== "slow"; });
  const box = el("div", { class: "torrent-form" });
  box.append(
    row("Address", fields.address), row("Username", fields.user), row("Password", fields.password),
    row("Tag", fields.tag, "Marks the torrents isoshelf adds"),
    row("Adding and updating", fields.use, "Images without a torrent still download directly, and so do automatic updates."),
    slowRow,
    row("When finished", fields.mode),
    row("Finished files folder", fields.our_path,
      "The folder as isoshelf opens it, if that path differs from qBittorrent's. In a container, add the folder to the container."),
    el("div", { class: "setting-controls form-actions" },
      el("button", { type: "button", class: "btn small", disabled: !t.address, onclick: testTorrent }, "Test connection"),
      el("button", { type: "button", class: "btn small primary", onclick: () => saveTorrent(box, fields) }, "Save")));
  return box;
}

function torrentNote() {
  const t = state.torrent || {};
  if (t.error) return `qBittorrent couldn't be reached just now (${t.error}).`;
  if (t.torrents && t.torrents.length) {
    return "Waiting on qBittorrent: " + t.torrents.map((x) => `${x.name} ${Math.round(x.progress * 100)}%`).join(", ") + ".";
  }
  return "The login is kept in isoshelf's settings file as plain text, so anyone who can read that file can read it.";
}

const TORRENT_SETTING = {
  name: "qBittorrent",
  fields: ["torrent"],
  hint: "Send a project's own torrent to qBittorrent on another computer, and have the finished file copied into this folder and checked.",
  words: "torrent qbittorrent bittorrent seed seeding magnet download tag category send finished move delete completed",
  control: torrentControl,
  note: torrentNote,
};

NETWORK_SETTINGS.settings.push(TESTBOOT_SERVER_SETTING, TORRENT_SETTING);
