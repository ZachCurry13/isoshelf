# Status

## Where things stand

Which version is the newest is deliberately not written here - it went stale
four times in one evening. The releases page on GitHub is the answer, and
`CHANGELOG.md` says what each one held.

- **What it does:** scans a folder, works out each image, checks for updates
  online, downloads and verifies (resumable, queued two at a time with an optional speed limit,
  reorderable), replaces or archives old files, goes back to an older version
  and holds it there, renames or unpacks files Ventoy won't list (Make
  bootable), fills a lost or new drive from a saved list of its images, and
  identifies unknown ones.
  Images can be added from the user's own computer as well as downloaded. A
  scan and a download run side by side, and every writer merges its own
  change onto the folder's records rather than saving over them. Keeps a
  catalog that updates itself from this repository. Web page and CLI;
  Windows and Linux builds.
- **Catalog:** 199 entries (153 downloadable, 17 update-check only, 29 link only),
  revision `2026120708`. Checked live every Monday by
  `.github/workflows/catalog-check.yml` and on every catalog pull request. The
  weekly Claude task that works through `catalog` issues and the wish list in
  `docs/catalog-sources.md` and opens one pull request is a scheduled task
  on the Linux computer (the cloud routine is paused), working in its own
  checkout (`isoshelf-catalog`). It runs every hour on Monday from noon local
  time until one run finishes: a run that hits the account's 5-hour usage
  limit dies at once, so the next hour is the retry (2026-11-16's single run
  failed that way). It last did the work on 2026-11-03.
- **Catalog growth (2026-12-07):** batch one of up to 100 more images, 20 of
  them, batch two (22) and batch three (20) are in, each merged on the
  maintainer's OK; the weekly pull request #133 is superseded by them. 16 rescue
  and security tools followed, then 22 more editions, which
  makes the 100. What was left out
  and why: `docs/catalog-sources.md`.
- **xz library (2026-12-15):** 0.5.18 (hardening; no published advisory), merged
  and not yet released. The Alpine 3.25 update (#131) waits for a test boot.
- **v0.24.0 (2026-12-07):** Test boot is closer to a real PC: a disk image as a
  16 GB USB stick, more memory and processors, an empty drive, optional
  internet. Checked in QEMU with a tiny boot image only: not Tails or any live
  system, not UEFI, not Windows, not in a browser. Sound was left out.
- **v0.23.0 (2026-12-07):** a direct download that stays slow can move to the
  torrent. Tested with a stand-in qBittorrent only; the new settings and the
  downloads list have not been looked at in a browser.
- **v0.22.1 (2026-12-07):** the same program with the 199-image list built in.
  The page has not been looked at on a phone since the v0.22.0 changes.
- **v0.22.0 (2026-12-07):** *Use the torrent when there is one*, and the
  downloads bar's speed and limit in one unit that a click switches. Not tried
  against a real qBittorrent: that is the thing to check after updating.
- **GitHub:** public; open issues #6 and #7 are the
  roadmap (#1, isoshelf update, #2, older versions with a hold, #3, make bootable, #5, OpenPGP signatures, #10, the phone layout, #54, the simpler shelf, #55, missing
  images, #56, dismissing an update, #57, duplicates, #58, where to find
  it, #59, gentler with servers, #62, where each file came from, and #11 and
  #12, rebuilding and moving a drive, are closed); Discussions on.

## Guiding principle (the maintainer, 2026-09-18)

Easy enough that someone new to all this understands it without being
confused, and configurable enough that an expert enjoys it. Sensible defaults
and plain words on the surface; everything adjustable in Settings.

## Decided 2026-09-18 (the maintainer's picks)

1. Layout: one page with a sticky jump bar (not tabs, not a sidebar).
2. Top of page: a row of to-do cards (updates, older copies, archive, won't
   boot); "Review" opens a checklist instead of filtering the list.
   *Replaced in v0.7.0 by one line of counts that filter the list, with
   Update all its one button (decided 2026-09-23).*
3. Checking: automatic on open and after scans, results remembered for a day,
   one Refresh button; a setting turns automatic checks off.
4. Statuses: plain words ("Update available", "End of life", "Download
   manually", "Won't boot from here") with a hover explanation and a key.
5. Filters: one Filter menu with checkmarks, active filters as removable chips
   plus "Clear all".
6. Rows: slim; file and size under the name, version as "old â new", one
   action.
7. Actions: a details panel for each image (links, switch, Update, Remove).
8. Update dialog: Replace pre-selected, sizes as the change ("about +6 MB"),
   "Don't ask again" (turned back on in Settings). This relaxes the "every
   delete asks" rule for updates only; update docs/design.md when built.
   *Built in v0.3.0 (each image carries its own choice, so updates never ask)
   and the hard rules in docs/design.md and SECURITY.md now say so. Since
   v0.7.0 it is one answer in Settings and a pin per file.*
9. Settings: Light/Dark/System, high contrast, larger text, reduce motion.
10. Records: the user chooses per folder (in the folder, in isoshelf's folder,
    or a folder they pick), plus a remembered-folders list with last used,
    size and Forget.
11. Date column: "Updated â¦" for images isoshelf replaced, else "Added â¦".
12. Catalog: fill the gaps in DistroWatch's 12-month top 50, up to three a
    week through the routine, each checked on the project's own site.
13. isoshelf updates itself with one click ("Update now"): waits for
    downloads, swaps its own program, restarts, and the page reconnects.
14. Releases are signed; isoshelf only installs updates carrying that
    signature. One-time setup by the maintainer (a key made by a small tool in
    this repository, the private half stored as a GitHub secret).
15. More settings: empty the archive after 7/30/90 days, a download speed
    limit, hide architectures and kinds you don't use, a notification when
    downloads finish.
16. "Images that were here" is split in two. **Archive**: only files still on
    the drive (size, Restore, Delete for good, Empty archive), with a to-do
    card and a jump-bar link. **History**: a folded log of images that left
    (deleted, replaced, vanished) with Download again. "Archive" stays the
    word everywhere.

## Where to pick up

`docs/TODO.md` is the running work list: what to do next, in order, with what
a cold session needs to know before starting each one. This file stays the
record of where things stand and what was decided. Finished work from both,
and the write-ups of releases before the latest, are in `docs/archive.md`.

## Next, in order

`docs/TODO.md` ("Right now") is the one list of what comes next. This section
used to keep a second one, and it went stale: it still called self-update,
the archive timer and the update scheduler "next" after all three shipped.

## Decided 2026-09-23 (the maintainer, clearing the issue list)

- **v0.5.0 is polish and correctness only**: the look, [#6] (Fedora stops
  pinning a release), emptying the archive on a timer, the tools list, and a
  confirmation before a folder's records move. Their words: "it should look
  like it could actually be a 1.0.0". Nothing half-built goes in.
- **[#5], OpenPGP signatures: build it, and accept the second dependency**
  (`github.com/ProtonMail/go-crypto`). The one-dependency rule has been worth
  defending - `golang.org/x/term` was turned down for password echo a few days
  ago - but a checksum proves nothing if the checksum file itself was
  replaced, and "only from the project's own HTTPS site" is a rule about where
  a file came from, not about whether it is genuine. A failed signature must
  block placement exactly like a mismatch does.
- **[#3], make bootable: rename and extract only.** A ChromeOS-family `.bin`
  renamed to `.img`, and `.img.xz`/`.zip`/`.gz` extracted - both small,
  standard library, original kept until the result is checked. **Not**
  `.bin`/`.cue` to `.iso`: raw sectors and multi-track cue sheets, where being
  subtly wrong gives a file that looks finished and won't boot. isoshelf says
  what it can't fix and names `bchunk` instead.
- **[#7] is the maintainer's to do** - it needs a real USB stick. A nine-step
  checklist is on the issue; steps 5, 6 and 9 are the ones most likely to
  fail.

## Decided 2026-09-23 (default credentials)

- The maintainer asked for documented default logins to be noted - "user
  demo: demo, user root: root", which is MX Linux's live-session default, so
  the case is real. **The rule is written down and the feature is not built**,
  deliberately: filling the field means reading each project's own
  documentation, and every such site tested from these sessions is refused by
  the egress proxy. An empty field would show nothing; a filled-from-memory
  one would put unverified passwords in front of people.
- The rule, in `docs/design.md`: the project's own documentation and nowhere
  else, the same as checksums. It rots, so the entry carries the address it
  was read from and the page shows it. Shape and reasoning in TODO item 19;
  the weekly catalog job is where it gets filled.

## Decided 2026-09-23 (the maintainer, using v0.5.1 on a phone)

- Moving records asks in a dialog (both files, what stays), says what
  happened in the setting's own note, and in the "records already there" case
  keeps today's rule - those win, the others stay - but says so, with dates.
- Filter menu: ticking still filters at once; a footer adds Clear all and
  Done. Not Apply/Cancel.
- When every update is one to fetch by hand, the card names that job ("1
  update to download yourself") and "Show it" shows exactly those.
- The name column was the one too wide.
- One-click rename stays with [#3], after v0.5.0 as planned; the note stops
  promising a button and says what to do by hand.
- The six unreleased versions went out one at a time, each on its own merge
  commit, v0.5.1 last.

## Decided 2026-09-23, evening (the maintainer)

- **Self-update** (decisions 13 and 14): downloads only when Update now is
  pressed; portable mode replaces all three programs; a single download takes
  the plain name on its first update. Built first, ahead of [#6] and item 18.
- **Queued behind it, in order:** upload speed; "Download again" and "Stop
  expecting it" for missing images; dismissing an update for 7/30/90 days or
  forever (any update, the timer holds, listed in Settings with Undo); a
  "where to find it" note for images fetched by hand; noting duplicate
  images and offering to delete a copy. Details in TODO.
- DistroWatch's download links are a lead for the weekly catalog job, never a
  source ([#50]). MX Linux 32-bit fixed in the catalog ([#51]).
- The six unreleased versions, and v0.5.2 and v0.5.3, were released one at a
  time on their own merge commits.

## Decided 2026-09-23, late (the maintainer, on a simplification plan)

- **Pin replaces the per-image Replace / Archive / Keep both menu**: one
  global answer plus a pin that keeps an exact file. Pinned files are left out
  of the older-versions review; Remove still works and says the file is
  pinned; "Keep both" images become pinned, the rest follow Settings, and the
  page says once how many changed.
- **The to-do cards become a compact bar** that filters, keeping only Update
  all as a button.
- **The architecture badge shows only when it isn't ordinary 64-bit PC.**
- **In a container, isoshelf asks once** whether to update images
  automatically; everywhere else it stays off by default.
- Order: v0.6.1 is upload speed and the good-neighbor pass; v0.7.0 is this;
  then the rest of the queue. Details in TODO.

## Decided 2026-09-24 (the maintainer, using v0.6.0)

- **Logo:** a disc on a shelf, picked from three; the stacked bars read as a
  menu button.
- **Server folder card:** one line (checked, space, Refresh), with the
  folder, its type and Choose folder in Settings. In v0.7.0 with the rest of
  the page top.
- **Linux install:** a one-line script, `install.sh`, in the README.
- **The exe stays the Windows download**; no installer.
- Sharing belongs to servers only; the Settings footer says where settings
  really are.

## Decided 2026-10-05 (the maintainer)

- **MD5-only images download, marked weak**, rather than staying
  check-only: checked, never replacing anything, never called verified.
- **Usage is folded away**: History becomes a timeline of what arrived, was
  updated and left; the facts about isoshelf move to Settings.
- **The catalog catches up** three wish-list images at a time, as decided
  on 2026-09-18, plus requests; the two old branches are deleted.

## Decided 2026-09-29 (the maintainer, on the page and Settings)

- **Settings in six groups with an index** along the top (over folding
  groups or a side list): This folder, Updates, Sign-in and other isoshelfs,
  The list of images, How it looks, isoshelf itself.
- **The Archive folds**, Empty archive inside; **Usage and Tools** in the
  top bar; **What's new** links to the release notes rather than showing
  them inside isoshelf.
- **The catalog wants updating** too: Fedora, sizes, the first notes, logos.

## Decided 2026-09-24, later (the maintainer, on pulling from the server)

- **Checking a file is only ever done when asked** - "A lot of times I just
  trust it" - with the page saying plainly which files haven't been checked.
  The same answer settles duplicates (queue item 6).
- **Pulling any image from the server**, catalog or not, with a record of
  where each file and its checksum came from: item 18, now in `docs/archive.md`,
  [#62], next after missing images. Asked to "make it look like" a file was
  checked against its source; declined, since a false record is worse than
  none and a real check is there for every catalog image.
- **Saying yes to updating by itself starts the first run at once**, as the
  switch always has, and the container's question says beforehand what that
  run will do.
- **[#58]'s note goes in the details panel**, above the links; **[#57]'s
  duplicates** are a count on the line above the list, a filter, and Make
  sure and Remove this copy on each.
- **[#62]'s layout:** the server's images in Add images (an "On your server"
  mark, and a folded "Also on your server" list), where each file came from
  in the details panel only, and copies with no published checksum allowed,
  marked as matching the server's copy.

## Documents brought into line (2026-09-24, no release)

A review of the documents against the code. README: the Why list leads with
the main features and puts the rest a line each; the per-release roadmap
paragraphs went (CHANGELOG.md holds them); *Getting it* now holds the
first-run paragraph and the Linux USB note. SECURITY.md: server mode and
sharing with another isoshelf are promises too. CONTRIBUTING.md stops listing
page scripts (it had 9 of 14), and `internal/docs` now checks it and
SECURITY.md as well. CLAUDE.md's layout names every package.

Second pass: the secret link was still called "the way back from a forgotten
password" in `docker-compose.yml` and the TrueNAS notes, though v0.4.7 ended
that; a server with no login yet is open to whoever arrives first, which
SECURITY.md and the README now say plainly. design.md stops listing
dependencies and image signatures as if built, and its app-updates section
stops saying "only a notice".

Then TODO.md and STATUS.md shed their finished work into the new
`docs/archive.md` (about 750 and 650 lines down to about 225 and 365). TODO.md
keeps its item numbers, since decisions refer to them.

## Latest change: v0.9.3 (2026-11-03)

- **Security, for isoshelf reached from the internet** (the maintainer opened it
  to a Cloudflare tunnel, so a review was done by trying to get in as a stranger):
  every route refuses without a login (now a test); the first-run setup form is
  for whoever has the link, not the first visitor; cookies are Secure on https;
  `ISOSHELF_TRUST_PROXY` tells visitors apart behind a proxy so a stranger's
  guesses don't lock out the owner. docs/docker.md has a tunnel section.
- Catalog revision 2026110303: AnduinOS downloads and the plain discs are in.
- **Next:** the download queue (#4, on branch `parallel-downloads`: two at once,
  never two from one server, a speed limit in Mbit/s that decides how many); the
  logo audit (item 9); then #2, #3, #5, #11, #12.

Earlier releases, v0.9.2 back to the start, are written up in
[archive.md](archive.md).

[#3]: https://github.com/ZachCurry13/isoshelf/issues/3
[#5]: https://github.com/ZachCurry13/isoshelf/issues/5
[#6]: https://github.com/ZachCurry13/isoshelf/issues/6
[#7]: https://github.com/ZachCurry13/isoshelf/issues/7
[#50]: https://github.com/ZachCurry13/isoshelf/pull/50
[#51]: https://github.com/ZachCurry13/isoshelf/pull/51
[#54]: https://github.com/ZachCurry13/isoshelf/issues/54
[#59]: https://github.com/ZachCurry13/isoshelf/issues/59
[#55]: https://github.com/ZachCurry13/isoshelf/issues/55
[#62]: https://github.com/ZachCurry13/isoshelf/issues/62
[#56]: https://github.com/ZachCurry13/isoshelf/issues/56
[#58]: https://github.com/ZachCurry13/isoshelf/issues/58
[#57]: https://github.com/ZachCurry13/isoshelf/issues/57
[#1]: https://github.com/ZachCurry13/isoshelf/issues/1
[#4]: https://github.com/ZachCurry13/isoshelf/issues/4

## Latest (v0.10.0, 2026-11-03)
- Downloads run two at once (never two from one server); a speed limit in
  Settings paces them and lets a third start while there is room (#4).
- Logo audit: only Debian, Arch and NixOS keep a logo; 25 became the plain disc.
- Next: AnduinOS as a download, the remaining plain discs, #2, #3, #5.

## Latest (v0.11.0, 2026-11-04)
- The page follows Primer's manual throughout: page header and `h1`, tab bar with counts, the list as a box of rows,
  outlined status pills, Octicons, Primer's spacing scale (a test holds it), Banner, Blankslate, switches, dialogs, wording.
- `docs/primer-guidelines.md` is the manual as a checklist; `docs/primer-audit.md` is the page checked against it, with what
  is open or decided at the end. Next: read the pages the researchers couldn't (tab ARIA, truncation, tooltip), measure contrast.

## Latest (v0.11.1, 2026-11-13: on branch `maintenance-sweep`, in a pull request, not merged)

- A maintenance sweep, one pull request: requests are cut off at one megabyte
  (`internal/web/bodylimit.go`, uploads excepted, with tests); catalog revision
  2026111301 fixes the two entries of #108 (FreeBSD reads the "Get FreeBSD" page,
  Omarchy's new file name) and re-records everything; one unused function gone.
- Out of the repository: `record.exe` (committed by accident in #98; `*.exe` is
  ignored now), a personal email in `deploy/truenas/app.yaml`, and the
  maintainer's time zone and a PC folder path in four documents.
- Checked: build, vet, gofmt and all tests on Go 1.27.4, and the recorder run
  (all 78 checkable entries answer). Not checked: the page in a browser (nothing
  on it changed).
- **Next, for the maintainer:** merge the pull request, then release v0.11.1
  straight away (push the `v0.11.1` tag on `main`): once merged, the changelog
  and the TrueNAS files name v0.11.1, and that image exists only after the
  release. The release is also the whole fix for the v0.11.0 programs having
  been built with Go 1.27.3. Closing #108 follows from the merge.


- **Spelling:** text, docs and code comments use American spelling. The saved
  "colours" settings key keeps its old name so earlier choices still load.
  Split by job (v0.15.3): 11 of the 14 largest files. Left as they are: state.go,
  update.go and queue.go (they write to drives); about 30 files just over 200
  lines are split when next changed.

- **v0.21.0:** the test screen floats (move, resize, minimize); Nobara Desktop.
- **v0.20.2:** Test boot has a tablet (the mouse works), touch and a phone
  keyboard, and keeps what a test writes in `test-boot` in the config folder.
- **v0.20.0 (on branch `test-boot-in-browser`):** Test boot on a server: QEMU
  headless, its screen over a WebSocket to a small viewer in the page
  (`rfb.js`), behind a setting that is off by default. QEMU is in the container
  image, and CI builds the image on every change.
- **v0.19.0:** send a project's official
  torrent to qBittorrent, copy the finished file in through the usual checksum
  check, optionally remove the torrent. The built-in catalog uses the field since revision 2026120701 (decided
  2026-12-07): copies older than v0.19.0 no longer get catalog updates.
- **v0.18.0:** Test boot on every row, and an explanation instead of a missing
  button on a network install; a Download page button, a reason and a "Can't be
  downloaded here" filter for the 30 images isoshelf can't fetch (the weekly
  task now works through the 12 check-only ones). Next for it: the test shown in the browser,
  running on the server (a plan to agree first).
- **v0.17.0:** Sets (named lists of images in
  Settings that fill any folder) and `.zip` unpacking for an archive that
  holds exactly one image. Still not built: `.7z`, convert, and the catalog's
  signing keys and logins data (they come from the weekly catalog task).
- **v0.16.0:** Test boot (QEMU, local only),
  the unlikely-to-boot note, Save record, `isoshelf recheck`, update hours,
  the update notice, Make bootable by itself (rename only), and the catalog's
  credentials field. Not built then: the catalog's signing keys and the credentials data (they
  come from the weekly catalog task).
  "Keep the newest two versions" already exists as Review and clear.
