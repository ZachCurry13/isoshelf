"use strict";

// Test boot: start an image in QEMU, a free program that pretends to be a
// computer, to see it come up before it goes on a USB stick. The window opens
// on the computer isoshelf runs on; the file is never written to, and the test
// has no network unless the box asking for one is ticked. The server says whether this can work from here
// (state.test_boot); where it can't, the button explains instead of hiding.

// testBootable says whether a file is the kind a virtual computer can start.
function testBootable(item) {
  return item.path && /\.(iso|img|raw)$/i.test(item.path);
}

// whyNotHere says, in words, why Test boot can't start on this isoshelf and
// what to do instead, so the button is never just missing.
function whyNotHere() {
  const tb = state.test_boot;
  if (!state.server) return tb.why;
  return `${tb.why} Or save the image on your own computer and start it in QEMU or VirtualBox. ` +
    (state.allow_downloads
      ? "The download button on its row saves it."
      : "Turn on Allow downloads in Settings, Image list, and each image gets a download button.");
}

async function testBoot(item) {
  const tb = state.test_boot;
  if (!tb.available) {
    await ask("Test boot isn't available here", whyNotHere(), [{ label: "Close", value: true, primary: true }]);
    return;
  }
  const inPage = tb.mode === "browser";
  const buttons = [{ label: "Start test", value: "bios", primary: true }];
  if (tb.uefi) buttons.push({ label: "Start with UEFI", value: "uefi" });
  buttons.push({ label: "Cancel", value: null });
  // Never remembered: each test starts with no network.
  const network = el("input", { type: "checkbox" });
  const extra = el("div", null,
    el("label", { class: "check" }, network, "Connect to the internet"),
    el("p", { class: "muted" }, `The image could then also reach ${inPage ? "this server" : "this computer"} and your home network. Tick it only for an image you trust.`));
  const how = await ask(
    "Start test boot",
    `${baseName(item.path)}: ` + (inPage
      ? "the image starts in a pretend computer on this server, and its screen appears in this page. "
      : "a window opens and the image starts in a pretend computer. ") +
    "It gets up to 8 GB of memory, as much as can be spared, and an empty drive to try installing onto. " +
    "Nothing is saved: the file doesn't change, and whatever happens in the test is thrown away when you stop it." +
    (tb.uefi ? " Start with UEFI to start it the way a newer computer would." : ""),
    buttons, extra);
  if (!how) return;
  try {
    await api("POST", "/api/testboot", { path: item.path, uefi: how === "uefi", network: network.checked });
  } catch (err) {
    showNotice(err.message, true);
    return;
  }
  await refresh();
  if (inPage) openScreen(item);
}

// ---- the screen, when the test runs on a server ----

let viewer = null;

// openScreen shows the running test's screen in the page. The screen may take
// a moment to be ready, so a connection that fails before it has started is
// tried again a few times.
async function openScreen(item) {
  if (viewer) { // already showing: bring it back rather than start another
    $("screen").classList.remove("min");
    return;
  }
  const dialog = $("screen");
  const status = $("screen-status");
  const canvas = $("screen-canvas");
  $("screen-title").textContent = `Test boot ${baseName(item.path)}`;
  const finish = () => {
    if (viewer) viewer.stop();
    viewer = null;
    if (dialog.open) dialog.close();
  };
  $("screen-hide").onclick = finish;
  $("screen-stop").onclick = async () => { finish(); await stopTestBoot(); };
  typingBox($("screen-type"));
  $("screen-keyboard").onclick = () => $("screen-type").focus();
  dialog.addEventListener("close", () => { if (viewer) { viewer.stop(); viewer = null; } }, { once: true });
  // show(), not showModal(): the page behind stays usable.
  if (!dialog.open) dialog.show();
  floatScreen(dialog, $("screen-bar"), $("screen-min"));
  status.textContent = "Starting the screen…";
  const url = `${location.protocol === "https:" ? "wss" : "ws"}://${location.host}/api/testboot/screen`;
  for (let attempt = 1; dialog.open && attempt <= 6; attempt++) {
    viewer = new Viewer(canvas, url, (text) => { status.textContent = text; });
    $("screen-keys").onclick = () => viewer && viewer.sendCtrlAltDel();
    try {
      await viewer.run();
    } catch (err) {
      if (!dialog.open || viewer.stopped) return;
      if (viewer.handshaken) {
        status.textContent = "The test has ended. Close this to go back.";
        refresh();
        return;
      }
      status.textContent = attempt < 6 ? "Waiting for the screen…" : `Couldn't show the screen (${err.message}).`;
      await new Promise((resolve) => setTimeout(resolve, 700));
      continue;
    }
    break;
  }
}

async function stopTestBoot() {
  try {
    await api("POST", "/api/testboot/stop");
  } catch (err) {
    showNotice(err.message, true);
  }
  await refresh();
}

// typingBox turns an ordinary text box into the way to type into the test
// computer: focusing it is what brings up a phone's keyboard. What is written
// is passed on and the box stays empty.
function typingBox(box) {
  const special = new Set(["Enter", "Backspace", "Tab", "Escape", "ArrowLeft", "ArrowUp", "ArrowRight", "ArrowDown", "Delete"]);
  box.value = "";
  box.onkeydown = (e) => {
    if (!viewer || !special.has(e.key)) return;
    e.preventDefault();
    viewer.press(KEYSYMS[e.key]);
  };
  box.oninput = (e) => {
    if (viewer) {
      if (e.inputType === "deleteContentBackward") viewer.press(KEYSYMS.Backspace);
      else if (e.inputType === "insertLineBreak" || e.inputType === "insertParagraph") viewer.press(KEYSYMS.Enter);
      else viewer.type(box.value);
    }
    box.value = "";
  };
}

// testBootButton is the button for an image, on its row and in its details.
// It is always there for an image a virtual computer could start: where it
// can't run it says why when pressed, rather than leaving people to wonder.
// While this image is under test it becomes "Show screen" when the screen is
// in the page, or "Stop test" when the test has a window of its own.
function testBootButton(item, small) {
  if (!testBootable(item)) return null;
  const cls = small ? "btn small" : "btn";
  if (state.test_boot.running === item.path) {
    return state.test_boot.mode === "browser"
      ? el("button", { type: "button", class: cls, onclick: () => openScreen(item) }, "Show screen")
      : el("button", { type: "button", class: cls, onclick: stopTestBoot }, "Stop test");
  }
  return el("button", {
    type: "button", class: cls, disabled: scanning() || !!state.test_boot.running,
    "aria-label": small ? `Test boot ${item.path}` : null,
    title: small ? "Start this image in a pretend computer to see it boot" : null,
    onclick: () => testBoot(item),
  }, "Test boot");
}

// The switch that lets a server run tests at all (it is off until its owner
// says so). It is added to the network settings by torrents.js, which loads
// after that group exists.
const TESTBOOT_SERVER_SETTING = {
  name: "Test boot on this server",
  fields: ["test_boot_on_server"],
  hint: "Lets an image be started in a pretend computer on this server, with its screen shown in the page.",
  words: "test boot qemu virtual machine try live cd iso screen vnc",
  available: () => state && state.server,
  control: () => switchRow("Test boot on this server", state.test_boot_on_server, (on) => ({ test_boot_on_server: on })),
  note: () => "Uses this server's memory and processor while a test runs. Everyone who can sign in can see and type into it, and can connect it to this server's network.",
};
