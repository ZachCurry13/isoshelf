# Catalog sources: research notes

Why each entry in `internal/catalog/default.toml` is set up the way it is.
Sources were checked by hand on 2026-09-16 and 2026-09-17.

To check that every entry still works, run this from the repository root:

```bash
go run ./internal/remote/remotetest/record
```

It resolves every entry against the live sites, checks that each image itself
answers (a HEAD request, or a one-byte range where HEAD is refused), lists the
ones that fail, prints a note for every redirect, and saves the responses the
tests replay. A checksum file can list an image the server doesn't hand out,
which is how Kali's torrent-only live images went unnoticed until the image
check was added.
Catalog URLs should always be the final address (tests can't replay
redirects, and a checksum file that redirects to another host is refused).

## Download entries

| Entry | Source | Checksums | Notes |
|---|---|---|---|
| Ubuntu Desktop / Server LTS | endoflife `ubuntu`, channel `lts` | `releases.ubuntu.com/{cycle}/SHA256SUMS` | LTS files are even-year `.04`; a cycle folder can hold several point releases (and oddities like `24.04.5.1`), so the newest match wins. |
| Linux Mint Cinnamon | endoflife `linuxmint`; cycles filter keeps LMDE out | `mirrors.edge.kernel.org/linuxmint/stable/{cycle}/sha256sum.txt` | Mint's page links `mirrors.kernel.org`, which redirects (301) to the edge address. |
| Debian netinst (64-bit) | endoflife `debian`, latest | `cdimage.debian.org/debian-cd/current/amd64/iso-cd/SHA256SUMS` | The same file lists `debian-edu` and `debian-mac` netinst images, which don't match. |
| Debian 12 DVD (32-bit) | endoflife `debian`, cycle `12` | `cdimage.debian.org/cdimage/archive/{version}.0/i386/iso-dvd/SHA256SUMS` | Debian 13 has no 32-bit PC installer images. |
| Pop!_OS 22.04 / 24.04, Intel and NVIDIA | listing `api.pop-os.org/builds/{release}/{intel,nvidia}` (JSON `build`) | `iso.pop-os.org/{release}/amd64/{channel}/{build}/SHA256SUMS` | The 22.04 Raspberry Pi build is gone from the API (404): manual. |
| CachyOS Desktop | listing `mirror.cachyos.org/ISO/desktop/` | `{version}/cachyos-desktop-linux-{version}.iso.sha256` | `cdn77.cachyos.org` and `iso.cachyos.org` returned 404. |
| Bazzite Deck GNOME (fixed name) | github `ublue-os/bazzite` (unstable/testing are prereleases) | `download.bazzite.gg/…-CHECKSUM` | |
| Alpine Extended / Standard / Virtual | endoflife `alpine-linux` (`alpine` redirects there) | `dl-cdn.alpinelinux.org/alpine/v{cycle}/releases/x86_64/{file}.sha256` | |
| Proxmox VE, Proxmox Backup Server | endoflife `proxmox-ve`, `proxmox-backup-server` (cycles are majors: 9, 4) | `enterprise.proxmox.com/iso/SHA256SUMS` | Also lists arm64 PVE images and older majors; the file pattern keeps the track. |
| TrueNAS CORE 13.0 | listing `download.freenas.org/13.0/STABLE/latest/x64/` | `TrueNAS-{version}.iso.sha256` (BSD format with a build path) | No endoflife product. |
| FreeBSD bootonly, 64- and 32-bit | the release links on `www.freebsd.org/where/` (`releases/{arch}/{arch}/ISO-IMAGES/{version}/`) | `CHECKSUM.SHA256-FreeBSD-{version}-RELEASE-{arch}` (BSD format) | endoflife `freebsd` orders the 14.x and 15.x branches by date, so it would pick 14.5 over 15.1. The download folder itself is no good as a source: it holds the next version while it is a beta, with no RELEASE files (15.2, found 2026-11-13). No i386 images for 15. |
| pfSense CE installer | listing `atxfiles.netgate.com/mirror/downloads/` | `{file}.sha256` | Published as `.iso.gz`; 2.7.2 is the last CE ISO (newer releases use Netgate's online installer). |
| Ubuntu Core amd64 / Raspberry Pi arm64 | listing `cdimage.ubuntu.com/ubuntu-core/` | `{version}/stable/current/SHA256SUMS` | `.img.xz`. The Intel IoT and armhf Raspberry Pi images only exist for Core 20 (static version). |
| Kali installer / Purple | listing `kali.download/base-images/` | `kali-{version}/SHA256SUMS` | `cdimage.kali.org` redirects to `kali.download`. The live image is check-only (below). |
| Parrot Home / Security | listing `deb.parrot.sh/parrot/iso/` | `{version}/signed-hashes.txt` (clearsigned, md5/sha256/sha512) | Image downloads redirect to a CDN, which is fine for image bytes. |
| Qubes OS | listing `ftp.qubes-os.org/iso/` (rc/beta excluded) | `{file}.DIGESTS` (clearsigned, four algorithms) | |
| SystemRescue | listing of the Download page | `fastly-cdn.system-rescue.org/releases/{version}/{file}.sha256` | The releases folder has no index (403). |
| Rescuezilla (64-bit) | github `rescuezilla/rescuezilla` | asset digest | Each release ships builds on several Ubuntu bases; the catalog follows the 24.04 LTS (`noble`) build. |
| netboot.xyz, multiarch | github `netbootxyz/netboot.xyz` | asset digest | |
| CentOS 7 (32/64-bit, Minimal/Everything) | endoflife `centos`, cycle `7` | `vault.centos.org/…/sha256sum.txt` | 64-bit has a newer `2207-02` respin; 32-bit only `2009`. |

## Check-only entries

Update and EOL checks work, but there's nothing to download yet.

- **Kali Linux live**: the same listing as the installers, for update checks.
  Since 2026.1 Kali offers live images only as torrents: `SHA256SUMS` lists
  `kali-linux-{version}-live-amd64.iso`, but the folder has only the
  `.torrent`, and the image answers 404. isoshelf doesn't use torrents.
- **MX Linux** (x64, x32): endoflife `mxlinux`. Files are on SourceForge, which
  redirects to mirrors, so it's unclear where the official HTTPS checksums
  are. MX 25 renamed files to `MX-25.2_Xfce_x64.iso`; monthly respins add the
  month (`MX-23.1_November_x64.iso`). No 32-bit MX 25 ISO, so x32 is pinned to
  23.
  - Checked 2026-09-23 in a browser: the newest 32-bit ISO is
    `Old/MX-23.6/Xfce/MX-23.6_386.iso` on SourceForge, with a `.sha256`, `.md5`
    and `.sig` beside it - named `_386`, not `_x32`, though the folder's
    README says `_i386`. MX's own download page lists only MX 25, so the
    32-bit entry's `page` links that folder instead, and has to move if a
    23.7 ever appears. The checksum is there, but SourceForge serves it
    through a redirect to a mirror, which the catalog refuses, so the entry
    stays check-only.
- **Manjaro Xfce**: listing of `manjaro.org/products/download/x86/` (the address
  without the trailing slash redirects). No directory index for the exact
  filename.
- **Manjaro ARM Xfce (generic)**: github `manjaro-arm/generic-images`, last
  release 23.02; its assets predate GitHub digests and only have `.sha1` files.
- **TrueNAS Community Edition (SCALE)**: endoflife `truenas` (about one point
  release behind the download page). Download folders carry a codename
  (`TrueNAS-SCALE-Goldeye/25.10.7/`) that can't be derived from the version.
  The 22.x cycles aren't in endoflife.date, so those files get no EOL flag.
- **Tails**: endoflife `tails`. Checksums are only in
  `tails.net/install/v2/Tails/amd64/stable/latest.json`, and downloads redirect
  to `mirrors.edge.kernel.org`. Supporting that JSON would make it a download
  entry.

## Manual entries

No usable update source. Download pages:

- AtlasOS: `https://atlasos.net/`
- EasyOS: `https://easyos.org/` (release folders are named by codename)
- FydeOS for PC: `https://fydeos.io/download/`
- HexOS installer: `https://hexos.com/`
- Hiren's BootCD PE: `https://www.hirensbootcd.org/download/`
- CAINE, HDAT2, Super Grub2 Disk, Rescatux, Boot-Repair-Disk, iPXE, DBAN, Redo Backup:
  see "Added 2026-12-07: rescue tools" below
- NiceHash OS: `https://www.nicehash.com/nhos`
- Pop!_OS 22.04 Raspberry Pi: discontinued
- Q4OS: `https://www.q4os.org/downloads2.html`
- Batocera (32-bit x86): `https://batocera.org/download`
- Tiny Core: `http://tinycorelinux.net/downloads.html` (http only, MD5 only;
  the `-current` files have no checksum file of their own)
- Windows 10, 11 and 11 Insider Preview: Microsoft's download pages (they block
  scripted requests with HTTP 403)
- `Windows.iso`, the Media Creation Tool's default name, stays unrecognized on
  purpose: it could be Windows 10 or 11.

## Check-only images to make downloadable

isoshelf shows these as "update available" but has no Update button, because
the catalog has no checksum for them from the project's own HTTPS site. The
weekly catalog job works on up to two of them a week, before the wish list,
in this order, and writes down in "Ruled out" what stopped it for any it
can't (never a checksum from a mirror, a forum or a third party). When one is
done it becomes a downloadable entry and comes off this list.

1. Manjaro (`manjaro-xfce`, `manjaro-arm-xfce-generic`)
2. MX Linux (`mx-linux-xfce-x64`, `mx-linux-xfce-x32`)

## Torrents

`artifact.torrent` names the project's own `.torrent` for an image (relative
to `artifact.base`, or https), and isoshelf can send it to qBittorrent. The
maintainer decided on 2026-12-07 to use it in the built-in catalog, knowing
that a copy older than v0.19.0 refuses such a catalog and keeps the one it
has. Add it to a new entry whenever the project publishes a torrent on its own
HTTPS site, never from a tracker or an index of torrents. It never replaces the
checksum: the image still needs a checksum from the project's own site.

## Wish list

Still to look at, in order. First the gaps in DistroWatch's 12-month top 50
(its page-hit ranking, used only as a checklist of what people look for, never
as a source of addresses or checksums), then earlier requests. Each image is
checked on the project's own site before it goes in. The weekly catalog job
works from the top, up to three a week, takes each name off when it's added,
and moves ruled-out ones to "Ruled out" with the reason.

1. Garuda Linux - decided 2026-12-03: the build that the project's own `latest.iso`
   link points to counts as the release, never a newer folder on the build
   server (those can be test builds). Version and file from where that link
   points, checksum from the `.sha256` beside it on `iso.builds.garudalinux.org`.
   If the catalog can't follow that link, leave it out and say so. Left out
   2026-12-07: `latest.iso.sha256` is a redirect, and the recorder can't
   replay one, so it needs a code change first.
2. pearOS
3. ChromeOS Flex (Google's own installer; probably link only)
4. Exton
5. HackerOS
6. Linuxfx
7. KDE Linux
8. Bazzite's Deck variants with NVIDIA or KDE, and the older `bazzite-nvidia`
9. Aurora
10. OPNsense
11. Talos Linux
12. Proxmox Datacenter Manager
13. LibreELEC
14. Umbrel
15. Memtest86+

### Manual entries to look at again

The maintainer, 2026-09-23: DistroWatch's page for a distribution carries
download links for most of the images this catalog only links to. Those links
are a **lead, not a source**: follow one to find where the file lives, then
find the same file and its checksum on the project's own HTTPS site, and
record the project's own addresses. An entry becomes downloadable only if the
project publishes a checksum there; otherwise it stays manual and the reason
goes in "Manual entries" above. One of these a week, before the wish list,
most likely first:

1. Zorin OS Core
2. EasyOS (the release folders are named by codename; a listing that says
   which is newest would do)
3. Q4OS install CD (32-bit)
4. HexOS installer
5. NiceHash OS
6. FydeOS for PC
7. Hiren's BootCD PE (also: whether it publishes per-release SHA-256s that
   would let a known hash say which version a file is)
8. AtlasOS (archival ISO)
9. Batocera (32-bit x86, archival)
10. Tiny Core Linux, all three (http and MD5 only when last checked)

Not these: Windows 10, 11 and 11 Insider Preview stay links - isoshelf never
automates a vendor's download flow - and Pop!_OS 22.04 Raspberry Pi is
discontinued.

### Ruled out

- **KDE neon** as a download (2026-12-28): `files.kde.org` has no checksum
  file beside the image any more (the `.sha256sum` answers 404; only a `.sig`
  is there, and the catalog carries no signing keys yet), and the image itself
  is sent to a mirror. Stays update-check only.
- **PikaOS** as a download (2026-12-28): a `.sha256` now sits beside each ISO
  on `iso.pika-os.com`, but the ISO answers an automated request with a bot
  check (Bunny Shield) unless the address ends in the site's own
  `?v=<size in bytes>`, which changes every release. Taking the link from the
  page would need a change in isoshelf. Stays update-check only.
- **Puppy Linux** (2026-12-28): there is no single release: each "puppy" is
  its own build, and the images sit on mirrors (ibiblio and others) and in the
  forum. The project's GitHub releases carry kernel kits, not images.
- **PCLinuxOS** (2026-12-28): its download page answers every automated
  request with a bot check (Cloudflare), so nothing on it can be checked.
- **NixOS** as a download (2026-12-14): the `latest-` image and its `.sha256`
  on channels.nixos.org both redirect to a folder named after a build
  (`releases.nixos.org/nixos/26.05/nixos-26.05.NNNNN.HASH/`), and the only
  listing of those folders is a script-drawn page. Catalog addresses must be
  final, so it needs a change in isoshelf (following one redirect).
- **Kali live** as a download (2026-12-14): `SHA256SUMS` on kali.download lists
  it and there is an official `.torrent`, but the image itself still answers
  404, so there is nothing to download over HTTPS. Stays update-check only.
- **SparkyLinux** and **Linux Lite** (2026-12-14): the checksum is printed on
  the project's download page, not in a file, and the images sit on
  archive.org and SourceForge. Needs page-text checksum reading first (as
  Garuda's redirect needs a code change).
- **Tails** as a download (2026-12-07): the checksum is on tails.net, but only
  inside `latest.json`, which isoshelf can't read. It would take a change in
  isoshelf.
- **TrueNAS** as a download (2026-12-07): `download.truenas.com` has a
  `.sha256` beside each ISO, but the folder carries a codename
  (`TrueNAS-SCALE-Goldeye`) the catalog can't work out from the version, and
  writing one in would hide the next release.
- **EndeavourOS**, looked at again 2026-12-07: images, checksums and
  signatures are still only on mirrors, so it stays link-only.

### Added 2026-10-05, check-only for now

- **AnduinOS**: SHA-256 on its own site, but as a bare `SHA256: <hash>` line
  with no file name. Downloads since catalog revision 2026110303 (v0.9.2 pairs it with the image).
- **PikaOS** and **BigLinux**: only MD5 checksums, which catch a broken
  download but not a changed one. Both sites refuse curl's default user
  agent with 403 but answer isoshelf's. The maintainer decided on 2026-10-05
  that MD5-only images download, marked weak; done 2026-11-03, below.

### Added 2026-10-26

- **Void Linux** (Xfce and base, x86_64 glibc): the live images and their
  `sha256sum.txt` (BSD-style lines) are on `repo-default.voidlinux.org`, the
  address the download page prints, on the project's own domain. The file
  carries only the newest build, named by date, so it is also the version
  source. (It timed out once from the maintainer's computer on 2026-10-26, so
  the first version of this entry used `repo-fastly.voidlinux.org`, a mirror
  of the same file; it answers today and is the host the page names.)
  The musl, i686 and aarch64 images are not in the catalog yet.
- **elementary OS**: link only. The download addresses on elementary.io carry
  a time-limited token in the path, and no checksum file was found at a stable
  address, so there is nothing safe to download or version-check.
- **antiX**, looked at and still on the wish list: the project's download page
  lists only third-party mirrors (and SourceForge), no address of its own, so
  for now it can only be a link.
- **Clonezilla** (`clonezilla-stable`): `free.nchc.org.tw` stopped answering
  on 2026-10-26 (the weekly check saw an empty reply; the maintainer's
  computer saw a timeout on port 443). The project's page points only to
  SourceForge and OSDN, which send you to mirrors. Left as it was, to see
  whether the server comes back.

### 2026-11-03: the second step

- **Fedora** (Workstation and KDE) follows its newest release by itself (#6):
  the endoflife `fedora` product gives the release, `{cycle}` goes in the
  folder, and the compose in the checksum file's name is a named group in the
  file pattern. Each entry's `match` now captures only the release (`44`), not
  the compose, because that is what the source compares against.
- **BigLinux** (Linux 6.12, 6.18 and 7.2, one entry each) downloads, checked
  against its MD5 and marked weak, as decided on 2026-10-05. Each is its own
  entry because an update downloads one specific file and must not put one
  kernel where another was.
  PikaOS lists an MD5 for every edition on its own site, but the server
  answers an automated request for the `.md5` files with 403 (it did for all
  but the KDE one at first, then for GitHub's check runners too, on
  2026-11-03, so KDE became check-only as well), and has a bot check on its
  folder index. All its editions are check-only entries (`pikaos-kde`,
  `pikaos-other`): their ISOs answer, their checksums can't be fetched.
  (In December 2026 those editions were replaced by Full and Minimal; see
  "Added 2026-12-28".)
  BigLinux's `.iso.md5` files are on its own site, and agree with the
  MD5 printed on its download page.
- **AnduinOS** downloads (2026-11-03): the SHA-256 file on its own site is a bare
  `SHA256: <hash>` line and the image is at
  `cf.anduinos.com/AnduinOS-<version>-amd64.iso`, which isoshelf pairs by taking
  the file name from the pattern (v0.9.2).
- AtlasOS is `unlisted`: recognized, not offered under Add images (item 8).
- The plain disc (`icon = "disc"`) is on Ubuntu (six entries), Windows (three),
  NiceHash OS and AtlasOS (revision 2026110303), after v0.9.2 made it visible
  on a card.
- Sizes refreshed: Arch (its ISO is about 20% smaller than it was), openSUSE
  Tumbleweed and the two Home Assistant OS images.

## Entry metadata

Besides sources, every entry carries what the page needs to show it: a
`category` (desktop, gaming, server, boards, security, rescue, windows,
other; see Kinds below), a `family` so
one product's tracks group together, `site` and `forum` links, and an `icon`
(a [Simple Icons](https://simpleicons.org) name) with its `icon_color`. The links of
the first 72 entries were checked on 2026-09-17, and those added since on the
day they went in; a few sites answer scripted requests with 403
or 406 but are fine in a browser (MX Linux, Kali's forums, Q4OS, Microsoft).

Only three projects' logos are shown (Debian, Arch Linux, NixOS), because only
their own published terms clearly let a program like isoshelf show the logo to
refer to the project; every other entry names `icon = "disc"`. Checked
2026-11-03 against each project's own page; refresh with
`go run ./internal/web/logos/fetch` (it fetches the shown ones). Entries added
later, or from a user's own catalog, have their logo fetched once at runtime and
kept in the settings folder.

What each project's page says, for the next time someone asks:
- **Allowed:** Debian ([open-use logo](https://www.debian.org/logos/)), Arch
  Linux ([trademark policy](https://terms.archlinux.org/docs/trademark-policy/):
  non-commercial use that refers to the real Arch, monochrome allowed), NixOS
  ([branding repo](https://github.com/NixOS/branding): CC BY 4.0; it is silent on
  the trademark, so a cautious reading would drop it).
- **Needs permission:** Kali, TrueNAS (text only), Raspberry Pi, Rocky Linux.
- **Logo must not be changed** (isoshelf draws it in one color): CentOS,
  pfSense, FreeBSD, Proxmox, AlmaLinux.
- **No policy found, or unclear:** Alpine, CachyOS, Linux Mint, Manjaro, MX Linux,
  Parrot, Pop!_OS, Qubes, Tails, Home Assistant, Zorin (non-commercial only),
  Xubuntu and Kubuntu (Canonical's policy), openSUSE and Fedora (their pages
  could not be read by a program), EndeavourOS.
A project that says in writing that it is happy gets its logo back.

## What discs say about themselves

isoshelf reads the ISO 9660 primary volume descriptor of every image it scans
(`internal/sniff`), and `internal/identify` uses it to suggest what an
unrecognized file is. These labels were read off real images in a Proxmox ISO
folder on 2026-09-17, and they are why the guesser weighs labels heavily but
never trusts them alone:

| Label | Image | Worth |
|---|---|---|
| `Ubuntu 22.04.3 LTS amd64`, `Ubuntu-Server 22.04.3 LTS amd64` | Ubuntu | product, edition and version |
| `CentOS 7 i386`, `CentOS 7 x86_64` | CentOS 7 | product and architecture, but Minimal and Everything are identical |
| `Pop_OS 22.04 amd64 Nvidia`, `Parrot home 6.2`, `Q4OS_5.5_Aquarius` | as named | product and version |
| `Kali Linux amd64 1`, `Debian 12.6.0 i386 1` | Kali, Debian | the trailing 1 is the disc number, not a version |
| `alpine-ext 3.19.0 x86_64`, `QUBES-R4-2-0-X86-64` | Alpine, Qubes | product and version, in the project's own spelling |
| `Rescuezilla`, `TRUENAS`, `MX-Live`, `MXLIVE`, `Core`, `TinyCore` | as named | product only |
| `PVE` | Proxmox VE | too short to match a name; the filename carries it |
| `ISOIMAGE` | TrueNAS SCALE | nothing at all: the xorriso default |
| `CCCOMA_X64FRE_EN-US_DV9` | Windows 10 and 11 retail | Microsoft media, but not which Windows |
| `ESD_ISO` | Media Creation Tool output | nothing at all |

Two other fields do more work than the label in places: `publisher`
("THE FREEBSD PROJECT", "IXSYSTEMS INC.", "MICROSOFT CORPORATION") and the
build time. Two copies of one download carry the same build time to the
second, which is how `Windows.iso` in that folder was recognized: same size as
`Windows11.iso`, same build time, so it is the same image under another name.
The `preparer` field is ignored on purpose, because it names the build tool
(xorriso, mkisofs, IMAPI2) rather than the product.

## Added 2026-09-18

Checked live the same day, and all of them resolve in a full recorder run.

| Entry | Source | Checksums | Notes |
|---|---|---|---|
| Kubuntu LTS, Xubuntu LTS | endoflife `ubuntu`, channel `lts` | `cdimage.ubuntu.com/{flavour}/releases/{cycle}/release/SHA256SUMS` | The flavours follow Ubuntu's cycles. Xubuntu's folder also holds "minimal" images, which are a separate track. |
| Linux Mint Xfce | endoflife `linuxmint`, cycles filter keeps LMDE out | `mirrors.edge.kernel.org/linuxmint/stable/{cycle}/sha256sum.txt` | Same shape as the Cinnamon entry. |
| LMDE | listing of `linuxmint/debian/sha256sum.txt` | the same file | endoflife.date files LMDE under `linuxmint` with cycles like `lmde7`, which don't give the plain number the filenames use. The checksum file lists every LMDE released, so the highest wins. |
| Debian Live (GNOME, KDE) | endoflife `debian`, latest | `cdimage.debian.org/debian-cd/current-live/amd64/iso-hybrid/SHA256SUMS` | endoflife says 13.7 and the files say 13.7.0, so the pattern uses `{cycle}\.\d+\.\d+`. The file lists `.iso.contents` and `.iso.log` beside each image; matching the whole name keeps them out. |
| Fedora Workstation, Fedora KDE | endoflife `fedora`, latest | `Fedora-{edition}-{version}-{compose}-x86_64-CHECKSUM` | The checksum file is named after the compose (`44-1.7`), which no version source gives, so the image is found in the release folder (`{cycle}`) first and the compose read from its name: a named group in `file` (since v0.8.9). It followed the newest release by hand until 2026-11-03 (#6). `dl.fedoraproject.org` is the master and doesn't redirect; `download.fedoraproject.org` sends you to a mirror. If endoflife lists a new Fedora before its images are published, the Monday check fails for it until they are. |
| Arch Linux | listing of `geo.mirror.pkgbuild.com/iso/latest/sha256sums.txt` | the same file | Monthly, named by date. The folder also holds an unversioned `archlinux-x86_64.iso` copy, which stays unrecognized on purpose. |
| openSUSE Tumbleweed | listing of `download.opensuse.org/tumbleweed/iso/` | `…-Snapshot{version}-Media.iso.sha256` | Rolling, one snapshot per day. The `-Current` names redirect to whichever snapshot is newest, so the dated name is read from the folder. |
| Clonezilla Live (stable) | listing of `free.nchc.org.tw/clonezilla-live/stable/CHECKSUMS.TXT` | the same file | Clonezilla is developed at NCHC, whose server carries the stable images and checksums without redirecting. The file has MD5, SHA1 and SHA256 sections; the strongest wins. The `clonezilla-alternative` entry, the Ubuntu-based build, downloads from the same server since 2026-12-28. |
| GParted Live | listing of `gparted.org/gparted-live/stable/CHECKSUMS.TXT` | the same file, by absolute URL | Images are on SourceForge, checksums on gparted.org: bytes from a mirror, checksums from the origin. It must be the `/project/gparted/gparted-live-stable/{version}/` path — the short `/gparted/<file>` one serves a "your download is starting" web page, which is how the size check caught it at 143 KB. |

### Entries with a release number written in

These need a catalog edit when the project ships a new release, because the
catalog's addresses carry the release's number or name: Devuan (`excalibur`),
CentOS Stream (`10`), XCP-ng (`8.3`) and both DietPi images (`Trixie`). Fedora was one until 2026-11-03 (#6) and now
follows its newest release; PikaOS KDE was another until it became check-only.

### Sizes

Every downloadable entry carries a `size`, measured with
`go run ./internal/remote/remotetest/record -sizes` (a HEAD request, or a
one-byte range where a server refuses HEAD). It is a hint, not a promise: it
changes with each release, and the page says "about". Re-measure whenever the
catalog is re-recorded. On 2026-09-18 all 60 downloadable entries had one
and every measured size matched; the other 26 of the 86 are manual or
check-only, with nothing to measure.

## Added 2026-09-18, later the same day

| Entry | Source | Checksums | Notes |
|---|---|---|---|
| Rocky Linux, AlmaLinux (minimal) | endoflife `rocky-linux`, `almalinux` | `CHECKSUM` in `…/{cycle}/isos/x86_64/` (BSD format) | The folders also hold `-latest-` copies with no version in the name, which are skipped. |
| Proxmox Mail Gateway | listing of `enterprise.proxmox.com/iso/SHA256SUMS` | the same file | The same checksum file as Proxmox VE and Backup Server. |
| Raspberry Pi OS (desktop, Lite), 64-bit | listing of the dated `images/` folder | `{file}.sha256` next to each image | Written to a card, not booted from a menu, so kept as `.img.xz`. The checksum file is `.sha256`; there are `.sha1` files too. |
| Home Assistant OS (Pi 5, x86-64) | github `home-assistant/operating-system` | asset digest | |
| Omarchy | listing of `omarchy.org` | `iso.omarchy.org/omarchy-{version}-x86.iso.sha256` | The file gained `-x86` with 4.5 (2026-11-13), when `omarchy-{version}-aarch64.iso` appeared beside it; the ARM image has no entry yet. |
| Nobara (Official, GNOME, KDE, Steam Handheld, Steam HTPC) | listing of `nobaraproject.org/download.html` | `{file}.sha256sum` | Dated releases. The image server can't be listed, so the exact filename comes from what the listing matched on the download page. The checksum files name the image `./Nobara-…`, which the parser handles. The old address `/download-nobara/` redirects. |
| NixOS (graphical) | endoflife `nixos` | — (check-only) | The `latest-` images redirect to a versioned folder named after a build (`26.05.9989.ecc58f32d106`), and catalog addresses must be final. |

Link-only for now, because checksums aren't on the project's own site:

- **EndeavourOS**: images and checksums are on mirrors; the project's GitHub
  holds an archive of old releases only.
- **Zorin OS Core**: `mirrors.edge.kernel.org/zorinos-isos/{release}/` has a
  `SHA256SUMS.txt`, but Zorin's own download page is built by script, so it
  couldn't be confirmed that Zorin points there.

### Kinds

Entries are grouped by what people use them for: desktop, gaming (handhelds
included), server and homelab, boards (the Raspberry Pi and other
single-board computers), security and privacy, rescue and tools, Windows, and
other. An image written to a Pi's card belongs under boards even when what it
runs is a server, because that's how people look for it.

### Added 2026-11-30, check-only
- **KDE neon (User edition)**: dated folders under
  `files.kde.org/neon/images/desk/user/`, each with a `.sha256sum`, but that
  host redirects every file to a mirror, so no checksum can be read from the
  project's own site. The folder listing gives the version.

## Added 2026-12-07: the first batch from the wish list

| Entry | Source | Checksums | Notes |
|---|---|---|---|
| Linux Mint MATE | endoflife `linuxmint` | `sha256sum.txt`, as the other editions | Torrent on `www.linuxmint.com/torrents/`. |
| Manjaro KDE, GNOME | listing of `manjaro.org/products/download/x86/` | `{file}.sha256` on `download.manjaro.org` | Torrent beside the image. The same shape should make `manjaro-xfce` downloadable. |
| Solus (four editions) | listing of `getsol.us/download/` (not the folders, which hold test builds) | `{file}.sha256sum` | Torrents under `downloads.getsol.us/torrents/`. |
| TUXEDO OS | listing of `os.tuxedocomputers.com` | `checksums/{file}.sha256` | Torrent beside the image. |
| AerynOS GNOME | listing of `aerynos.com/download/` | `{file}.sha256sum` on `cdn.aerynos.dev` | Magnet link only, so no torrent. |
| Devuan netinstall, desktop | listing of `files.devuan.org/devuan_excalibur/installer-iso/SHA256SUMS.txt` | the same file | The project's torrent holds the whole release, not one image, so none is named. |
| openSUSE Leap | endoflife `opensuse` | `{file}.sha512` | endoflife.date still said 16.0 on 2026-12-07, with a 16.1 folder already on the server. |
| Bazzite KDE, GNOME, NVIDIA | github `ublue-os/bazzite` | `…-CHECKSUM` | As the Deck GNOME entry. |
| CentOS Stream 10 DVD | listing of `mirror.stream.centos.org` | `{file}.SHA256SUM` | The boot image only has a `latest` name. |
| DietPi (PC UEFI installer, Raspberry Pi 2/3/4) | github `MichaIng/DietPi` (version label) | `{file}.sha256` | Fixed names: an update is a changed checksum. |
| ShredOS (64-bit) | github `PartialVolume/shredos.x86_64` | asset digest | |

Left out the same day:

- **Torrent-only** (needs a code change and a release first): the one worth
  adding is Kali's live image, already an update-check entry, with its checksum
  in `SHA256SUMS` on `kali.download`.
- **OPNsense**: images are `.iso.bz2`, which isoshelf can't unpack.
- **Memtest86+**: the `.iso.zip` unpacks to `memtest.iso`, which isoshelf would
  not recognize afterwards.
- **Talos Linux**: its GitHub release list is over the 8 MiB isoshelf reads.
- **Proxmox Datacenter Manager** (SHA256SUMS and torrent are fine): with a
  fourth Proxmox entry, a renamed Proxmox VE disc labeled `PVE` no longer gets
  a suggestion (`internal/identify`).
- **SparkyLinux, Linux Lite** (and antiX, added in batch two): images on SourceForge or mirrors, and no
  checksum file on the project's own site was found.
- **Mageia, ZimaOS, LibreELEC, KDE Linux, Aurora, Bluefin**: one quick
  look found no download address (some pages are built by script); not looked
  at closely.
- **PCLinuxOS, Puppy, pearOS, ChromeOS Flex, Exton, HackerOS, Linuxfx,
  Umbrel**: not looked at.

## Added 2026-12-07: batch two

| Entry | Source | Checksums | Notes |
|---|---|---|---|
| Lubuntu, Ubuntu Budgie, Cinnamon, Unity, Studio, Edubuntu, Kylin (LTS) | endoflife `ubuntu`, channel `lts` | `cdimage.ubuntu.com/{flavour}/releases/{cycle}/release/SHA256SUMS` | Torrent beside each image. Ubuntu MATE has no 26.04 folder there. `family` keeps a dash (`ubuntu-cinnamon`): without it the word matches "ubuntu" and the guess for a renamed Ubuntu disc goes to the flavor. |
| Debian Live Xfce, Cinnamon, MATE, LXDE, LXQt, standard | endoflife `debian` | the live `SHA256SUMS` | Torrents in `bt-hybrid/`, as GNOME and KDE. |
| Fedora Xfce, Cinnamon, COSMIC, Budgie, Sway; Server DVD and netinst | endoflife `fedora` | `Fedora-Spins-…-CHECKSUM`, `Fedora-Server-…-CHECKSUM` | No torrent for a single image was found. |
| antiX (full, 64-bit) | listing of `antixlinux.com/download/` | the SHA-256 lines on that same page | The image comes from `ftp.gwdg.de`, a mirror that page lists. If the page's layout changes, the weekly check fails for it. Taken from the weekly pull request. |
| MiniOS (Standard) | github `minios-linux/minios-live` | asset digest | The file name carries the Debian codename it is built on. Taken from the weekly pull request. |

## Added 2026-12-07: batch three

| Entry | Source | Checksums | Notes |
|---|---|---|---|
| Trisquel, Mini, netinst | listing of `cdimage.trisquel.info/trisquel-images/` | `{file}.sha256` | Torrent beside each image. |
| XCP-ng, netinstall | listing of `updates.xcp-ng.org/isos/8.3/SHA256SUMS` | the same file | `mirrors.xcp-ng.org` redirects here. |
| NetBSD amd64 | listing of `cdn.netbsd.org/pub/NetBSD/` | `images/{version}/SHA512` | |
| Gentoo minimal | listing of `latest-install-amd64-minimal.txt` | `{file}.sha256` | Weekly builds, versioned by timestamp. |
| FreeBSD disc1, memstick | the release links on `www.freebsd.org/where/` | the release's `CHECKSUM.SHA256-…` | |
| Debian netinst ARM64, DVD-1 | endoflife `debian` | `SHA256SUMS` | Torrents in `bt-cd/`, `bt-dvd/`. |
| Ubuntu Desktop and Server ARM64 | endoflife `ubuntu`, channel `lts` | `cdimage.ubuntu.com/ubuntu/releases/{cycle}/release/SHA256SUMS` | The torrents answer only under `/releases/`. |
| Fedora Silverblue, Kinoite, Everything | endoflife `fedora` | each folder's `CHECKSUM` | Fedora 45 renamed Silverblue's and Kinoite's `-ostree-` ISOs to `-Installer-`; a 44 file with the old name isn't recognized. |
| Rocky and Alma boot, DVD | endoflife | `CHECKSUM` | Rocky's torrents carry dated file names, Alma's holds the whole set, so none is named. |

Left out the same day:

- **Grml**: `download.grml.org` sends the checksum to a third-party mirror.
- **IPFire**: no checksum file found beside its images.
- **OpenBSD**: the file is `install80.iso`, which doesn't match the version
  `8.0` any source gives.

## Added 2026-12-07: rescue tools

| Entry | Source | Checksums | Notes |
|---|---|---|---|
| Ventoy LiveCD | github `ventoy/Ventoy` | asset digest | |
| Tsurugi Linux, Acquire | listing of `tsurugi-linux.org/signed_hashes.sha512` | the same file | The image comes from `ftp.nluug.nl`, a mirror the project's mirror page lists. |
| Finnix, Foxclone, Grml, Plop Linux | listing of the project's own page | none | Update check only: no checksum on the project's own site that isoshelf can use. |
| CAINE, Rescatux, Boot-Repair-Disk, iPXE | manual | none | |
| HDAT2 | manual | none | Its site does not answer GitHub's runners, so no update check. |
| Super Grub2 Disk | manual | none | Its SourceForge feed doesn't always list the disc, so no update check. |
| DBAN, Redo Backup | manual | none | No longer developed; file names from SourceForge. |

Left out the same day: **Memtest86+, MemTest86, FreeDOS, Plop Boot Manager,
rEFInd, the offline NT password editor** (published only as `.zip`, which a
Ventoy or Proxmox folder doesn't list, and what is inside was not checked);
**Kaspersky Rescue Disk, KNOPPIX, Parted Magic, Ultimate Boot CD** (no current
file name could be confirmed on the project's site); **Slax** (not a repair
tool).

## Added 2026-12-07: batch four

| Entry | Source | Checksums | Notes |
|---|---|---|---|
| Fedora LXQt, MATE-Compiz, LXDE, Miracle, SoaS, KDE Mobile | endoflife `fedora` | `Fedora-Spins-…-CHECKSUM` | |
| Void musl, ARM64, Raspberry Pi | listing of the live `sha256sum.txt` | the same file | |
| Home Assistant OS Pi 3, Pi 4, Yellow | github | asset digest | |
| Raspberry Pi OS full, 32-bit | listing of the image folders | `{file}.sha256` | |
| Kali netinst, ARM64 installer | as the installer | `SHA256SUMS` | |
| Alpine ARM64 | endoflife `alpine-linux` | `{file}.sha256` | |
| Bluefin | github `ublue-os/bluefin` (version label) | `{file}-CHECKSUM` | Fixed name: an update is a changed checksum. |
| ZimaOS installer | github `IceWhaleTech/ZimaOS` | asset digest | |

Left out the same day: **Aurora, LibreELEC** (no current image address found in a
quick look), **Umbrel** (its GitHub release holds no image).

## Added 2026-12-28

| Entry | Source | Checksums | Notes |
|---|---|---|---|
| Clonezilla Live (Ubuntu-based), now downloadable | listing of `free.nchc.org.tw/clonezilla-live/alternative/stable/SHA256SUMS` | the same file | NCHC's own server, as for the stable build; no redirect. Was update-check only from SourceForge's RSS. |
| PikaOS Full, PikaOS Minimal (check-only) | listing of `pika-os.com` | none usable: see "Ruled out" | PikaOS replaced its KDE, GNOME, COSMIC, Hyprland and NVIDIA editions with these two in December 2026. The old entries stay, hidden, with a note, so files already on a drive are still named. |
| Mageia 64-bit installer (check-only) | listing of `www.mageia.org/en/downloads/` (the release-notes link) | none usable | The `.sha512` files are only on mirrors; the hash is printed on the download page, which isoshelf can't read (like SparkyLinux). Only the classic 64-bit installer for now; the Live images could follow. |

Left as they were: **pfSense CE** (`atxfiles.netgate.com` has timed out
since at least 2026-12-21; the download page now offers only Netgate's
installer, so no new address for the CE ISO was found) and **Trisquel**
(`cdimage.trisquel.info`'s certificate expired on 2026-12-23). Both keep
their recordings from before.
