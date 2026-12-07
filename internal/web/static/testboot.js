"use strict";

// Test boot: start an image in QEMU, a free program that pretends to be a
// computer, to see it come up before it goes on a USB stick. The window opens
// on the computer isoshelf runs on; the file is never written to and the test
// has no network. The server says whether this can work from here
// (state.test_boot); where it can't, the button explains instead of hiding.

// testBootable says whether a file is the kind a virtual computer can start.
function testBootable(item) {
  return item.path && /\.(iso|img|raw)$/i.test(item.path);
}

// whyNotHere says, in words, why Test boot can't start on this isoshelf and
// what to do instead, so the button is never just missing.
function whyNotHere() {
  if (state.server) {
    return "isoshelf is open to a network here, on a NAS or server, so a test window would open on that machine, where nobody is watching. " +
      "To try this image, save it on your own computer and start it in QEMU or VirtualBox. " +
      (state.allow_downloads
        ? "The download button on its row saves it."
        : "Turn on Allow downloads in Settings, Image list, and each image gets a download button.");
  }
  return state.test_boot.why;
}

async function testBoot(item) {
  const tb = state.test_boot;
  if (state.server || !tb.available) {
    await ask("Test boot isn't available here", whyNotHere(), [{ label: "Close", value: true, primary: true }]);
    return;
  }
  const buttons = [{ label: "Start the test", value: "bios", primary: true }];
  if (tb.uefi) buttons.push({ label: "Start as a newer computer (UEFI)", value: "uefi" });
  buttons.push({ label: "Cancel", value: null });
  const how = await ask(
    `Test boot ${baseName(item.path)}?`,
    "A window opens and the image starts in a pretend computer with 2 GB of memory and no network. " +
    "Nothing is saved: the file doesn't change, and whatever happens in the test is thrown away when you close the window.",
    buttons);
  if (!how) return;
  try {
    await api("POST", "/api/testboot", { path: item.path, uefi: how === "uefi" });
  } catch (err) {
    showNotice(err.message, true);
    return;
  }
  await refresh();
}

async function stopTestBoot() {
  try {
    await api("POST", "/api/testboot/stop");
  } catch (err) {
    showNotice(err.message, true);
  }
  await refresh();
}

// testBootButton is the button for an image, on its row and in its details.
// It is always there for an image a virtual computer could start: where it
// can't run it says why when pressed, rather than leaving people to wonder.
// While this image is under test it becomes "Close the test".
function testBootButton(item, small) {
  if (!testBootable(item)) return null;
  const cls = small ? "btn small" : "btn";
  if (state.test_boot.running === item.path) {
    return el("button", { type: "button", class: cls, onclick: stopTestBoot }, "Close the test");
  }
  return el("button", {
    type: "button", class: cls, disabled: scanning() || !!state.test_boot.running,
    "aria-label": small ? `Test boot ${item.path}` : null,
    title: small ? "Start this image in a pretend computer to see it boot" : null,
    onclick: () => testBoot(item),
  }, "Test boot");
}
