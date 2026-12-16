# Changelog

What changed in each release of isoshelf, newest first.

Version numbers: the middle number rises for new abilities or a new look
(v0.3.0 was the redesign, v0.3.1 Settings, v0.3.2 checking by itself); the
last number rises for improvements to what it already does, like v0.3.3.

## [v0.24.1] - 2026-12-16

### Upkeep
- The library that unpacks `.xz` files is updated (0.5.17 to 0.5.18): a
  decoding bug fixed, and a tighter limit on the memory a file can make it
  use. No security advisory was published for it.
- The built-in image list is the one from this repository on the day of the
  release.

## [v0.24.0] - 2026-12-07

### Test boot: closer to a real PC
- The test computer is bigger: 4 processors, and 4 or 8 GB of memory when
  that much is free (2 GB otherwise).
- It has an empty drive of up to 32 GB, so an installer can be tried. It takes
  real room only as it is written, is thrown away when the test ends, and is
  left out when the disk is too full.
- It is still pretend hardware: it can't show whether an image works with your
  own PC's Wi-Fi, graphics or sound.
- A disk image (`.img`) is now plugged into the test computer as a 16 GB USB
  stick. It was only as big as the file, so Tails refused to start. The image
  is never written to, and what the test writes is thrown away.
- **Connect to the internet** is a box in the Test boot dialog, off every
  time. Ticked, the image can reach the internet, and also the computer
  isoshelf runs on and your home network, so use it only with images you
  trust. On a server, everyone who can sign in can tick it.

## [v0.23.0] - 2026-12-07

### Use the torrent only when a download is slow
- **A third choice in the qBittorrent settings:** *Download directly, use the
  torrent if it's slow*. A download that stays under the speed you pick (25
  Mbit/s to start with) for a full minute is sent to qBittorrent, and the
  direct download stops once qBittorrent has taken it. The downloads list says
  it moved and why. If qBittorrent can't take it, the download carries on.
- It leaves alone a download with under about two minutes left, one held back
  by your own speed limit, automatic updates, older versions and copies from
  another isoshelf. Only images with an official torrent can move.
- It does not know whether the torrent will be faster, and does not move back.

## [v0.22.1] - 2026-12-07

### More images built in
- The list of images that comes with the program now holds 199: the rescue and
  security tools and 22 more editions added since v0.22.0. Copies already
  installed get them from the catalog's own update, without this release. What
  changed in the list: [CATALOG-CHANGES.md](CATALOG-CHANGES.md).
- Nothing else about the program changed.

## [v0.22.0] - 2026-12-07

### Add and update by torrent
- **A choice in the qBittorrent settings:** *Use the torrent when there is
  one*. Adding and updating then send the project's own torrent to
  qBittorrent instead of downloading, and the finished file is copied in and
  checked as before, doing with the old file what you chose. It is off unless
  you turn it on. Images without a torrent, older versions and automatic
  updates still download directly. If qBittorrent can't be reached, isoshelf
  says so rather than downloading some other way.

### Speeds in one unit
- The downloads bar said the speed in MB/s and the limit in Mbit/s. Both are
  now in the same unit: click them to switch between the two, and your
  browser remembers which you chose.

## [v0.21.0] - 2026-12-07

### The test screen is a window you can work around
- **Move, resize and minimize it.** The screen of a test on a server no longer
  takes over the page: drag it by its title bar, size it from its corner, or
  press *Minimize* and keep using isoshelf while the test boots. On a phone it
  fills the screen or shrinks to a bar. *Close* still only hides it, and *Stop
  test* ends it.
- The Test boot confirm is titled *Start test boot*, and a refused qBittorrent
  address is marked in its box.
- The catalog gains **Nobara Desktop**; Nobara's Official, GNOME and KDE
  editions are links now, with a note, because Nobara stopped publishing them.
- **Not tried:** a real finger drag, and a long boot while using the page on a
  NAS.

## [v0.20.2] - 2026-12-07

### Test boot: the keyboard and mouse, and where it writes
- **The mouse works.** The test computer now has a tablet, which says where
  the pointer is; the old plain mouse only said how far it moved, which doesn't
  work for a screen seen from somewhere else.
- **A phone or tablet can use it.** A finger works as the mouse, and a new
  *Keyboard* button brings up the on-screen keyboard and types into the test.
- The screen no longer moves under your finger when you touch it, and the
  dialog fills a phone's screen properly.
- **What a test writes goes in the config folder** (`test-boot` there), not the
  system's temporary folder, so on a NAS it lands on the drive that holds the
  app's config. QEMU removes the file as soon as it has made it: the room comes
  back when the test ends, however it ends, and nothing piles up. A `.iso` is
  read-only and writes nothing; a `.img` can write at most its own size.
- **Tidied to the design rules (Primer).** The test screen has a close button
  (it hides the screen; the test keeps running) and shorter buttons, *Stop
  test* the one that ends it. The qBittorrent form has short labels above
  each box, with *Save* last. Sets say *Save as set*, *Save set* and *Delete
  set*, with a labeled name box. The style guide page shows the new pieces.
- **Not tried:** a graphical live system, where the mouse shows. The keyboard
  was tried in the firmware's menus, and the tap's position checked.

## [v0.20.1] - 2026-12-07

### Test boot as a newer computer (UEFI) works in the container
- **Fixed: "QEMU stopped at once ... could not load PC BIOS"** when starting a
  test with UEFI on a NAS (#134). The container has two kinds of firmware
  file, and isoshelf picked the one that is only half of a pair. It now takes
  the complete one, and attaches a half the right way where that is all there
  is. CI now starts QEMU with the image's own firmware on every change.
- The error shown when QEMU stops no longer starts with its notes about there
  being no KVM: it carries on without it (only slower), so they hid the line
  that mattered.
- **Fixed: qBittorrent 5.2 "didn't accept the username and password"** when
  they were right. That version answers a login, and an added torrent, in a new
  way; isoshelf reads both the old way and the new.
- **qBittorrent needs one folder box, not two.** qBittorrent already says where
  each finished torrent is, so isoshelf only asks where it finds that folder
  itself, and only if the path differs.
- The switch in Settings no longer says QEMU "has to be installed here", which
  read as an error when nothing was wrong.

## [v0.20.0] - 2026-12-08

### Test boot on a NAS or server, shown in your browser
- **Test boot works on a server now.** Where isoshelf runs on a NAS or in a
  container, QEMU starts the image with no window, and its screen appears in a
  dialog in the page, with the keyboard and mouse working in it and a button
  for Ctrl+Alt+Del. *Hide, keep it running* leaves it going; *Close the test*
  stops it and throws away everything it did.
- **Off until you switch it on.** Settings, Other isoshelfs, *Test boot on this
  server*. It starts a virtual computer on the server, using about 2 GB of its
  memory and its processor, and everyone who can sign in can see and type into
  it, so it is the server's owner who says yes. A test stops by itself after
  two hours, and when isoshelf stops.
- **How the screen gets to you.** QEMU offers its screen on a private socket
  that only isoshelf can reach (on Windows, a port on 127.0.0.1); isoshelf
  carries it to the page over a WebSocket that is checked like everything else
  here: signed in, and from this page's own address. Nothing is open to the
  network that wasn't.
- **The container image has QEMU** (and the UEFI firmware on Intel builds). It
  is much bigger for that. Pass `/dev/kvm` in (`--device /dev/kvm`) for a
  fast test; without it the test works but slowly, and on an ARM machine it is
  always emulated, so slowly.
- **The image is built on every change** now, so a missing package fails a pull
  request, not a release.
- **Not tried:** the container image itself (it was built by CI, not run), a real
  bootable image through the browser screen (only QEMU's own start-up screen, with
  Ctrl+Alt+Del and the picture checked), and the Windows port path. The
  viewer shows raw pixels, which is fine on a home network and heavy over a
  slow link.

## [v0.19.0] - 2026-12-08

### Send a project's own torrent to qBittorrent
- **Send to qBittorrent.** In an image's details, for an image whose project
  publishes an official torrent: isoshelf hands the torrent to a qBittorrent
  on another computer through its web page's API, tagged so isoshelf knows it.
  Set it up in Settings, Other isoshelfs, *qBittorrent*: its address, login,
  the tag, and the same folder as each machine sees it.
- **When it finishes,** isoshelf copies the file into the folder through the
  same check as any download: the checksum the project publishes must match,
  and nothing is replaced until it does. It shows in the downloads bar.
  *Copy it in and keep seeding* leaves the torrent in qBittorrent. *Copy it
  in, then remove it from qBittorrent* removes that torrent and its files, but
  only when the project's checksum matched, only for a torrent isoshelf
  tagged, and only if you chose it. Seeding is up to qBittorrent.
- **Only official torrents** from the project's own HTTPS site, never from a
  tracker or an indexing site. A torrent doesn't replace a checksum: where
  the project publishes none, the file is placed as unverified and nothing is
  removed in qBittorrent.
- **Not in the built-in catalog yet.** The catalog field is there
  (`artifact.torrent`), but a copy older than this version refuses a catalog
  that uses it, so the built-in one waits a release or two.
- Password and URL boxes get the same look as the others.
- **Not tried:** the real qBittorrent. It was tested against a stand-in for its
  web API. qBittorrent's login is kept in the settings file in the clear,
  the way the other isoshelf's login is. The downloads bar shows the copy, not
  the torrent's own progress, which Settings lists instead.

## [v0.18.0] - 2026-12-07

### Test boot is easy to find, and no more silent gaps where Update should be
- **A Test boot button on every image's row**, not only at the bottom of its
  details. Before this it was easy to miss.
- **It is never just missing.** On an isoshelf that is open to a network (a NAS
  or server) the button used to be hidden with no word. It is shown now, and
  pressing it says why it can't run there (the test window would open on the
  server, where nobody is watching) and what to do instead: save the image on
  your own computer and start it in QEMU or VirtualBox. Without QEMU installed
  it says so and where to get it.
- **No more gap where Update should be.** An image isoshelf can see but won't
  download now has a *Download page* button on its row, says why in its
  details (the project publishes no checksum on its own site to check a
  download against, or its download has to be done by hand), and a *Can't be
  downloaded here* filter lists them all. isoshelf's rule is unchanged:
  checksums only from the project's own site.
- **Working through them.** The weekly catalog job now tries to make two of
  the check-only images downloadable each week, before adding new ones.
- **The page no longer scrolls behind a menu or panel.** Reaching the end of
  the details panel, a dialog's list, the folder chooser or the downloads
  list used to carry on scrolling the page underneath. Each keeps its scroll
  to itself now, and the page stays put while a dialog is open. Checked from
  the page's styles; the wheel itself was not tried.
- **Not built:** starting the test on a NAS and showing its screen in your
  browser. That is a bigger piece of work, planned for a later release.

## [v0.17.0] - 2026-12-07

### Sets, and zip files
- **Sets.** Settings, This folder, *Keep as set* remembers which images the
  open folder has under a name you choose, and *Fill from* can then fill any
  other folder from it, through the same preview as a drive's list: nothing is
  downloaded until you've seen and ticked it. A set holds only the images'
  names; every file still comes from its project's own site and is checked as
  any download is. Deleting a set touches no image anywhere. A folder-level
  Reset keeps your sets.
- **Make bootable unpacks a `.zip` that holds exactly one image.** Only that
  file is taken out, under its own plain name, so a zip can't write anywhere
  else; a zip with several images, or none, is left alone and says why. `.7z`
  is still not unpacked.
- **Not built:** the catalog's signing keys and the documented-login data,
  which come from each project's own site through the weekly catalog task.
- **Not tried:** unpacking a zip that is several gigabytes; the tests use small
  ones. Fill from a set was checked in the page with a real folder.

## [v0.16.0] - 2026-12-06

### Test boot, schedule options, and checks that only read
- **Test boot.** A button in an image's details starts it in QEMU, a free
  program that pretends to be a computer, so you can see it come up before it
  goes on a USB stick. The window opens on the computer isoshelf runs on. The
  image is attached read-only (a disk image as a throwaway copy), the test has
  2 GB of memory and no network, and closing the window throws everything
  away. It works for `.iso`, `.img` and `.raw` files, optionally the way a
  newer computer starts (UEFI) when QEMU's firmware is found. isoshelf never
  installs QEMU. The button isn't offered when isoshelf is open to a network,
  because the window would open on a screen nobody is looking at.
- **Unlikely to boot.** A file that is empty, or an `.iso` that doesn't start
  like a CD image (a download that stopped early, or an error page saved under
  the image's name), now says so in its details.
- **Save record.** Settings, This folder, saves a spreadsheet of every image:
  version, size, checksum, where it came from and what proved it.
- **`isoshelf recheck FOLDER`.** Reads every image isoshelf has a hash for and
  names any whose content differs while its size and date are the same, the
  mark of a failing stick or a bad copy. It only reads; a file changed on
  purpose is skipped.
- **Update hours.** Settings, Updates, can limit when the automatic update
  starts ("overnight, 1:00 to 6:00"). An update you start yourself is never
  held back.
- **Tell me about updates.** Give isoshelf an address (ntfy.sh, or anything
  that takes a plain-text post) and the scheduled check posts one short
  message when it finds updates, naming the images and never your folder.
  With no address nothing is sent. With an address and automatic updates off,
  the scheduled run only checks and tells; it downloads nothing.
- **Make bootable by itself.** Off unless switched on: after a scan, files
  that only need a new name (FydeOS's `.bin` to `.img` on a Ventoy drive) are
  renamed, with the same content check as the button. It never unpacks.
- **Documented logins.** The catalog can now carry the login a live image
  documents for itself, with the page of the project's own site it was read
  from, shown in the image's details. The built-in catalog doesn't use it
  yet: a copy older than this version refuses a catalog that does.
- **Not built:** Sets, `.zip` and `.7z` unpacking, and the catalog's signing
  keys, which wait on data from the projects themselves.
- **Not tried:** Test boot was run on Linux only. On Windows QEMU is looked
  for in Program Files and uses its own accelerator with a slower fallback; that
  path has not been run. Whether an image really boots is for you to see in
  the window; isoshelf only starts it. After updating, try Test boot on an
  image you know boots.

## [v0.15.3] - 2026-12-03

### Upkeep: smaller source files
- Eleven of the largest source files are split by job into smaller ones
  (page scripts for formatting, drawing, filters and the downloads bar's
  keyboard handling; Go for sign-in sessions, removing, online checks and
  the like). The code was only moved, not changed. The files that write to a
  drive or run the download queue were left as they are.
- The catalog moves on to this week's builds and adds KDE neon (User
  edition), update-check only.

## [v0.15.2] - 2026-11-30

### Upkeep: American spelling
- **Words on the page and in the docs are spelled the American way** ("color",
  "license", "centered", "behavior", "canceled"), including the style guide
  page. Nothing about how isoshelf works changed, and a "Status colors"
  choice saved earlier is kept.
- The license line now reads "isoshelf contributors" instead of a person's
  name.

## [v0.15.1] - 2026-11-23

### Upkeep: three holes from an audit
- **A link in the folder can no longer hand out files from outside it.**
  isoshelf follows links when it scans, so a link named like an image but
  pointing elsewhere was listed, and *Save on this computer* (and sharing with
  another isoshelf) would have served whatever it pointed at. Both now refuse
  a file whose real location is outside the folder. Only someone who can
  already put files in the folder, and sign in, could have used this.
- **The wrong-password lockout works across addresses.** A failed sign-in from
  one address used to wipe the count of every other, so alternating between
  two addresses never reached the lockout, and addresses that had reached it
  were never forgotten. Now each address is forgotten only after an hour of
  quiet.
- **An upload that doesn't say how big it is can't fill the disk.** It is
  cut off at the room there is and refused, leaving nothing behind. The
  browser's own uploads always say, so the page never ran into this.

## [v0.15.0] - 2026-11-13

### A lost drive comes back, and a new one fills itself
- **Save a drive's list.** Settings, This folder, *Save list* writes a small
  file naming every image the folder carries. Keep it anywhere: it's the
  backup, because every image on it is still on its project's own site.
  isoshelf already keeps the same list on this computer for each folder it
  has seen.
- **Fill a folder from a list.** Point isoshelf at an empty, reformatted or
  bigger drive and choose a folder it remembers, or a saved list, then *Fill
  from it*. It shows every image it would download with the total size, lets
  you untick any, checks there's room before starting, and downloads and
  verifies each one as usual. Stars come across too.
- **It says what it can't bring back**: images it only links to (Windows
  among them), ones it only checks, ones it doesn't know, and anything that
  isn't a catalog image, like persistence files or your own files. For a
  byte-for-byte copy of a drive, use your own disk tools.

## [v0.14.0] - 2026-11-13

### OpenPGP signatures
- **isoshelf can now check a project's signature, not just its checksum.** A
  checksum only proves a download matches the checksum file; if somebody
  replaced the checksum file, it proves nothing. Where a project signs its
  checksum file (or the image itself), isoshelf checks the signature against
  the project's key before it believes a single checksum in it.
- **A signature that fails stops everything**, exactly as a checksum mismatch
  does: nothing is downloaded, or a downloaded file is thrown away, and
  nothing is replaced.
- **Keys are pinned.** Each key sits in the catalog with the fingerprints the
  project publishes in its own documentation, and a key that doesn't match
  them is refused when the catalog loads. The key is never fetched from
  beside what it checks.
- **Where it came from** says when a project's signature proved a file.
- **Not in use yet:** the built-in catalog names no project's key in this
  release, because copies of isoshelf before this one would refuse a catalog
  that did. The keys arrive in a catalog update once this version has been
  out for a while; no new release will be needed.
- New library: `github.com/ProtonMail/go-crypto` (accepted for this in
  September), with what it uses: `cloudflare/circl`, `golang.org/x/crypto`
  and `golang.org/x/sys`.

## [v0.13.0] - 2026-11-13

### Make bootable
- **A file Ventoy won't list now has a button that fixes it.** FydeOS is
  published as a `.bin` that Ventoy only boots as `.img`: *Make bootable*
  renames it. Ubuntu Core, Manjaro ARM, pfSense and Batocera are published
  compressed (`.img.xz`, `.iso.gz`, `.img.gz`): *Make bootable* unpacks the
  image beside it.
- **The file has to agree first.** isoshelf reads the start of the file, and
  only renames something to `.img` that really is a disk image, and only
  unpacks something that really is compressed.
- **The original stays until the result is complete.** The image is unpacked
  to one side and only takes its name once every byte has come out with the
  compressor's own check intact. A damaged file stops with nothing changed.
  Then the compressed file is archived, where you can restore it, or kept,
  as you choose. Room is checked before it starts.
- **Unpacking shows in the downloads bar**, with how far it has got, and
  runs beside downloads rather than waiting behind them.
- New library: `github.com/ulikunitz/xz`, for `.xz` (already accepted in the
  design for this; `.gz` needs none).

## [v0.12.0] - 2026-11-13

### Back to the version that worked
- **Install an older version.** When a new release breaks something, open the
  image's details and choose *Choose an older version*: isoshelf asks the
  project which versions it still publishes and installs the one you pick.
  It's downloaded and checked against the project's own checksum like any
  update, and what happens to the newer file follows your Settings as usual.
- **The image is then held there.** Its row says *Held at* the version, it
  isn't counted as an update, Update all and updating by itself leave it
  alone, and the details panel has *Release hold*. Installing the newest by
  hand releases it too.
- **No checksum, no step back.** The newest version can still download without
  a checksum and wait for you to look before it replaces anything. An older
  one can't: if the project no longer publishes a checksum for it, nothing is
  downloaded.

## [v0.11.2] - 2026-11-13

### The last of the design manual: contrast, tooltips, line length
- **Every colour pair the page draws is now measured in all twelve themes**
  (light and dark, the colour-blind sets, high contrast). All 300 meet the
  accessibility standard for small text, and a test keeps them there, so a
  future Primer update can't quietly make something hard to read.
- **Tooltips do what Primer's must:** Escape hides one without moving you, and
  a long one wraps instead of running off a narrow screen.
- **Tooltips come off things you can't click.** Primer keeps them for buttons
  and links, because nobody using a keyboard or a touch screen can reach the
  others. The status pills are explained by "What do the statuses mean?" and
  the details panel, the 32-bit and ARM badges' full names are in the details
  panel, and "popular" is explained on the Popular filter instead.
- **Long hints in Settings stop at about 80 characters a line**, so they're
  easier to read on a wide screen.

## [v0.11.1] - 2026-11-13

### Upkeep: a request can't fill the memory, and two catalog entries answer again
- **A request can no longer be used to fill the computer's memory.** isoshelf
  read whatever it was sent as one piece, however long, the sign-in included,
  so anybody who could reach it on a network could send one enormous request.
  Requests are now cut off at one megabyte, far more than the page ever sends.
  An upload is the exception: an image goes straight to the drive as it
  arrives.
- **FreeBSD and Omarchy answer again** in the catalog. Like every catalog
  change this reaches copies already installed without this release; the
  details are in [CATALOG-CHANGES.md](CATALOG-CHANGES.md).
- **Built with a newer Go**, as every release is: this one picks up the fix for
  a way to crash Go's web server (GO-2026-6859) that the previous release was
  built just before.
- **Out of the repository:** an 11 MB Windows program committed by accident, a
  personal email address, and notes about when and where the maintainer's own
  computer runs things.


### The page now follows GitHub's design manual, all of it
v0.9.0 took Primer's colours and type; this takes the rest, so that someone who
knows Primer would find nothing out of line. The audit that found what was
missing, and the checklist it was made against, are `docs/primer-audit.md` and
`docs/primer-guidelines.md`.
- **Layout like the design you chose.** A 1012 px column, a page header whose
  title is the folder (its parent path, type and room left beside it, Choose
  folder and Refresh on the right), then a tab bar with a count on each tab and
  a heavier underline under the one you are on. The list is a bordered box with a
  header strip (search, Filter, sort) and a row for each image; a status is an
  outlined pill with its words. There is a skip link, and the page has one `h1`.
- **Icons.** GitHub's Octicons, at the sizes they are drawn, in place of text
  symbols. Disclosures carry a chevron.
- **Spacing and size.** Every gap is on Primer's scale, buttons and fields are
  32 px (28 px small), the focus ring is Primer's, and there is one breakpoint
  at 768 px. A test fails if a stray value is added.
- **Feedback.** Messages are Banners: an icon for how serious, a title, an
  error stays and offers Report this, anything else can be dismissed. Empty
  places say what to do and offer one button. A field's error is under the
  field, and a dialog stays open when its action fails.
- **Settings** are real switches and a pick-one list for the speed limit; each
  saves at once and says so aloud. A control that can't be used right now says
  why instead of going dead.
- **Keyboard and screen readers.** The queue can be reordered with the
  keyboard (Space, arrows, Escape), every step announced; the results count is
  announced as you filter; focus stays put when the list redraws; every dialog
  has a title, a close button, and fills the screen on a phone; delete buttons
  are red and the quiet button sits on the left.
- **Wording** follows Primer's content rules: no dots or ellipses on buttons,
  specific confirm titles, errors that say how to put it right, labels of three
  words or fewer, and times that read "2 hours ago".
- **Motion and contrast.** Transitions only run when the system allows motion,
  and Windows' forced-colours mode is handled.

### Under the hood
- `images.js` is split into `imagerow.js`, `logotile.js` and `menus.js`;
  `icons.js`, `jumpnav.js` and `blankslate.js` are new. The old table, the
  column sorting (use the Sort menu) and an unused links menu are gone.

## [v0.10.1] - 2026-11-03

### Fixed
- **The end of the page clears the downloads bar** however many downloads have a
  row. It was a fixed gap sized for one download, so with two or three running
  (new in v0.10.0), especially on a phone, the last cards sat behind the bar.
  The page now measures the bar.
- The style guide shows the per-download rows and the speed-limit field, as the
  design system asks of every new component.

### Under the hood
- `downloads.js` (over 600 lines) and `settinglist.js` are split by
  responsibility into `dockitems.js`, `dockprogress.js`, `notices.js` and
  `updatesettings.js`. Nothing looks different.

### Catalog
- AnduinOS downloads, and the Ubuntu, Windows, NiceHash OS and AtlasOS entries
  show the plain disc. PikaOS KDE is check-only again, because its server now
  refuses the checksum file to GitHub's check runners (details in
  CATALOG-CHANGES.md).

## [v0.10.0] - 2026-11-03

### Several downloads at once, and a speed limit
- **Two images download together** when they come from different servers,
  instead of one after the other. Never two from the same server: a project's
  site sees one connection from you, however long the queue is, and a waiting
  image whose server is busy lets the next one go first. Stopping one leaves
  the other going. ([#4](https://github.com/ZachCurry13/isoshelf/issues/4))
- **Download speed limit** (Settings → Updates, in megabits a second; empty
  means none). It paces every download, shared between them, and takes effect
  at once, even for downloads already running. With a limit set, a third image
  starts only while the ones going use under 70% of it, up to three at a time,
  so a slow server doesn't leave your connection idle. Copying from another
  isoshelf on your network is not limited.
- **The downloads bar shows a row for each**, with its own name, progress, speed
  and Stop. With one download it looks as it did.

### Logos by each project's own rules
- **25 projects' logos are now a plain disc.** isoshelf is free and open, but
  that doesn't make a project's logo free to use: of the 28 whose logo it
  showed, only Debian, Arch Linux and NixOS publish terms that clearly allow
  a program like this to show it. Kali, TrueNAS, Raspberry Pi and Rocky say
  outright that it needs permission; CentOS, pfSense, FreeBSD, Proxmox and
  AlmaLinux forbid changing the logo, and isoshelf draws it in one colour;
  the rest have no policy to point to. The disc is ordinary and drawn by
  isoshelf. Their logo files are out of the program. (Catalog revision
  2026110302; the same list is in `docs/catalog-sources.md`.)

## [v0.9.3] - 2026-11-03

### Security
For anyone who reaches isoshelf from the internet, through a tunnel or a proxy.
Three things, found by trying to get in as a stranger; none was a way past an
existing login, and every route was checked and still refuses without one.
- **A stranger can no longer choose the first password.** On a server with no
  login set yet, the setup form was shown to whoever reached the address first,
  so after a fresh install, or a config folder that went missing, the first
  visitor would have become the owner. The form is now for whoever has the link
  in the log; anybody else gets a refusal that says where the link is. Setting
  `ISOSHELF_USERNAME` and `ISOSHELF_PASSWORD` still means there is never a time
  without a login.
- **The cookies are marked Secure when the visitor is on https**, as they are
  behind a tunnel, so a browser that is ever sent to the `http://` address of the
  same name doesn't give its 30-day session away in the clear.
- **A stranger's wrong passwords no longer make you wait too**, if you tell
  isoshelf it sits behind a proxy it can trust: set `ISOSHELF_TRUST_PROXY=true`
  and each visitor is told apart by the address the proxy reports
  (`CF-Connecting-IP` for Cloudflare). It is off by default, because where nothing
  is in front, those headers are whatever the visitor writes. Without it, as
  before, every visitor behind a tunnel looks like the tunnel.

### Added
- Tests that send **every route** the server has, with every method and no
  login, and expect a refusal from each; and that forged, altered and expired
  sessions are refused. A route added outside the guard now fails the build.
- A section in docs/docker.md on reaching isoshelf through a tunnel.

## [v0.9.2] - 2026-11-03

### Fixed
- **An image the project's page doesn't list can still be downloaded when its
  checksum names no file.** AnduinOS publishes a bare `SHA256: <hash>` and its
  page links that file but not the image; when the file name follows from the
  version alone (and only then), isoshelf now takes it from the catalog's
  pattern. A checksum file that names other files but not this one is still
  refused, as before. This is what lets the catalog offer AnduinOS to
  download, once copies have this.
- **A logo with no colour of its own was drawn white**, which is invisible on a
  card in the light theme. It is drawn in the muted text colour now. Nothing
  uses one yet; the plain disc for Ubuntu, Windows, NiceHash OS and AtlasOS will.

## [v0.9.1] - 2026-11-03

### Added
- **Status colours, in Settings under Look**: colours chosen to stay apart for the
  common kinds of colour blindness, from Primer's own colour-blind themes. *Red-green*
  turns the greens into blue and the reds into orange (and the green button blue);
  *blue-yellow* is the other set. They work with light, dark and Higher contrast.
  Before this, a status was told apart from the next mostly by green and red.

## [v0.9.0] - 2026-11-03

### Changed
- **A new look, from Primer** (GitHub's design system). The page now uses Primer's
  colours, type sizes, corners and component rules: a dark header, tabs along a
  rule under it, sentence-case table headings, green for the button that does
  the thing and blue for links, one scale of three text sizes instead of a
  dozen. The layout and what the page does are unchanged.
- **Higher contrast uses Primer's high-contrast themes**, light and dark, instead
  of a block of overrides; it still fills every status in with colour rather
  than a dot.

### Added
- **A style guide**, at `/static/styleguide.html` on a running isoshelf: every
  colour and component, in every theme, from the real stylesheets.
- **docs/design-system.md**: how the look is built and how to change it.

### For people who change it
- The look is now in one place. `app.css` is twenty stylesheets under
  `static/css`, one per part of the page; `tokens.css` is isoshelf's names for the
  colours, shapes and sizes, defined from Primer's tokens in `primer.css`
  (generated by `go run ./internal/web/primer/fetch`). A different design is a
  different `tokens.css`. Tests fail if a rule uses a colour of its own or a
  name nothing defines.

## [v0.8.13] - 2026-11-03

### Changed
- **History is a timeline.** It lists what arrived in the folder (downloaded,
  copied from your server, added from a computer), what an update changed
  (one line, "Updated 7.12 → 7.13", rather than a download and a separate
  removal) and what left it (archived, deleted, replaced, gone), newest first,
  with dates and sizes. The last 30 days by default, or 90 days, or
  everything. Folded, it says how much: "last 30 days: 4 updated, 2 added, 1
  removed". Images that left still offer *Download again*.
- **The Usage section is gone**, and so is its link in the top bar. The
  week-by-week table wasn't much use; the facts about where isoshelf runs
  (the system, how it was started, how long it has been running, the image
  list revision) are now under the version in *Settings → isoshelf itself*.

### Fixed
- When an update replaced a file of the same name, the note about the old
  file was empty: no version, no size, no date it arrived. It keeps them now,
  and the new file records which version it replaced.

## [v0.8.12] - 2026-10-26

### Fixed
- **Updating by itself no longer tries images it can only check** (#78).
  Tails, Clonezilla alternative, MX Linux and the other update-check-only
  images have an update isoshelf can say is out, but no checksum it could
  prove a download with. Automatic updates queued them anyway, and each one
  failed with "this image has no download source yet". *Update all* on the
  page always skipped them; now both do.

### Security
- **Every release takes the newest Go patch by itself.** isoshelf names only
  Go's 1.27 line now, so a Go security fix reaches the next release without
  anybody remembering to raise a number.
- **A weekly audit** checks the code and the newest released program for
  known security holes, and newer versions of what isoshelf uses, and keeps
  one issue labeled `audit` up to date, closing it when all is clear.
- The GitHub Actions steps and the container's Alpine base are brought up to
  date (Alpine 3.21 to 3.24).

## [v0.8.11] - 2026-10-26

### Security
- **Built with Go 1.27.3.** v0.8.10 was built with Go 1.27.1, which has 13
  known security holes that isoshelf's code can reach: in how it serves and
  fetches over HTTP/2, and in the template behind the sign-in page. Go 1.27.3
  fixes all of them. Update if isoshelf answers on a network.
- CI now checks every change, and every Monday, against Go's list of known
  security holes, and GitHub proposes updates to what isoshelf is built with
  as pull requests.

### Added
- **A Download button on each image** (#84, by @paulbmueller): saves the
  file onto the computer you are using, the way to get an image off a NAS
  without fetching it from the project again. Off unless *Settings â Images
  â Allow downloads* is on, and off means the server refuses too, not just
  that the button is hidden. Only files isoshelf lists can be downloaded.

### Fixed
- The download read the folder's records without waiting for a scan that was
  rewriting them, which could stop isoshelf; it waits now. The setting says
  what turning it on means on a network.

## [v0.8.10] - 2026-10-05

### Changed
- **An MD5 or SHA-1 checksum is treated as weak.** A download that matches
  one is still checked, so a damaged file is thrown away, but it is never
  called verified and it never replaces or removes the file you already
  have. Those checksums catch damage, not deliberate changes. isoshelf's
  design always said this; until now the program didn't act on it.

### Added
- **Checksum files that don't name the file** - "SHA256: <hash>", or the
  hash alone - can be read. AnduinOS publishes its checksums this way.

The list of images makes PikaOS, BigLinux and AnduinOS downloadable in a
later update, once copies older than this one no longer matter: they would
treat an MD5 as proof, or fail to read AnduinOS's checksum.

## [v0.8.9] - 2026-10-05

### Added
- **The list of images can name a checksum file after part of the image's
  own name.** Fedora names its checksum after the build (`44-1.7`), which
  nothing else reports, so its entries have had to be moved to each new
  release by hand ([#6](https://github.com/ZachCurry13/isoshelf/issues/6)).
  With this, a later update to the list lets them follow the newest Fedora
  by themselves. Copies of isoshelf older than this one would refuse a list
  that used it, so the list waits a little before it does.
- **A plain disc**, for images whose project's logo can't be shown here.
  The list of images starts using it in a later update; until then those
  images show their initials, as they have since the list stopped naming
  their logos.

### Removed
- The Ubuntu, Windows, Windows 11, AtlasOS and NiceHash logos no longer ship
  inside isoshelf. The list of images stopped naming them on 2026-09-29.

## [v0.8.8] - 2026-09-29

### Changed
- **Settings in six groups**, with a link to each along the top: This
  folder, Updates, Sign-in and other isoshelfs, The list of images, How it
  looks, and isoshelf itself. On a server the folder used to be listed
  twice; it is listed once now.
- **The Archive folds** like History, its heading saying how many files
  and how much space they take. Empty archive is inside, so emptying it is
  always a second step.
- **Usage and Tools are in the top bar**, and every link there opens the
  part of the page it jumps to if that part is folded.

### Added
- **What's new**, beside the version in Settings: that version's release
  notes. When a newer isoshelf is out, its notice links to what that one
  changed too.
- The list of images can mark an image as recognized but not offered in Add
  images. AtlasOS will be the first, in a later update to the list: copies
  of isoshelf older than this one would refuse a list using it.

## [v0.8.7] - 2026-09-29

This release also carries everything in v0.8.6, which was never published
on its own: a **Usage** section, folded low on the page, showing the last 8
weeks of your folder (what arrived, what left, how often it was read) and
everything about this isoshelf in one place. The v0.8.6 section of
CHANGELOG.md has the details.

### Fixed
- **isoshelf could crash if the page refreshed while a scan was working out
  checksums.** A scan showed the page what it had found before its slow
  part, then went on filling in the same records the page was reading, with
  nothing to keep the two apart. Usually nothing happened; now and then Go
  stopped the program with "concurrent map iteration and map write". The
  page now gets its own copy, and the scan's finished result replaces it
  when the scan ends.

## [v0.8.6] - 2026-09-29

### Added
- **Usage**, a folded section low on the page. It shows the last 8 weeks of
  the folder: what arrived (downloaded, copied from your server, or added by
  you) and how much, what left (replaced, archived, deleted), and how often
  the folder was read, with a bar for each week's downloads. Below that,
  everything about this isoshelf in one place: its version, the system it
  runs on and how, how long it has been running, the folder, its images and
  free space, the archive, the last scan and check, the catalog, what it
  does by itself, sharing, and where its records and its own files are.
  It is worked out from records isoshelf already kept, so a folder you have
  used for a while has weeks to show the first time you open it. Files that
  were already in the folder rather than brought by isoshelf aren't counted
  as arriving.

### Changed
- An image that leaves the folder now keeps how it arrived, so its download
  still counts in the week it happened after an update replaces it.

## [v0.8.5] - 2026-09-24

### Added
- **`isoshelf update` on the command line**
  ([#1](https://github.com/ZachCurry13/isoshelf/issues/1)), for a terminal or
  a scheduled job. It checks the folder, then downloads every update
  isoshelf can, verified exactly as the page does. Say what happens to each
  old file with `--keep`, `--move-aside` (to the archive) or `--delete` -
  there is no default. `--only ID` updates just those images, `--dry-run`
  says what it would download and changes nothing, and a pinned file is kept
  whatever the flag says. Updates you dismissed on the page are skipped
  unless you name them with `--only`.

## [v0.8.4] - 2026-09-24

### Added
- **Duplicate copies** ([#57](https://github.com/ZachCurry13/isoshelf/issues/57)).
  When the same image and version are in the folder twice, the line above
  the list counts them, and clicking the count shows them, each saying which
  file it matches. **Make sure** reads them and compares, only when you press
  it; **Remove this copyâ¦** removes one the usual way, archive first.
- **A word about sharing**, beside the sharing switch and in the README:
  the licenses of the images you share are yours to mind, as with any file
  share.

### Fixed
- The container guide named the sharing switch *Let other isoshelfs copy
  from this one*; it is *Share this folder with other isoshelfs*.

## [v0.8.3] - 2026-09-24

### Added
- **Where to find it**, for images you download yourself
  ([#58](https://github.com/ZachCurry13/isoshelf/issues/58)): the list of
  images can now say where the file is on a project's download page - "The
  32-bit ISO is MX-23.6_386.iso, in the Xfce folder" - and the image's
  details show it right above the Download page link.

The first notes arrive in a later update to the list of images, not in this
release: copies of isoshelf older than this one refuse a list with a field
they don't know, so the list starts using it once they have had time to
update.

## [v0.8.2] - 2026-09-24

### Added
- **Dismiss an update** ([#56](https://github.com/ZachCurry13/isoshelf/issues/56))
  for 7, 30 or 90 days, or for good, from the image's details. It stays in
  the list, greyed, saying until when, and sorts with the ones that are up
  to date. It isn't counted as an update, and Update all and updating by
  itself leave it alone. The date holds even if a newer version comes out
  meanwhile. Settings lists everything you've dismissed, with Undo on each
  and Undo all.

## [v0.8.1] - 2026-09-24

### Added
- **Copy any image from your server** ([#62](https://github.com/ZachCurry13/isoshelf/issues/62),
  part two). With **Copy from another isoshelf first** set up, *Add images*
  marks each image your server has with *On your server*, and its button
  copies it from there. Files the catalog doesn't know are in a folded *Also
  on your server* list at the bottom, with *Copy* too.
- A copy is checked against your server's copy on the way in, and its
  details say so: where it came from, what your server knew about its own
  copy, and - once a check has compared it - whether it matches the
  checksum the project publishes. It is never called checked just for
  having come from your server, and it never replaces a file that's
  already here.

### Fixed
- The README said automatic updates follow each image's own answer about
  its old copy, which stopped being true in v0.7.0.

## [v0.8.0] - 2026-09-24

### Added
- **Where each file came from** ([#62](https://github.com/ZachCurry13/isoshelf/issues/62),
  part one). Each image's details panel now says how its file arrived -
  downloaded from the project's site, copied from your server, added from
  this page, or found in the folder - and whether it matches the checksum
  the project publishes, with where that checksum came from and when it was
  checked. isoshelf records this for every download from now on.
- **Check it**, for a file nobody has checked yet: isoshelf reads it and
  compares it with the checksum the project publishes, and says what it
  found. Only when you ask, because reading a big image off a slow drive
  takes minutes. Where there's nothing to compare against - the project
  publishes no checksum, or only one for its newest release - the panel
  says so instead of offering the button.

A file is only ever called checked when its hash matched a published
checksum. Nothing else marks it: not a copy from another isoshelf, not its
name, not a guess.

## [v0.7.1] - 2026-09-24

### Added
- **Missing images come back in one click** ([#55](https://github.com/ZachCurry13/isoshelf/issues/55)).
  An image you usually keep here that has gone missing now carries the one
  button that gets it back: **Restore** when its file is still in the
  archive, which is instant, **Download again** when isoshelf can download
  it, checked like any other download, or **Download page** when it can't.
  Click the missing count and **Download allâ¦** fetches every one isoshelf
  can, from the same checklist as Update all.
- **Stop expecting it**, in a missing image's details, for one you removed
  on purpose. It leaves the missing list straight away, and its star with
  it, and counts as usual again once it is back in the folder.

### Fixed
- **Unstarring a missing image** took it off the list only at the next scan.
  It goes at once now.

## [v0.7.0] - 2026-09-24

The simpler shelf: fewer choices to make, and less on the page before your
images start.

### Changed
- **Pin a file to keep it, in place of a choice for every image.** What an
  update does with the old file - replace it, move it to the archive, or
  keep both - is now one answer in Settings. To keep one exact file whatever
  updates come, open it and tick **Pin this file**: the new version downloads
  beside it, nothing tidies it away, and it's left out of the older
  versions. A pinned row shows a small pin. Removing a pinned file still
  works, and says it's pinned first.
- **Your earlier answers carry over.** The first time a folder is opened, an
  image you'd set to keep both copies has its files pinned, and any other
  answer of its own gives way to the one in Settings. The page says once how
  many changed.
- **One line says what wants doing**, instead of a row of cards:
  "41 updates Â· 13 older Â· 3 unrecognized Â· Archive 20.9 GB", each count
  showing exactly those images when clicked, and **Update all** at the end.
  Filtering to older versions offers **Review and clear**.
- **The 64-bit badge is gone from ordinary rows.** Nearly every row said it,
  which hid the few where it matters; 32-bit, ARM and Multi still show.
- **On a server, the folder card is one line** - when it last checked, how
  much the images use, how much room is left - and Refresh. The folder, its
  type and **Choose folderâ¦** are in Settings, under **This folder**. A
  desktop or portable isoshelf keeps the whole card.

### Added
- **In a container, isoshelf asks once** whether to update the images by
  itself: every day, every week, or only when you press Update. It stays off
  until you answer. Saying yes starts the first run straight away, so the
  question says beforehand how many updates that is, about how much it
  downloads, and what happens to each old file.

### Fixed
- **Clicking a count opened the Filter menu** as well as filtering the list
  (the cards' *Show them* did the same), and the list it jumped to landed
  under the tabs at the top.
- **"About â¦ to download" added up the files already there**, not the
  downloads. It now uses the size the catalog gives for each image.

## [v0.6.1] - 2026-09-24

### Added
- **Adding a file shows its speed and time left**, the way downloads do:
  "1.2 GB of 4.0 GB Â· 30% Â· 85 MB/s Â· about 1 min left".
- **A one-line install for Linux**, in the README under *Getting it*. It
  downloads the newest release for your machine (x86-64 or ARM), checks it
  against the release's checksums, and puts it in `~/.local/bin` without
  `sudo`. A weekly check runs it for real on both kinds of machine.
- **A new logo**: a disc on a shelf. The three stacked bars looked like a
  menu button.

### Changed
- **Gentler with the projects' servers.** When a server says how long to
  wait before asking again, isoshelf now waits that long for every server,
  not only GitHub. When it asks for more than a minute, isoshelf stops and
  says the server is busy, rather than trying again anyway; the next check
  asks again. Without a wait from the server, retries are spread a little at
  random, and each isoshelf adds its own offset of up to an hour to the
  automatic-update schedule, so copies that started together drift apart.
- **Sharing is offered only on a server.** A desktop or portable isoshelf
  answers its own computer alone, so no other isoshelf could ever reach it,
  and the switch did nothing - except, left on, make every scan hash every
  image. *Copy from another isoshelf first* stays everywhere.

### Fixed
- **Settings said "Kept on this computer" when running from a Ventoy
  drive.** It now says the drive, the server or this computer, whichever is
  true.

## [v0.6.0] - 2026-09-23

### Added
- **isoshelf updates itself.** When a new version is out, the top bar has
  **Update now** beside the notice. Pressing it downloads the new version,
  checks that it carries this project's signature, waits for any image
  downloads to finish, puts it in place and restarts into it - on the same
  address, so the page you have open reconnects by itself and stays signed
  in. Nothing is downloaded until you press the button.
  - **Only a signed release is installed.** Each release's `SHA256SUMS` is
    now signed, and isoshelf carries the key to check it. An update that
    isn't signed, or doesn't match, is refused, and the top bar says why.
  - **Nothing is lost if the new version won't start.** The old program is
    set aside, not deleted, until the new one is running; if the new one
    can't come up, the old one is put back and started again, and says what
    happened.
  - **The portable folder is updated as a whole** - the Windows program and
    both Linux ones - so a stick you move between computers never carries
    two versions.
  - **A single download takes the plain name** on its first update:
    `isoshelf-v0.6.0-windows-amd64.exe` becomes `isoshelf-windows-amd64.exe`,
    so the name never says one version while running another. A shortcut to
    the old name needs pointing at the new one, once.
  - **Not in a container.** A container is updated by pulling the new image;
    the page says so instead of offering the button.
  - **Where it can't, it says why** - a development build, a folder it can't
    write to - under "Tell me about new isoshelf versions" in Settings.
  - This version is the first that can do it. Copies older than v0.6.0 have
    to be updated by hand one last time.

## [v0.5.3] - 2026-09-23

### Changed
- **Moving a folder's records asks first, and says what happened.** Changing
  "Where this folder's records are kept" used to move them the moment the list
  changed, and say nothing afterwards. Now it names both files and what stays
  behind (your images, the archive and part-finished downloads) before
  anything moves, and Cancel puts the list back. Afterwards the note under the
  setting says what it did.
  - The case that used to happen in silence is said out loud: when isoshelf
    already has records for the folder where these are going, it asks whether
    to use those, with when each set was last saved, and says afterwards that
    the others were left where they are.
- **The Filter menu has Clear all and Done** at the bottom, and its list
  scrolls above them, so on a short screen it's plain there is more.
- **The name column takes a third of the table** instead of most of it.

### Fixed
- **A single filter showed "null" beside its chip.** Found by the maintainer
  on a phone.
- **"Show them" on the updates card showed the wrong images.** When the only
  updates were ones to download yourself, it listed every "Download manually"
  image - which didn't include the one with the update. The card now says
  "1 update to download yourself" and shows exactly those. Every card's "Show
  them" clears any other filter first, so it never shows fewer than it
  counted.
- **A file that won't boot was promised a fix that doesn't exist.** Its note
  said "Make bootable can fix this (rename:.img)"; there is no such button
  yet. It now says what to do: "Rename it to end in .img and it will boot."
- **A short file name left a gap before its size**, and on a computer the
  line under each name ended in a stray "Â·".
- **A long path in Settings pushed the panel sideways.**
- **The list of remembered folders could be one scan behind** right after a
  scan finished. The same race made one test fail about one run in 300 on
  Windows.

## [v0.5.2] - 2026-09-23

### Added
- **The other tools worth having, named on the page and in the README.** One
  that boots many images from one stick, and three that write a single image
  to a stick or a card. Plain text and a link each, no logos, no versions and
  no downloads: the moment isoshelf tracks a tool's version it owns that
  tool's release notes forever. On the page it is a folded section low down,
  so it costs nothing until it is opened.
  - Written twice, which this repository normally refuses to do - so a test
    in `internal/docs` checks the two lists name the same tools at the same
    addresses, and that neither has grown a version or a download.

## [v0.5.1] - 2026-09-23

### Fixed
- **Being asked to log in again after every restart, with no reason given.**
  Logins are signed with a key kept in isoshelf's own folder, and a key
  isoshelf can't read or write lives only in memory - so every restart throws
  every session away. On a NAS that is every app update and every reboot.
  - The commonest cause is a `session-key` left behind by a run under a
    different user, which happens when an app's user changes between
    versions. The password itself still saves, so the symptom is only that
    you are signed out constantly.
  - isoshelf knew and never said: the write error was discarded, the caller
    discarded it again, and the only hint was a line on stderr that nobody
    reads on a NAS. The page now says it, names the file, and says what to
    put right. Sessions still last 30 days when the key is where it should
    be.

## [v0.5.0] - 2026-09-23

### Changed
- **The page, redone.** The brief was "restrained palette, technical density -
  not warm, not airy", and explicitly not a copy of anyone else's design. What
  changed:
  - **A status is a coloured mark beside plain words, not a filled chip.** Ten
    filled chips in one column competed with each other and with the names
    beside them, and none of them won. *Checksum mismatch* and *Update
    available* keep their tint, because those two should interrupt you.
  - **Denser rows.** Eight images visible where seven fitted before, at the
    same window height, and it keeps scaling on a taller screen.
  - **Flat surfaces.** No drop shadows, 6px corners, one hairline border.
    Depth comes from the step between the page and its cards, which is the
    only kind of depth a dark page can actually show.
  - **A table that reads as a table**: uppercase micro-labels on a tinted
    strip, hairline rules between rows, a highlight on the row under the
    pointer, and versions in a monospace face so the digits line up.
  - **One accent, neutral greys.** The accent is isoshelf's own blue - the one
    in its logo since v0.3.0 - one step calmer, and the logo's two paler blues
    are now that same colour thinned, so the mark follows the palette.

### Fixed
- **A 32-bit image no longer says "x86".** The badge on each row showed the
  catalog's own word for the architecture, and "x86" reads to most people as
  the ordinary kind, which is to say 64-bit. The badge now says the bit width
  - *32-bit*, *64-bit*, *ARM64*, *ARM32* - with the full name in its tooltip.
  The catalog was never wrong about this: all ten of its 32-bit entries say
  so in their names. The badge was.
- **Larger text no longer cuts off the sort control.** Its width was capped at
  190 pixels, which is a cap that setting cannot reach, so "Needs attention
  first" was clipped for exactly the people who had asked for bigger words. It
  is measured in em now.

### Kept
- **Higher contrast puts every filled chip back**, because that setting is for
  people who need the difference to shout, and a dot is the wrong answer for
  them. Larger text, less movement and the phone's card layout are all
  unchanged, and a test now fails if a later restyle quietly costs either of
  the first two.

## [v0.4.16] - 2026-09-23

### Added
- **The archive can empty itself after 7, 30 or 90 days.** Settings â
  *Updates and old files* â **Empty the archive by itself**. Off unless you
  choose a number, and it stays off through an upgrade: the archive is how
  every removal and every replaced file is undone, so a timer that started
  deleting on its own would break the rule isoshelf rests on - nothing is
  deleted unless you chose it.
  - **Each file is judged by its own age**, counted from when it was
    archived. A sweep that clears something from three months ago leaves this
    morning's alone.
  - **It says what it will take before it takes it.** With a number chosen,
    Settings reads "2 files in the archive have waited longer than 30 days
    and will be deleted, freeing 4.1 GB. Restore anything you want to keep
    first." Afterwards it says what went, because it happened while nobody
    was watching.
  - **A file isoshelf has no archive record for is never touched**, however
    long it has sat there. Without a record there is no date to judge it by,
    and something in `.isoshelf/removed` that isoshelf didn't put there is
    not isoshelf's to delete on a timer.

## [v0.4.15] - 2026-09-23

### Fixed
- **Messages shown while a dialog was open were drawn behind it.** Reported
  as "I clicked *That's it* and nothing happened" while identifying a file,
  and that is exactly what it looked like: a dialog opened with `showModal()`
  is drawn in the browser's top layer, above the whole page, so a message
  written into the page underneath could not be seen at all. Every refusal
  raised from inside the identify dialog, the checklist, the folder chooser
  or any question isoshelf asks was invisible - including "a scan is running,
  try again in a moment", which on a NAS that checks by itself is the one you
  would hit most. Such messages now appear inside the dialog as well, and go
  away when it closes.
- **Confirming what a file already is said it had changed.** Pressing a guess
  for the image isoshelf had already settled on answered "X is now treated as
  Y" and started a fresh online check that could only give the same answer,
  which is its own kind of nothing happening. It now says it was already that
  and asks nobody anything.

## [v0.4.14] - 2026-09-23

### Added
- **Downloads say where they are coming from.** While one runs, the bar now
  reads "... from your isoshelf server" or "... from the internet", and the
  finished list says "Added from your isoshelf server". Copying an image from
  another isoshelf on your network instead of fetching it again over the wire
  arrived in v0.4.9, and until now it was invisible while it happened: the
  same "Downloading 40%" whether the bytes were crossing the room or an
  ocean. It is also how you find out that a peer you set up is never actually
  being used, which short of watching a router was not findable at all.
- **An Added column in the list**, sortable like the others: when a file
  arrived in the folder, or when an update last replaced it. The date was
  already under each name; it could not be sorted by from there. On a phone,
  where the list is cards rather than a table, it stays under the name.
  - It reads "-" for files that were in the folder before isoshelf first
    scanned it, and on Linux for files nothing else recorded a date for.
    Saying nothing is better than guessing at a date, and the first scan of a
    folder deliberately records no arrival time: every file is new to
    isoshelf then, which says nothing about when it arrived.
## [v0.4.13] - 2026-09-22

### Changed
- **The words on the page.** A pass over every label, status, button and hint
  the page shows, for the ordinary word rather than a homemade one. Statuses
  now read *Update available*, *End of life*, *Download manually*,
  *Unrecognized*, *Checksum mismatch*, *Check failed* and *Won't boot from
  here*; each still explains itself when you hover over it, and the key under
  the list is unchanged. In Settings, *Check for updates by itself* is now
  *Check for updates automatically*, *Update the images by itself* is *Update
  images automatically*, *Who can get in* is *Sign-in*, and *This isoshelf*
  is *Version*.
- "Room" is called space everywhere, a failed download says *Failed* rather
  than *Didn't work*, and verifying a download is called verifying rather
  than checking, which is what the update check is called.

### Added
- **The browser tab says which isoshelf it is.** Anything reachable from
  another machine - a NAS, a container - is now "isoshelf server" in the tab
  and on its sign-in page. Somebody running one on their desktop and one on
  their NAS had two tabs called the same thing, and the one that can change a
  whole household's drive is the one worth being able to pick out.

### Fixed
- **The Roadmap in the README was eleven releases out of date.** It still
  listed server mode as "later" and where each folder's records live as
  "next", both of which shipped in v0.4.0 and v0.4.2. It now says what is
  actually next. A test counts the catalog for it, since "86 so far" is
  exactly the sort of number nobody re-reads.
- **The "By hand only" button could not be pressed.** When every update had
  to be done by hand, the updates card showed a greyed-out button reading
  *By hand only* - a label pretending to be a button. It is now a *Show them*
  button that filters the list down to those images, which is what anyone
  pressing it wanted.

## [v0.4.12] - 2026-09-22

### Fixed
- **Sign out works.** It answered `{"error": "request refused"}` and left you
  signed in. Signing out was a plain form posted to the login address, and
  isoshelf sends a header that makes browsers report the sender of a plain
  form as "null" - so isoshelf's own check for "did this come from me?"
  refused every sign-out there has ever been. It goes through the same door
  as every other button now.
  - The login form itself was never affected: it has its own way round that,
    because it has to work before you're signed in.

## [v0.4.11] - 2026-09-22

### Fixed
- **Updates work again.** v0.4.10 marked every release below 1.0 as a
  pre-release. Every isoshelf already installed asks GitHub for its *latest
  release*, and GitHub leaves pre-releases out of that - so once the newest
  release was marked, that question kept returning the last unmarked one and
  no isoshelf was ever told a new version existed. The fix for it shipped in
  the very release nobody could be told about.
  - Only a tag with a suffix - `v1.0.0-rc1` - is a pre-release now. Before
    1.0 the newest release **is** the release, and it has to be findable by
    the thing every installed copy asks.
  - What being before 1.0 means is said in the README and in the release
    notes instead, where it reaches people and breaks nothing.
  - Sorry. That one was avoidable: the trap was spotted for new code and
    missed entirely for the copies already out there.

## [v0.4.10] - 2026-09-22

### Changed
- **Every release below 1.0 is now marked a pre-release**, which is what it
  is. GitHub shows the badge and stops calling it the latest release. 1.0
  will be the point at which isoshelf does what it says and won't change
  under you; until then, saying so plainly is more use than a version number
  that implies otherwise.
- **isoshelf reads the list of releases rather than "the latest"**, because
  GitHub's idea of the latest release leaves pre-releases out entirely -
  which would have meant marking them quietly stopped anybody being told a
  new isoshelf exists. A pre-release is only offered to somebody already
  running one, which below 1.0 is everybody.

## [v0.4.9] - 2026-09-22

### Added
- **Copy an image from another isoshelf on your network instead of the
  internet.** If the isoshelf on your NAS already holds the file, the one on
  your laptop takes it from there - a minute over your own network instead of
  an hour over the wire. **Settings â Copy from another isoshelf first**: give
  it the address and the login for it.
  - **Nothing about verification changes, which is what makes it safe to
    prefer.** The checksum still comes from the project's own HTTPS site,
    never from the machine sending the bytes, and the bytes are still checked
    against it before anything is placed. A copy that turns out to be wrong -
    stale, damaged, or served by something pretending to be an isoshelf -
    costs one fall back to the real source and nothing else.
  - Anything the other isoshelf doesn't have comes from the internet as
    before. A peer that is switched off, asleep or unreachable doesn't stop a
    download; the page says so and it goes the long way round.
- **Let other isoshelfs copy from this one** - the other half, for the machine
  that has the images. Off unless you turn it on: sharing hands whole images
  to anyone who can sign in, which is a different thing from letting them
  manage the folder. With it on, scans hash every image rather than only those
  whose filename never changes, because a hash is how another isoshelf asks
  for one particular file rather than a name.
- **It remembers which drives it has served**, and what each one took. Worth
  having on its own, and it is most of what rebuilding a lost drive will need.

### Fixed
- **A download whose bytes don't match now tries the next place** rather than
  giving up. Every place is still checked just as hard, and bytes that match
  nothing anywhere still fail loudly - but a bad copy on one mirror no longer
  costs you the download.

## [v0.4.8] - 2026-09-22

### Fixed
- **Settings now says when something saves.** Every answer in there saves
  itself the moment you change it, which is the right behaviour and looks
  exactly like nothing happening. A green **Saved** now appears beside the
  setting you changed - beside that one, not somewhere general, because
  "saved" only reassures if you can tell what was - and clears itself after a
  few seconds.

### Changed
- **Settings reads shorter.** Each one now says what it does in a sentence or
  two. The warnings and small print haven't gone; they've moved to the line
  under the control, where they're read at the moment they matter instead of
  standing between you and the switch. The longest hint was 463 characters;
  none is now over 210, and a test keeps it that way.

## [v0.4.7] - 2026-09-22

### Changed
- **The link's secret stops working once you set a password.** A login now
  replaces it rather than sitting beside it: two ways in is two ways in, and
  the weaker of the two was the one printed in a log. Before anyone has set a
  password the link still works, because otherwise a new install couldn't be
  opened at all; after that it is nothing, and isoshelf stops printing it.
  - **Forgotten it?** Set `ISOSHELF_USERNAME` and `ISOSHELF_PASSWORD` and
    restart, or run **`isoshelf password`** on the machine isoshelf runs on -
    in a container, `docker exec -it isoshelf isoshelf password`. Both need
    the machine itself, which is the right bar for getting back in, and
    neither is a second door standing open on the network.
  - Nothing changes on your own computer, where there is no login and the
    link is how isoshelf opens itself.

### Added
- **`isoshelf password`** sets the username and password from a shell,
  keeping the username you already have.

### Fixed
- **Downloads failing with "permission denied" are now explained at startup,
  instead of one image at a time.** `.isoshelf` - isoshelf's own folder inside
  your images folder, where downloads are staged - is often older than the
  current arrangement: made on an earlier run by whichever user isoshelf was
  then. Change the app's user afterwards and that one folder is left behind,
  owned by the old one, while everything around it is fine. isoshelf checked
  the images folder and not that folder inside it, so nothing warned about it
  and every download failed.
  - It now says which folder, **who owns it**, how it got that way, and the
    exact `chown` to fix it - including that changing the app's user to match
    is the wrong answer here, because it would break the folder that works.

## [v0.4.6] - 2026-09-22

### Added
- **isoshelf can update the images by itself.** Turn it on in Settings, under
  *Checking for updates*, and every day - or every week - it checks, downloads
  every update it finds, verifies it against the project's published checksum,
  and puts it in place. Nothing is pressed.
  - **Each image still follows the answer it already carries** about its old
    copy: replace, archive, or keep both. What happens while you aren't
    watching is exactly what the page has been telling you would happen.
  - **It stops before filling the folder**, leaving room to spare, rather than
    updating a drive until nothing else fits on it.
  - Every rule that held before still holds: a checksum that doesn't match
    blocks the file, an unverified download never replaces anything, and
    nothing is deleted that you didn't already choose to lose.
  - A folder that is already being scanned or downloaded into is left alone
    until next time, and the page says when isoshelf started downloads by
    itself, so finding four of them underway is never a mystery.
  - **It is off unless you turn it on, and always will be.** This is the one
    thing isoshelf does that changes a drive while its owner isn't looking.
  - On a NAS it runs whenever the container is up. On your own computer it
    runs while isoshelf is open, and not when it's closed.

### Fixed
- **Two things saving settings at once could lose one of them.** Now that
  isoshelf writes to that file on a schedule as well as when you press
  something, every change to it takes a turn - so a switch you flick can't be
  quietly undone by isoshelf noting the time.

## [v0.4.5] - 2026-09-22

### Added
- **A username and password.** isoshelf on a network now asks you to choose
  one the first time you open it, and every device signs in with them after
  that. A sign-in lasts a month and survives a restart, so updating the app
  doesn't sign you out. Settings, under *Who can get in*, changes them, signs
  this browser out, or signs every browser out at once.
  - Set `ISOSHELF_USERNAME` and `ISOSHELF_PASSWORD` before it ever starts -
    in a container's environment variables - and there is no first-run
    question at all. Without them, whoever opens the address first is the one
    who chooses, and isoshelf says so plainly in its log rather than leaving
    it to be discovered.
  - **The link with the secret still works**, and is the way back in if you
    forget the password. Asked to change the password, isoshelf doesn't ask
    for the old one when you arrived by the link - which is the whole point
    of it.
  - The password itself is never stored, only a scrambled form of it
    (PBKDF2-HMAC-SHA256, 600,000 rounds, its own random salt). After a few
    wrong guesses from one address, that address is made to wait.
  - On your own computer nothing changes: nobody outside the machine can
    reach it, the browser still opens itself with the link, and isoshelf
    never asks you to invent a password.

### Fixed
- **Nothing here yet is a bug you would have hit** - but for the record, the
  login page needed its own line in the page's content policy, or it would
  have arrived as unstyled HTML. A test now checks the policy names exactly
  the stylesheet that is served.

## [v0.4.4] - 2026-09-22

### Fixed
- **A folder isoshelf can't write to now says how to fix it, at startup.**
  Before, it came out later as a wall of "permission denied" from whichever
  part of isoshelf happened to write first, saying what failed and nothing
  about what to do. isoshelf now checks both folders when it starts and says
  which folder is in the way, **which user it is running as** - the half
  nobody can work out from outside a container - what stops working until it
  is fixed, and the two ways to fix it on TrueNAS. It still starts either
  way: a folder it can only read is still listed and still checked for
  updates.
- **Reporting a problem gives you the details to paste.** The report opens
  GitHub's form with everything filled in, but GitHub's phone app ignores
  anything filled in from a link, so the form arrived empty. The dialog now
  shows the report as one block of text with a **Copy the details** button,
  and says to paste it if the form opens empty. Copying works on a NAS too,
  where the browser's own clipboard isn't available because the page isn't
  served over https.
- **Dialogs no longer put their buttons past the bottom of a phone screen.**
  The question box had no height limit, so on a short screen the answer
  buttons were somewhere below the edge with no way to scroll to them. It now
  caps and scrolls, the same as the folder chooser always has.

## [v0.4.3] - 2026-09-22

### Added
- **The folders isoshelf remembers, in the folder chooser.** Each one now says
  when you last looked at it, how many images it held and how much room they
  took, and the end of its path rather than the start - `â¦/tank/isos` and
  `â¦/template/iso` tell each other apart in a way `/mnt/tank/â¦` twice over
  does not. **Forget** takes one off the list; it throws away isoshelf's copy
  of what it found there and nothing else, so opening the folder again reads
  everything back from the folder itself.
  - None of it goes near a drive. A folder on that list may be a NAS that is
    asleep or a stick in a drawer, and opening the chooser must not go looking.

## [v0.4.2] - 2026-09-22

### Added
- **Choose where a folder's records live.** What isoshelf has worked out about
  a folder - its history, the images you starred, what each file turned out to
  be - normally lives in a `.isoshelf` folder inside it, so the drive carries
  that to whatever computer you plug it into next. In Settings, under *Where
  things are*, you can now keep it in isoshelf's own folder or one you pick
  instead, for a drive isoshelf shouldn't be writing to. Each folder answers
  for itself.
  - Changing the answer **moves** what isoshelf knows; the folder doesn't come
    back forgotten. Your images are never moved, and neither is the archive.
  - The one thing to know: kept away from the folder, the records are found by
    the folder's path, so the same drive at a different letter or mount point
    starts with nothing.

## [v0.4.1] - 2026-09-22

### Fixed
- **No more sideways scrolling on a phone.** The catalog's columns had a
  280-pixel minimum, and a card in a grid won't shrink below its own contents
  unless it is told it may - so on a narrow screen the widest thing on the
  page set the width of everything, and the whole page scrolled left and
  right. Every grid minimum can now give way to a narrower screen, and the
  top bar wraps rather than pushing *Settings* off the edge. Checked from 280
  pixels up, with the catalog open, the details panel open, Settings open and
  the filter menu open.
- **Opening a server's address without the link now says where the link is.**
  It said "go back to the isoshelf window and open that link" - which is right
  on your own computer and useless in a container, where there is no window
  and the link is in the app's log. It now says exactly that, and where to
  look on TrueNAS and with Docker. Found the first time someone typed the
  address in.

## [v0.4.0] - 2026-09-21

isoshelf can live on the machine your images already live on.

### Added
- **Run isoshelf on a NAS or home server, in a container.** A `Dockerfile`, a
  `docker-compose.yml` and [docs/docker.md](docs/docker.md), which walks
  through adding it to TrueNAS SCALE as a custom app - including the
  permissions snag that catches people out. Images are published for amd64
  and arm64. If your images live on a NAS, this is the way to run it: the
  work happens next to the files instead of across the network.
- **`--listen ADDRESS`**, which is what makes that possible. isoshelf normally
  answers only to localhost, because the page is for the person at the
  keyboard. Given an address, it answers to the machine's own name as well -
  and then the token in the link is the only thing keeping anyone out, so it
  says so plainly when it starts. Everything else is unchanged: the token, the
  cookie, the header on every change, and a same-origin check that now also
  accepts `https`, since a reverse proxy in front of a NAS speaks https to the
  browser and plain http to isoshelf.
- **The secret in the link makes itself, once.** On a server isoshelf writes
  it into its config folder the first time it starts and uses that one
  afterwards, so the link you bookmarked still works after a restart or an
  update - and installing it asks you to invent nothing. A box marked "token"
  on an install form gets `password` typed into it, and that box is the only
  thing between a stranger on your network and your images. Set
  `ISOSHELF_TOKEN` if you would rather choose it; it must be at least sixteen
  characters. On a desktop nothing changes: a fresh link every run, opened
  for you.
- **`/healthz`**, the one path that needs no token, for a container's health
  check. It answers `ok` and says nothing else: not which folder is open, not
  what is in it.

### Fixed
- **isoshelf says when the folder it was given isn't there.** It started
  silently with an empty folder chooser and no hint about why, which in a
  container - where the folder is named at startup and a mistyped mount is
  the commonest first mistake - left nothing at all to go on. It now names
  the folder and what is wrong with it, tells apart "nothing is there" from
  "that is a file", and adds a line about checking the mount when it is
  running as a server. It still starts, so you can choose a folder instead.
- **A folder isoshelf can't read no longer stops it starting.** If something
  other than "it isn't there" came back when it looked for your own catalog -
  a config folder belonging to another user, which is the usual way this goes
  wrong on a NAS - isoshelf decided you must have one and then failed trying
  to open it. It now says which path it couldn't read and why, and carries on
  with the built-in list of images. A permissions mistake looked like a crash
  before; now it looks like a message telling you which folder to fix.

## [v0.3.7] - 2026-09-21

### Changed
- **When you keep both copies, it's the new download that carries the
  version.** v0.3.6 did it the other way round: the file already on your
  drive was renamed and the new one took the unchanging name. This is the
  safer way round, and the maintainer's call - nothing already on the drive
  is touched at all, so nothing pointing at a file by name can break, and the
  new file says on its face which version it is. `netboot.xyz.iso` stays
  exactly where it was, and the new one arrives as
  `netboot.xyz-2.0.87.iso` (or with the date, when the project doesn't
  publish a version).

## [v0.3.6] - 2026-09-22

### Added
- **Keep both copies of an image whose filename never changes.** Updating
  netboot.xyz and the other fixed-name images used to mean choosing between
  the old file and the new one - *Keep both* was refused outright, because
  the new download wanted a name the old file already had. It no longer is:
  the old copy steps aside under a name of its own
  (`netboot.xyz-2026-09-01.iso`, or its version when isoshelf knows it) and
  the new download takes the unchanging name. That way round on purpose -
  anything pointing at the name that never changes, like a Proxmox VM, keeps
  working and quietly gets the newer image, and on a Ventoy drive both simply
  appear in the boot menu. The renamed file keeps its record, so it is still
  recognized rather than becoming an unknown file at the next scan.
- **Report a problem.** When something goes wrong there is now a button next
  to it that opens GitHub's bug form with the details already filled in:
  which isoshelf, which system, what kind of folder, and what isoshelf said.
  Nothing is sent anywhere by isoshelf - the report is read, edited and
  submitted by you, and closing the tab sends nothing. The dialog shows every
  line before the tab opens and lets the system details be left out. Your
  folder's location and the names of your files are never included.

### Fixed
- **The Filter menu no longer runs off the left of the screen on a phone.**
  It was held inside the window on the right but not on the left, so on a
  390-pixel screen the first filters were off the edge.
- **Escape closes an open menu.** It closed Settings, the details panel and
  the downloads bar, but left a menu hanging over whatever it closed.

### Changed
- **Plainer, shorter wording** through the page and its messages. *Carry on*
  is now *Resume*, which is what it does. A stopped download says "Stopped.
  What downloaded so far is kept, so Resume picks up from there" instead of
  explaining itself twice. Messages that go wrong still say when nothing in
  the folder has changed, because that is the part worth knowing.

## [v0.3.5] - 2026-09-21

### Added
- **Add a file from your own computer.** Drag an image anywhere onto the page,
  or choose one, and it goes straight into the folder - for the images no
  catalog will ever know: a Windows ISO you downloaded by hand, a recovery
  image your work gave you, something you built yourself. isoshelf works out
  what it is afterwards, the same way it does for a file copied in with
  Explorer. Only image files, only into the folder you chose, and a file of
  the same name is never written over without asking: the answers are the
  same two an update offers, *Archive the old one* or *Replace it*. The file
  arrives in `.isoshelf/incoming` and is only moved into place once all of it
  is there, so an upload that fails or is stopped leaves the folder exactly
  as it was.

### Fixed
- **A file replaced by one of the same name no longer vanishes from the
  archive.** It was moved aside correctly and kept on the drive, but the next
  scan dropped the note about it - the folder had that name in it again - so
  it disappeared from the page while still using room, with no way to restore
  it or see why the drive was fuller than the list suggested. The archive now
  lists what is actually waiting in `.isoshelf/removed`, whatever the notes
  say. This could happen to any image whose filename never changes, like
  `netboot.xyz.iso`, since v0.2.8.
- **The archive and the history are told apart by whether the file is still
  there**, not by whether it can be put back this minute. One waiting under a
  name a newer file has taken is in the archive, where it can be seen and
  emptied, and says what to do to get it back.

## [v0.3.4] - 2026-09-21

### Fixed
- **The page no longer locks up while images download.** A scan or *Refresh*
  was refused for as long as a queue took - which on a drive's worth of
  images is most of an evening - because a scan and a download shared one
  slot. They have a slot each now, and the page shows both at once: the scan
  card at the top, the downloads bar at the bottom. Switching folders and
  emptying the archive still wait for the downloads, because both pull the
  ground out from under one.
- **A scan can no longer undo what a download just wrote.** A scan reads the
  folder's records when it starts and saves them again at the end, which
  meant a file that landed in between lost its record - what it is, where it
  came from, when it arrived - and could be listed as an image that had left.
  A scan now saves the way every other writer already did: only what it
  learned goes onto the records as they are at that moment. This was reachable
  before this release too, when a scan followed a download closely enough.

## [v0.3.3] - 2026-09-21

Fixes and tidying from a run through the whole page on a full drive.

### Fixed
- **The Filter menu no longer hangs off the screen.** On a folder with a lot
  of kinds and architectures it ran past the bottom of the window with the
  last filters out of reach, because it was the one menu never told to keep
  itself inside the window. It now opens upwards when there's more room
  there, and scrolls when there isn't room either way.
- **Tick boxes line up.** In that menu each one sat at a different place,
  with its words pushed to the right, because the boxes were being stretched
  to fill the row.
- **A download that would land on top of a file you have now asks.** It used
  to fail with advice and a *Try again* button that failed the same way. It
  now offers the two answers â *Archive the old one* or *Replace it* â and
  says plainly that nothing in the folder has changed meanwhile.

### Changed
- **American spelling** throughout: *Favorites*, *color*.
- ***Restore*** is the word for bringing a file back from the archive, in the
  button, the page and the docs. It was "Put back".
- **Archive and History cards** are tidier: the filename on its own line, the
  buttons together at the end of the row, and *Page* is now *Download page*.
- **No *Download again* on a file that's still in the archive.** Restoring it
  is instant, costs nothing and gives back the very file that was there.
- **The downloads bar says how much is left**, not just how many: "12 waiting
  Â· 31.4 GB to download".
- **The folder line says what the images take up**: "42.5 GB in images Â· 68
  GB free of 252 GB".
- **Every file in a release carries its version** â
  `isoshelf-v0.3.3-windows-amd64.exe` â so two downloads can be told apart.
  The copies inside the portable zip keep the plain name, because that is
  what you run from the drive and what a future self-update replaces in
  place. Releases up to v0.3.0 attached plain names, so a link straight to
  `releases/latest/download/isoshelf-windows-amd64.exe` stops working; there
  is no such link in this project, and the older releases keep their files
  exactly as they are.

## [v0.3.2] - 2026-09-21

isoshelf now checks for updates by itself, and remembers the answers, so the
page is right the moment it opens instead of after you press a button.

### Added
- **Checking happens on its own**: when you open the page and after every
  scan. What each project says is written down and used for a day, so only
  the images nobody has asked about lately cost anything. Opening the page a
  second time asks nobody at all.
- **One Refresh button** in place of *Scan* and *Check for updates*. It reads
  the folder again and asks every project again, however recently it
  answered.
- **Settings â Checking for updates**: *Check for updates by itself*, which
  turns all of that off and leaves isoshelf offline until you press Refresh,
  and *Tell me when a new isoshelf is out*, which was only a command-line
  flag before. The first says underneath when the projects were last asked.

### Changed
- The line under the folder says how fresh the answers really are. A check
  that reused this morning's answers says this morning, not "just now".
- `isoshelf check` on the command line still asks every project, since typing
  it is asking, but what it learns is written down for the page.
- A project that couldn't be reached is never remembered, so a site that was
  down for a minute isn't bad news for the rest of the day.

## [v0.3.1] - 2026-09-21

Settings. Everything isoshelf lets you change is in one panel now, with a
search box, and nothing in it has to be touched for isoshelf to work.

### Added
- **A Settings panel**, from the button in the top bar or by pressing Escape
  to close it again. Each setting says what it is and what it does, and the
  search box finds one by name or by what it's for ("dark", "text", "bug").
- **How it looks:** *Light*, *Dark* or *Match this computer*; *Higher
  contrast* for a bright room or tired eyes; *Larger text*, a size up for the
  whole page without the browser's zoom; and *Less movement*, which stops the
  spinners and bars while isoshelf works.
- **What happens to the file an update replaces** â replace it, move it to
  the archive, or keep both â for every image that hasn't been given its own
  answer in its panel. This setting existed in the file but nothing read it;
  now it's the one the page starts from.
- **Where things are:** the folder isoshelf is watching, with the button to
  change it, and isoshelf's own folder, so nobody has to hunt for where the
  settings live.
- **Help:** the version you're running, whether a newer one is out, and
  *Report a bug*, which opens a new issue with the version already filled in.
  Nothing is sent until you press send yourself.
- **Reset to defaults**, which puts every switch back and keeps your folder,
  your pinned folders and everything isoshelf has learned about your images.

### Changed
- The colours are written once instead of twice, so choosing a theme is the
  page following your choice rather than your computer's.
- Sizes on the page are measured against one number, which is what lets
  *Larger text* move all of them together.
- The settings file has one owner (`internal/settings`) rather than a second
  copy of the fields in the web server. A choice made on the page could
  quietly erase one made on the command line; it can't now.
- The page is now one script per part of it â the list, the details panel,
  downloads, updating and identifying, the folder chooser, the archive, and
  Settings â instead of one 2,544-line file. Nothing about the page changed;
  it is a change for whoever works on it next.

### Removed
- Code nothing called any more: two helpers left over from features the
  redesign replaced, the sort orders for columns the page no longer has, a
  field sent to the page twice a second during a scan and read by nothing,
  and nine stylesheet rules for parts of the old table. Two dead-code
  checkers come back clean.

## [v0.3.0] - 2026-09-21

A new look. The page says what wants doing, in plain words, and everything
about an image is one click away instead of spread across ten columns.

### Added
- **Things to do, as cards at the top.** Updates ready, older versions you
  could clear, the archive, files that won't boot, unknown files, images
  missing, and "the folder changed". Each card says how much space is
  involved and has the button for it. The old row of banners is gone.
- **A checklist instead of a question.** "Update all" now shows every image
  it means, what happens to each one's old file, and how much it will
  download. Untick anything you'd rather leave. Clearing older versions uses
  the same checklist, with the newer file named beside each one.
- **A details panel.** Click any image: where it came from, its file, size
  and dates, the version here and the newest published, its links, what
  happens to old copies, and the buttons for it. The "â¦" menu is gone, and
  with it the way it used to get cut off at the bottom of the list.
- **Plain status words** â *Update ready*, *Old release*, *Check by hand*,
  *Won't boot here*, *Unknown file* â each explaining itself when you hover
  or tap, with a full key behind "What do the statuses mean?".
- **One Filter menu** with tick boxes for updates, favourites, older
  versions and â  marks, plus the kinds and architectures this folder
  actually holds. Whatever is on shows as a chip you can remove, so a short
  list always says why it's short.
- **A jump bar** across the top: Your images, Add images, Archive, History,
  with counts.
- **Each image decides what happens to its old file**, once: replace,
  archive, or keep both, in its details panel. Updates stop asking.
- **Say which version a file is** for images whose name doesn't say and
  whose project publishes nothing to compare against, like Hiren's BootCD.
- **A layout for phones.** The list becomes a card per image, with no
  sideways scrolling.

### Changed
- **Archive and History are separate.** *Archive* holds files isoshelf set
  aside: still on your drive, still using room, with Put back and Empty.
  *History* is a record of images that left, with Download again. The old
  "Images that were here" mixed the two.
- The date column now says **Updated** for images isoshelf replaced, and
  **Added** for files that simply turned up.
- The list is four columns wide: the image (with its file, size and date
  underneath), its version, its status, and what you can do.

### Fixed
- A new isoshelf release could take up to a day to be noticed, because the
  answer from GitHub was remembered for 24 hours. It is now remembered for an
  hour, so opening isoshelf shortly after a release shows it.
- Removing or archiving a file no longer makes isoshelf announce that the
  folder changed; it knows it was the one who changed it.

## [v0.2.9] - 2026-09-18

### Changed
- **Downloads no longer hold everything else up.** While images download you
  can remove, archive, identify ("What is this?" and "Not right?"), put back
  and clear older copies, as well as star images and flip replace switches.
  Only scanning, switching folders and emptying the archive wait for the
  downloads. Whatever you change is saved beside the downloads' own changes,
  never over them.

### Fixed
- The "â¦" links menu no longer gets cut off near the bottom of the list: it
  opens upwards when there's no room below, and closes when you scroll.
- "Show them" on older copies becomes **Show all images** while those are
  showing, so the list never gets stuck with just them.
- Archiving a file says where it went ("Images that were here", at the bottom
  of the page) and opens that section.
- An update no longer fails when you removed its old file by hand while the
  new one was downloading.
- Something you scroll or tab to no longer ends up hidden behind the
  Downloads bar.

## [v0.2.8] - 2026-09-18

### Added
- **A download queue**, like a game launcher's. Add and Update no longer wait
  for the download that's running: they join a queue, and images download one
  at a time. A **Downloads** bar along the bottom of the page shows the one
  running, with its speed and time left. Open it to change the order (drag,
  or use the arrows), take one off the queue, or stop them all.
- **Buttons say what's happening.** An Add or Update button turns into
  *Queued #2*, *Downloading 45%* or *Added â*, and after a failure offers
  *Try again*. A stopped download offers *Carry on*, and picks up where it
  stopped.
- **Update all** puts every update on the queue at once, and asks once what
  to do with the old files, in the same words as a single update.
- "Fits in this folder" counts the downloads already waiting.
- Stars and the replace switch keep working while downloads run.

### Changed
- The folder is scanned once when the queue is empty, rather than after every
  download.
- While something runs, the page only redraws what moves, so an open menu
  stays open and the keyboard keeps its place.

### Fixed
- **A download that couldn't be checked could replace your old file.** The
  rule was always that it mustn't, and now the code enforces it: when a
  project publishes no checksum, the old file stays where it is (or, if the
  new one has the same name, it's archived, never deleted), and the
  Downloads list says why. No image in the built-in catalog is affected; it
  matters for catalogs of your own.
- Updating an image whose filename never changes (like `netboot.xyz.iso`)
  failed when its replace switch was off. The answer you give is followed
  now.
- A download that a server interrupted with an HTTP/2 stream reset gave up at
  once. It now retries, and carries on where it stopped.

The list of images changed too: Kali Linux live is now a link to Kali's page,
because Kali offers it only as a torrent. See
[CATALOG-CHANGES.md](CATALOG-CHANGES.md).

## [v0.2.7] - 2026-09-18

### Added
- **The catalog has its own changelog**, [CATALOG-CHANGES.md](CATALOG-CHANGES.md):
  dated, no version numbers, saying which images were added and what changed.
  The list of images updates itself separately from isoshelf, so this is the
  one place those changes are written down. The page says when the list last
  changed, with a *What's new* link.
- A **Popular** filter in the catalog, beside "Fits in this folder".

### Fixed
- Long image names no longer leave their badges dangling at the end of a
  wrapped line: the architecture and "popular" badges sit on a line of their
  own, underneath.
- Filenames wrap at their `_`, `-` and `.` instead of in the middle of a word.

## [v0.2.6] - 2026-09-18

### Added
- **A â  mark for images worth knowing about**, with a one-line key under the
  list â like the symbols on a menu. It marks releases that no longer get
  security fixes, and a few images with a note: CentOS 7 (end of life since
  June 2024), Windows 10 (out of support since October 2025), AtlasOS (an
  unofficial modification of Windows) and Windows Insider Preview builds
  (which expire). Hover the mark for the reason. It never blocks anything:
  keeping an old image for a VM or an old PC is a perfectly good reason to
  keep it.
- **An Added column**: when each file arrived in the folder, sortable, so
  three copies of Windows can be told apart by age. On Windows and network
  shares this is the file's own creation date; elsewhere, isoshelf notes
  when it first saw a new file.

### Changed
- "Recently changed" in the sort menu is now **Recently added**. A copied
  file keeps its old change date, so it never answered that question.

## [v0.2.5] - 2026-09-18

### Added
- **Two new kinds:** *Gaming and handhelds*, and *Raspberry Pi and other
  boards* â which is where the Pi filter lives. "Desktop Linux" is now just
  *Desktop*.
- **Seven more images**, 86 in all: Omarchy; Nobara in its Official (KDE),
  GNOME and Steam Handheld editions; NixOS; EndeavourOS; and Zorin OS Core.
  Omarchy and Nobara can be downloaded and checked. EndeavourOS and Zorin
  publish their checksums only on mirrors, so for now they're a link to the
  project's download page; NixOS gets update and end-of-life checks with a
  link.

### Changed
- Images that can only be linked to are now welcome in the catalog: isoshelf
  still recognizes the file and sends you to the right page.
- isoshelf can download images from servers that don't list their files, by
  using the filename the project's own download page gives.

## [v0.2.4] - 2026-09-18

### Added
- **Older copies are easy to clear.** When a folder holds more than one
  version of the same image â one downloaded by hand next to one isoshelf
  fetched, say â a line above the list says how many and how much room they
  use, with **Show them** and **Clear them**. Clearing asks once, lists every
  file it means, and offers archive or delete as usual.
- An **Older copies** filter beside Updates and Favorites.
- **isoshelf notices when the folder changes.** Drop a file in with Explorer
  while isoshelf is open, and a line offers to scan again.

### Fixed
- A bad edit could leave the page script unable to start. Tests now check the
  script's shape, that every element it looks for exists, and that every link
  opening a new tab does so safely.

## [v0.2.3] - 2026-09-18

### Added
- **Sort by any column** â status, image, version, latest, file, size, and
  the replace switch. Click again to reverse. Empty cells always sort last.
- **Size has its own column**, so "what's using all the room" is one click.
- **Update all** has its own line above the list, saying how many images
  have updates.

### Changed
- When an update replaces a file, the choice reads **Replace it (frees
  2.3 GB)** or **Archive it (still uses 2.3 GB, undo any time)**, and isoshelf
  remembers which you usually pick. When the drive is too full for both,
  Replace comes first and says why.
- The catalog's "can be downloaded" tick is now a filter by how an image
  updates: downloads and checks, update checks only, or download page only.

### Fixed
- Catalog cards were squashed into four narrow columns. Three wider ones now.

## [v0.2.2] - 2026-09-18

### Added
- The folder chooser shows each drive's name ("Z: â red14") and how many
  images a place holds.
- **Bookmarks** for folders you use often.

### Changed
- **Your images appear straight away.** Checking fixed-name images (like
  `netboot.xyz.iso`) carries on behind the list instead of holding it up. It
  happens once per file and is remembered.

## [v0.2.1] - 2026-09-18

### Added
- A third kind of folder, **Folder of images**, for a NAS share, a downloads
  folder or a stash of card images. Nothing there is called "not bootable",
  and compressed images (`.img.xz`) count. It's the default now; a real Ventoy
  drive is recognized by its `ventoy` folder.
- **Refresh** in the folder chooser, for a drive plugged in after isoshelf
  started.
- **Report a problem** on every image, for downloads that move or break, and
  a link at the bottom of the catalog to ask for an image it doesn't know.
- Seven more images: Rocky Linux, AlmaLinux, Proxmox Mail Gateway, Raspberry
  Pi OS (desktop and Lite), and Home Assistant OS for the Pi 5 and x86.
- A **popular** marker and "Popular first" sorting in the catalog: a
  hand-picked hint from public round-ups, not a rating.

### Fixed
- Catalog revision numbers now always sort in the right order.

## [v0.2.0] - 2026-09-18

The first release.

- Scans a Ventoy drive, a NAS share or Proxmox ISO storage and works out which
  distribution, edition, architecture and version each image is.
- Checks each one for updates, using endoflife.date, GitHub releases, and the
  projects' own download listings.
- Downloads updates, checks them against the checksums the projects publish,
  and only then puts them in place. Interrupted downloads carry on.
- Removes images you don't want, with an archive you can put them back from.
- Works out what unrecognized files are, and lets you name the ones no list
  will ever know.
- Adds images from a catalog of 72, showing their size and the room you have.
- Keeps that catalog current from this repository without a new release.
- Runs as a page in your browser, or from the command line.

[v0.3.0]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.3.0
[v0.2.9]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.9
[v0.2.8]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.8
[v0.2.7]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.7
[v0.2.6]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.6
[v0.2.5]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.5
[v0.2.4]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.4
[v0.2.3]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.3
[v0.2.2]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.2
[v0.2.1]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.1
[v0.2.0]: https://github.com/ZachCurry13/isoshelf/releases/tag/v0.2.0
