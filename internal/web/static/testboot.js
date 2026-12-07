"use strict";

// Test boot: start an image in QEMU, a free program that pretends to be a
// computer, to see it come up before it goes on a USB stick. The window opens
// on the computer isoshelf runs on; the file is never written to and the test
// has no network. The server says whether this can work from here
// (state.test_boot), so the button only appears where it can be answered.

// testBootable says whether a file is the kind a virtual computer can start.
function testBootable(item) {
  return item.path && /\.(iso|img|raw)$/i.test(item.path);
}

async function testBoot(item) {
  const tb = state.test_boot;
  if (!tb.available) {
    showNotice(tb.why, true);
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

// testBootButton is the details panel's button: none where isoshelf is open
// to a network, "Close the test" while this file is under test.
function testBootButton(item) {
  if (state.server || !testBootable(item)) return null;
  if (state.test_boot.running === item.path) {
    return el("button", { type: "button", class: "btn", onclick: stopTestBoot }, "Close the test");
  }
  return el("button", {
    type: "button", class: "btn", disabled: scanning() || !!state.test_boot.running,
    onclick: () => testBoot(item),
  }, "Test boot");
}
