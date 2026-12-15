# What's next

The running work list. A new session should read this first, then
`CLAUDE.md` for the rules and `docs/design.md` for the why. `docs/STATUS.md`
says where things stand and what was decided; this file says what to do.

Keep it current: when an item ships, move it (with what was learned doing it)
to `docs/archive.md`, so this file stays a list of what is left. Items keep
their numbers when others move out, because other items and decisions refer
to them by number; a gap in the numbering is an item in the archive.

## Right now

**Next:** the roadmap issues are done ([#2], [#3], [#5], [#11] and [#12],
v0.12.0 to v0.15.0); what's left of them is written just below *After
those*. Then item 13 and the older items. The Primer audit's
leftovers are done (v0.11.2) except a wording pass on the longer button
descriptions, written at the end of `docs/primer-audit.md`. Finished work is
in `docs/archive.md`.
19. **Default credentials, where the project publishes them** (the
   maintainer, 2026-09-23: "if any of these systems have default passwords
   like below, that should be noted - user demo: demo, user root: root").
   That example is MX Linux's documented live-session default, so the case is
   real: a rescue or live image you boot once a year is exactly the thing
   whose login you will not remember.

   **The rule, which matters more than the field.** Credentials come from the
   project's own documentation and nowhere else - the same rule as checksums,
   and for the same reason. Not a forum, not a wiki somebody else runs, not
   memory. If a project doesn't document them, isoshelf says nothing; a
   password isoshelf guessed at is worse than no password at all, because
   somebody will type it into a machine they care about.

   **It rots, so it carries its source.** Defaults change between releases.
   The entry stores the address it was read from and the page shows it, so a
   reader can check rather than trust. This is the "don't write down anything
   that has to be maintained" rule bending as far as it goes: the fact is
   worth having, so it has to come with the means to re-check it.

   **Shape.** A `[entry.credentials]` table: `user`, `password`, `note` (for
   "no password", "sudo without one", "asked on first boot"), and `source`.
   Shown in the details panel, not on the row - it is worth having, not worth
   a column. Worded as what it is: "the project documents these as the live
   session's defaults", never as something isoshelf found out.

20. **Spacing as tokens** (what v0.9.0's new look left open; `docs/design-system.md`
    says why). Paddings and gaps are numbers in the stylesheets; Primer has a scale,
    but moving every rule onto it nudges a hundred of them by a pixel or two, so it
    waits until somebody wants to change the density of the page.

   **The field and the display are built (v0.16.0); the data is not.** Filling it means
   reading each project's own documentation, and every such site tested from
   here is refused by the egress proxy (see CLAUDE.md). This belongs to the
   weekly catalog job, which runs where the network works. Build the field
   and the display when there is data to put in them; an empty field shows
   nothing and helps nobody.

**Queued by the maintainer, 2026-09-23, after v0.6.0, in this order:**

5. **The first "where to find it" notes** (item 5 itself shipped in v0.8.3,
   [#58]; see `docs/archive.md`). The catalog field is `find`; the built-in
   catalog may use it once copies older than v0.8.3 no longer matter, since
   they refuse a catalog with a field they don't know - a release or two
   after v0.8.3 has been the latest. **The first is in** (catalog revision
   2026092901): MX Linux's 32-bit ISO. The weekly catalog job can add the
   rest, read from each project's own download page.

**Around 1.0, not before:** signing the Windows program so the "unknown
publisher" warning goes (the maintainer, 2026-09-23: GitHub users are used to
it). SignPath Foundation signs open-source projects for free; Microsoft's
Trusted Signing is about $10 a month; a certificate authority costs hundreds a
year and needs a hardware key. Even signed, Windows warns until the program
has a reputation. Self-update already means the warning appears only on the
first download, because files isoshelf downloads itself don't carry the
browser's "came from the internet" mark.

**After those:** any time a real USB drive is to hand, [#7], trying the
portable zip on one.

On what [#11] and [#12] left: *Sets* are built (v0.17.0: a named list kept in
Settings that fills any folder); what is not is one list several drives
*follow*, staying in step. A rebuild from a server's own record of what it served
(`internal/web/served.go`) isn't either: the mirror on this computer and
the list file cover the cases in both issues.

**Signing keys in the catalog**, once v0.14.0 has been the latest release
for a release or two (older copies refuse `armored`, as they refused
`find`). Then, for each project that signs its checksum file: the key from
the project's own HTTPS site, the fingerprint from its own documentation
(not from the key), `signature`, `sig` and `key` on its entries, and a
re-record. Debian (`SHA256SUMS.sign`), Ubuntu (`SHA256SUMS.gpg`), Fedora
(clearsigned `CHECKSUM`), Kali and Linux Mint are the obvious first ones.
The weekly catalog task can do it; nothing in isoshelf needs changing.

On what [#3] left: Make bootable does rename and extract (a `.zip` that holds
exactly one image too, v0.17.0), by hand, and renames by itself when Settings
says so. Convert (bin/cue), `.7z` (it needs a new library) and unpacking by
itself are not built; unpacking by itself runs against "every fix-up is asked
for" in `docs/design.md`, so it is the maintainer's call before anyone builds it.

## Releasing

**Which version is the latest is not written down here, on purpose.** It went
stale three times in one evening. Ask GitHub: the releases page, or
`gh release list`. This is a shallow clone with no tags fetched, so `git tag`
prints nothing even though releases exist - that has caught two sessions out
now, so ask GitHub rather than the clone.

Worth knowing about the numbering: there is no v0.3.1 or v0.3.2 release.
Both have their own `CHANGELOG.md` section but went out inside v0.3.3,
because a release happens when a `v*` tag is pushed and those two were never
tagged. Don't let it happen again - one version, one tag, one release.

**Before every release, the public pages** (the maintainer, 2026-09-23: "you
promised you'd keep all of GitHub up to date. everything!" - after the
README's roadmap had said "Next" about work already shipped, and missed four
features, when it was handed to another assistant as the description of
isoshelf). Read, against the code, not from memory: the README's feature
list, Safety first, roadmap (the released line added, **Next** moved on) and
install steps; design.md's version plan; docs/docker.md; SECURITY.md's
promises. Open or update an issue for anything newly planned, close the ones
that shipped, and link them from the roadmap. A pull request isn't finished
until what it changes is true on GitHub's `main` too.

**How a release happens:** merge the pull request into `main`, then push a
`v*` tag (or start the `release` workflow from the Actions tab with the
version typed in). Either way it builds three binaries and the portable zip,
names them with the version, attaches `SHA256SUMS`, and takes the notes from
that version's `CHANGELOG.md` section. No section, no release.

Then start the **container image** workflow with the same version typed in.
It does not follow from the release: a tag created by one workflow
deliberately doesn't set another off, so the release workflow's tag never
reaches it. A tag pushed by a person does.

## 1.0: in the TrueNAS store

The maintainer asked to try for this. What it actually takes, so nobody
starts it thinking it is a form to fill in:

- **A published image that keeps working.** TrueNAS's catalog points at a
  registry; if a tag moves or breaks, it breaks for everyone who installed
  it. That is the real commitment, and it does not end when the pull request
  is merged.
- **An entry in `truenas/apps`**, in `ix-dev/community/isoshelf/`. Started:
  `deploy/truenas/` holds `app.yaml`, `item.yaml` and `ix_values.yaml`,
  written against the real schema of an existing community app rather than
  guessed. Its README says what is still missing and why - chiefly
  `questions.yaml` and the compose template, which call TrueNAS's own
  template library and can't be written faithfully without reading one of
  theirs in full.
- **An icon.** A real one, not a letter in a box.
- **Sensible defaults for someone who has never seen isoshelf.** The install
  form must not ask for a token - isoshelf makes its own, and a person
  pasting `password` into that box has published their images folder to
  their whole network. The username and password are optional fields;
  `deploy/truenas/README.md` says why.
- **Worth knowing, and checked rather than assumed:** the folder chooser does
  work in a container. It browses the container's filesystem, which is where
  the mounts are, so a second folder is a second mount and both then show up
  in **Choose folder…**. What it shows is the container's path (`/images`),
  not the host's (`/mnt/tank/isos`), which is worth one line in the app's
  description so nobody goes looking for a path that isn't there.

## Then, in order

These are older items, kept under the numbers they were given.

Then:

13. **From the maintainer's own use, 2026-09-22**
   (`isoshelf_v0.4.9_tasks.md`; numbered v0.4.9 there, but that number went
   to copying between isoshelfs, so these are next rather than done):
   - **Hand-copied images are still called "to do by hand".** Copy an ISO
     onto the drive yourself and isoshelf keeps saying an update is waiting.
     Work out why the scan doesn't match it to the entry it plainly is -
     start with `internal/identify` and the assignment path, and with what
     `check.Manual` actually means today.
   - **The date a file arrived, on Linux.** The Added column (v0.4.14) sorts
     by `scan.File.Created`, then `PlacedAt`, then `FirstSeen`, and on Linux
     `created()` always returns zero (`internal/scan/created_other.go`):
     birthtime needs `statx`, which is not in the `syscall` package and
     would otherwise mean a second dependency. So a file that was on the
     drive before isoshelf first scanned it reads "-" forever. Worth doing
     with a hand-rolled `statx` call if it can be done without the
     dependency and without per-architecture syscall numbers going stale;
     not worth guessing a date for.
   - **Say when the new version came out.** An update says a newer version
     exists but not its age, which is most of deciding whether to take it.
     The release date is in what `source` already fetches for some sources;
     check which, and show it where it is known.
   - **Offer to send an unknown image to the catalog.** When somebody names
     an image isoshelf doesn't recognize, offer to open a prefilled issue
     with the filename pattern and hash - the same shape as the bug report
     in `report.js`, pointed at the missing-image form. Nothing is sent
     without them pressing submit.
14. **The rest of decision 15**: hiding kinds and architectures you don't use.

## Worth knowing before you start

- **`TestAnUpdatedProgramComesBackOnTheSamePort` can time out under load.**
  It builds and starts the real program and waits 30 seconds for it; with
  every package testing at once on a busy Windows machine it once took
  longer (2026-10-05), and passed in 6 seconds run alone. Rerun it alone
  (`go test ./cmd/isoshelf/ -run SamePort -count=1`) before believing it.
- **The page is one script per part**, not one script. `app.js` was 2,544
  lines until v0.3.1; it is now `icons.js`, `jumpnav.js`, `app.js` (state, asking, wiring), `format.js`, `render.js`,
  `images.js`, `filters.js`, `logotile.js`, `menus.js`, `imagerow.js`, `blankslate.js`, `summary.js`, `details.js`, `checklist.js`, `downloads.js`, `dockitems.js`, `dockkeys.js`, `dockprogress.js`, `notices.js`,
  `actions.js`, `catalog.js`, `identify.js`, `missing.js`, `origin.js`, `fromserver.js`, `dismiss.js`, `older.js`, `bootable.js`, `rfb.js` (the screen viewer for a test on a server), `screenwindow.js` (the floating test window: move, resize, minimize), `testboot.js`, `duplicates.js`, `folders.js`, `drivelist.js`, `sets.js`, `thisfolder.js`,
  `archive.js`, `settings.js`, `settinglist.js`, `updatesettings.js`, `torrents.js` (sending torrents to qBittorrent), `access.js`, `records.js`,
  `upload.js`, `report.js`, `selfupdate.js`, `history.js` and `system.js`. Read the one you
  need. A new one goes in `index.html`, in `scripts` in
  `internal/web/static_test.go`, and in every list of them - which
  `internal/docs` checks, because this list was stale for four releases.
- **`deadcode` comes back clean** and should stay that way:
  `GOTOOLCHAIN=go1.27.3 go run golang.org/x/tools/cmd/deadcode@latest -test ./...`.
  `staticcheck` is not clean and hasn't been: it flags
  `internal/web/target.go:45` for a capitalized error ending in a full stop
  (ST1005). That one is deliberate - the string is shown to the user as a
  sentence - so the finding stays. Check new findings against that.
- **A full drive shows bugs a small folder hides.** Build one from the
  filenames in `internal/sampledrive` (93 of them) before judging the page:
  `go run ./internal/sampledrive/mkdrive <folder>` writes them all as
  stand-ins. That is how the filter menu bug was found.
- **A machine with no internet shows "Couldn't check" on every row.** That is
  the network, not a bug. The recorded responses in the tests are the way to
  check that path without going online.
- **Don't touch port 8765**: the maintainer's own preview runs there.
- **The catalog's own words are identifiers, not labels.** A badge once said
  "x86" for a 32-bit image because it drew the raw value (v0.5.0 fixed it).
  Anything drawn from a catalog field goes through a map to what a person
  calls it.
- **Before changing what a release is labeled, work out what the copies
  already installed will ask for.** v0.4.10 marked every `v0.*` as a
  pre-release; GitHub leaves those out of `/releases/latest`, which is what
  every isoshelf already installed asks - so the update notice went silent
  everywhere, and the fix was in the release nobody could be told about.
  Taken back out in v0.4.11: only a `-rc` tag is a pre-release. Link to
  `/releases` rather than `/releases/latest` all the same, so a future `-rc`
  never hides the newest finished release.
- **Release files carry the version** since v0.3.3, so a link straight to
  `releases/latest/download/isoshelf-windows-amd64.exe` no longer works.
  Nothing in this repository used one and the published downloads had been
  taken a handful of times at most, so it was the cheapest possible moment
  - but it was a break, not a free change, and it shouldn't happen twice.

## Questions the maintainer still owes an answer to

- An explicit *Cancel* in the name-clash dialog, which is currently "do
  nothing" plus a message saying nothing has changed. Add a real Cancel
  button that clears the row?
- Anything from the review doc listed as done that doesn't feel done when
  used on a real drive.

[#1]: https://github.com/ZachCurry13/isoshelf/issues/1
[#2]: https://github.com/ZachCurry13/isoshelf/issues/2
[#3]: https://github.com/ZachCurry13/isoshelf/issues/3
[#4]: https://github.com/ZachCurry13/isoshelf/issues/4
[#5]: https://github.com/ZachCurry13/isoshelf/issues/5
[#6]: https://github.com/ZachCurry13/isoshelf/issues/6
[#7]: https://github.com/ZachCurry13/isoshelf/issues/7
[#11]: https://github.com/ZachCurry13/isoshelf/issues/11
[#12]: https://github.com/ZachCurry13/isoshelf/issues/12
[#55]: https://github.com/ZachCurry13/isoshelf/issues/55
[#62]: https://github.com/ZachCurry13/isoshelf/issues/62
[#56]: https://github.com/ZachCurry13/isoshelf/issues/56
[#58]: https://github.com/ZachCurry13/isoshelf/issues/58
[#57]: https://github.com/ZachCurry13/isoshelf/issues/57
