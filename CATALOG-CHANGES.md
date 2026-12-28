# Catalog changes

The list of images isoshelf knows updates itself from this repository, separately
from isoshelf itself — so new images arrive without a new release. This is what
changed in that list, and when. For changes to isoshelf itself, see
[CHANGELOG.md](CHANGELOG.md).

Every image here was checked against the project's own site before it went in.
Something missing? [Ask for it](https://github.com/ZachCurry13/isoshelf/issues/new?template=missing-image.yml);
requests are looked at every Monday.

## 2026-12-28

### Added (revision 2026122801)
- **PikaOS Full** and **PikaOS Minimal**, the two editions PikaOS now builds.
  isoshelf tells you when a new one is out and links to the download page.
- **Mageia** (the 64-bit installer), update check and link to the download
  page.

### Changed
- **Clonezilla Live (Ubuntu-based)** now downloads, checked against the
  SHA-256 on Clonezilla's own server (NCHC), like the stable build.
- PikaOS's older **KDE, GNOME, COSMIC, Hyprland and NVIDIA** editions are no
  longer listed under Add images. A copy you already have is still
  recognized, with a note saying Full and Minimal replaced it.
- Newer versions picked up from each project's site, among them Linux Mint 27,
  MX Linux 25.4 and a new Bazzite build.

### Not fixed yet
- **pfSense CE**: Netgate's file server has not answered since at least
  2026-12-21, so the update check for it fails. Nothing else was changed.
- **Trisquel**: its download server's certificate expired on 2026-12-23, so
  isoshelf refuses to talk to it until Trisquel renews it.

## 2026-12-14

### Changed (revision 2026121401)
- Nothing was added this week. Clonezilla's alternative build moved on to
  `20261203`, and the other answers from each project's site were refreshed.
  Every image in the list still answered the live check.

## 2026-12-07

### Changed (revision 2026120708)
- The discontinued **Nobara (Official), (GNOME) and (KDE)** are no longer
  listed under Add images. A copy you already have is still recognized, with a
  note saying Nobara Desktop replaced it.

### Added: 22 more images (revision 2026120707)
- **Desktop:** Bluefin; Fedora LXQt, MATE-Compiz, LXDE, Miracle, Sugar on a
  Stick and KDE Mobile; Void Linux with musl (base and Xfce) and for ARM64.
- **Boards:** Raspberry Pi OS full (64-bit) and 32-bit (desktop and Lite), Void
  Linux for Raspberry Pi, Home Assistant OS for Raspberry Pi 3, 4 and Yellow.
- **Server:** ZimaOS, Alpine Linux for ARM64 (standard and virtual).
- **Security:** Kali netinst and the Kali installer for ARM64.

### Added: 16 rescue and security tools (revision 2026120706)
- **Downloads and verifies:** Ventoy LiveCD, Tsurugi Linux and Tsurugi Acquire.
- **Says when there is a newer one:** Finnix, Foxclone, Grml (full and small)
  and Plop Linux.
- **Recognizes and links to:** CAINE, HDAT2, Super Grub2 Disk, Rescatux,
  Boot-Repair-Disk, iPXE, DBAN and Redo Backup and Recovery.

DBAN and Redo Backup are no longer developed, and say so.

### Added: 20 more images (revision 2026120705)
- **Desktop:** Trisquel (full, Mini and netinst), Gentoo (minimal install),
  Debian netinst for ARM64 and the Debian DVD, Ubuntu Desktop for ARM64, and
  Fedora Silverblue, Kinoite and Everything (netinst).
- **Server:** XCP-ng (and netinstall), NetBSD, FreeBSD disc1 and memory stick,
  Ubuntu Server for ARM64, and the boot and DVD images of Rocky Linux and
  AlmaLinux.

Trisquel, Debian and the ARM64 Ubuntu images name their official torrents.

### Added: 22 more images (revision 2026120704)
- **Ubuntu flavors (LTS):** Lubuntu, Ubuntu Budgie, Cinnamon, Unity, Studio,
  Edubuntu and Ubuntu Kylin.
- **Debian Live:** Xfce, Cinnamon, MATE, LXDE, LXQt, and the one with no desktop.
- **Fedora:** Xfce, Cinnamon, COSMIC, Budgie and Sway, and Fedora Server (DVD
  and netinst).
- **antiX** (full, 64-bit) and **MiniOS** (Standard).

The Ubuntu flavors and Debian Live editions name their official torrents.

### Added: 20 images (revision 2026120703)
- **Desktop:** Linux Mint MATE, Manjaro KDE Plasma and GNOME, Solus (Plasma,
  GNOME, Budgie and Xfce), TUXEDO OS, AerynOS (GNOME), Devuan (netinstall and
  desktop), openSUSE Leap (offline installer).
- **Gaming:** Bazzite KDE, GNOME, and the NVIDIA builds of both.
- **Server and boards:** CentOS Stream 10 (DVD), DietPi (PC installer for UEFI,
  and Raspberry Pi 2, 3 and 4).
- **Rescue and tools:** ShredOS.

Linux Mint MATE, Manjaro, Solus, TUXEDO OS and openSUSE Leap also name the
project's official torrent. The size hints of Parrot (Home and Security), Rocky
Linux and Raspberry Pi OS (desktop) were measured again.

### Changed: Nobara
Nobara now publishes one **Desktop** image, which is added. The Official (KDE),
GNOME and KDE editions are no longer on its download page, so they are links
only now, with a note saying so; files you already have are still recognized.

### Added: official torrents
Ubuntu Desktop, Ubuntu Server, Kubuntu, Xubuntu, Debian netinst and Debian live
(GNOME and KDE) now name the torrent their project publishes, so isoshelf can
send them to qBittorrent. A copy of isoshelf older than v0.19.0 refuses this
catalog and keeps the one it already has: update to get new images again.

## 2026-11-30

### Added
- **KDE neon (User edition)** (revision 2026113001), update-check only. The
  newest build is read from KDE's own folder listing. It isn't downloadable
  because files.kde.org sends every download, its checksum file included, to a
  mirror, and checksums must come from the project's own site.

### Changed
- Routine refresh: the live check found no problems; the recorded answers moved
  on to the newest CachyOS, Clonezilla, Bazzite, AnduinOS, openSUSE
  Tumbleweed, Pop!_OS and Raspberry Pi OS builds.

## 2026-11-13

### Added
- **Nobara (KDE)**, the plain KDE edition next to the Official one, which is
  Nobara's own customised KDE (revision 2026111302). Downloads, checked against
  the checksum file Nobara publishes beside it.

### Fixed
- **FreeBSD bootonly** (64-bit) said it couldn't find its checksum (revision
  2026111301). FreeBSD's download folder already holds 15.2, which is still a
  beta and has no release files in it, and isoshelf took the highest number it
  saw. Both FreeBSD entries now read the project's own "Get FreeBSD" page,
  which links only what is released: 15.1 for 64-bit, 14.5 for 32-bit.
- **Omarchy** stopped being found when its file gained `-x86` in the name
  (`omarchy-4.5.0-x86.iso`; an ARM image now sits beside it). isoshelf looks
  for the new name, and still recognises the older `omarchy-4.0.x.iso` files
  already on a drive, so they show an update.


### Added
- **AnduinOS** now downloads (revision 2026110303). Its checksum is a bare line
  with no file name, so isoshelf takes the name from the pattern (isoshelf
  v0.9.2 and later; older copies keep showing it as a check-only entry).
- **BigLinux** now downloads, in three entries, one for each kernel the project
  publishes (Linux 6.12, 6.18 and 7.2). The checksum is an MD5 from BigLinux's
  own site: it catches a broken download but not a changed one, so isoshelf
  checks it, never calls it verified, and never lets it replace anything.
- **PikaOS KDE** downloads the same way. The project's other editions (GNOME,
  COSMIC, Hyprland and the NVIDIA ones) stay one entry that checks for
  updates and links to the download, because the project's server won't hand
  their checksums to a program.

### Changed
- **PikaOS KDE** is a check-only entry again, like the project's other
  editions: PikaOS's server started refusing the checksum file to GitHub's
  check runners, so it can no longer be checked before it goes in. A copy that
  already downloaded it keeps the file.
- The six Ubuntu entries, the three Windows ones, NiceHash OS and AtlasOS show
  the plain disc instead of initials.
- **Logos by each project's own rules** (revision 2026110302). Of the 28
  projects whose logo isoshelf showed, only three publish a policy that
  clearly lets a program like this show it to refer to the project: Debian
  (its open-use logo), Arch Linux (non-commercial use that refers to the real
  Arch) and NixOS (CC BY 4.0). The other 25 now show a plain disc, because
  their policy asks for permission, bans changing the logo (and isoshelf
  draws it in one colour), or says nothing at all. Nothing is lost but the
  picture; if a project tells us it is happy with its logo, it goes back.
- **Fedora** (Workstation and KDE) follows its newest release by itself. Until
  now the release number was written into the catalog and had to be raised by
  hand when Fedora 45 came out. A copy that already has a Fedora image now
  sees its version as the release (`44`), not the build (`44-1.7`).
- **AtlasOS** is still recognized if you have its file, but no longer offered
  under Add images: the project moved from handing out modified Windows images
  to a playbook you apply to your own Windows.
- **Download sizes** brought up to date for Arch (its ISO is about 20% smaller
  than it was), openSUSE Tumbleweed and the two Home Assistant OS images.
- **PikaOS** is no longer one entry for every edition: an update downloads one
  particular file, so each edition that downloads has its own.


## 2026-10-26

### Added
- **Void Linux (Xfce and base)**, from the wish list: downloads and checks
  against the checksum file Void publishes on its own servers.
- **elementary OS**, from the wish list: isoshelf recognizes its files and
  links to the download page. Downloading waits on the project publishing a
  checksum at a fixed address.

### Changed
- **Download sizes** brought up to date for Kali (both editions), Omarchy,
  Nobara (all four editions), Alpine (Virt and Extended), Raspberry Pi OS Lite
  and desktop, Bazzite Deck and openSUSE Tumbleweed.


## 2026-10-05

### Added
- **Nobara (Steam HTPC)**, asked for in #79: downloads and checks like the
  other Nobara editions.
- **AnduinOS, PikaOS and BigLinux**, from the wish list. For now isoshelf
  recognizes their files and says when a new version is out, and links to
  each project's download page; downloading them for you waits on how their
  checksums are published.

### Changed
- **Download sizes** brought up to date for Parrot (Home and Security),
  Qubes, Arch and openSUSE Tumbleweed.

## 2026-09-29

### Changed
- **No Ubuntu, Windows, AtlasOS or NiceHash logos, for now.** A project
  being open source doesn't make its logo free to use, and these are the
  ones whose rules are strict or unclear. Their images show their initials
  instead, as any image without a logo always has, until a plain disc takes
  their place in a later isoshelf. The other logos will be checked against
  each project's own rules the same way.
- **MX Linux Xfce (32-bit)** now says where to find its file on the download
  page: "The 32-bit ISO is MX-23.6_386.iso, in that version's Xfce folder."
  Shown in the image's details, above the links.
- **Download sizes brought up to date** for Bazzite Deck, openSUSE
  Tumbleweed, Clonezilla and Nobara, from the files as they are published
  today.

## 2026-09-23

### Fixed
- **MX Linux Xfce (32-bit)** said an update was waiting and gave no way to
  find it. The update is real - MX 23.6 has a 32-bit ISO - but the link went
  to MX's download page, which now shows only MX 25, and that has no 32-bit
  ISO. The link now goes to the folder that holds it. The newer file is also
  called `MX-23.6_386.iso` rather than `_x32`, which isoshelf didn't
  recognise; it does now. Found by the maintainer.

## 2026-09-18

### Added
- **Desktop:** Omarchy, EndeavourOS, Zorin OS Core, NixOS (graphical
  installer), Kubuntu LTS, Xubuntu LTS, Linux Mint Xfce, LMDE, Debian Live
  (GNOME and KDE Plasma), Fedora Workstation, Fedora KDE Plasma, Arch Linux,
  openSUSE Tumbleweed.
- **Gaming and handhelds:** Nobara (Official, GNOME and Steam Handheld).
- **Server and homelab:** Rocky Linux, AlmaLinux, Proxmox Mail Gateway, Home
  Assistant OS for x86-64.
- **Raspberry Pi and other boards:** Raspberry Pi OS (desktop and Lite, 64-bit),
  Home Assistant OS for the Pi 5.
- **Rescue and tools:** Clonezilla Live (stable), GParted Live.

### Changed
- Two new kinds, *Gaming and handhelds* and *Raspberry Pi and other boards*.
  Bazzite and Batocera moved to gaming; the Raspberry Pi builds of Ubuntu Core
  and Pop!_OS, and Manjaro ARM, moved to boards.
- Every image isoshelf can download now says roughly how big it is.
- A few images are marked as popular, from public round-ups of what people run.
- A few carry a note worth knowing first: CentOS 7 (end of life since June
  2024), Windows 10 (out of support since October 2025), AtlasOS (an
  unofficial modification of Windows), and the Windows Insider Preview (a
  build that expires).

### Fixed
- GParted Live downloaded from a SourceForge address that serves a "your
  download is starting" page instead of the image. It uses the real one now.
- Nobara's download page moved; the catalog follows it to the new address.
- Kali Linux live now checks for updates and links to Kali's page instead of
  downloading. Kali offers its live images only as torrents, which isoshelf
  doesn't use. The Kali installer images still download as before.

## 2026-09-17

The first catalog, 60 images: the ones on the drive and the Proxmox folder
isoshelf was first built against. Ubuntu Desktop and Server, Linux Mint
Cinnamon, Debian, Pop!_OS, CachyOS, Bazzite, MX Linux, Manjaro, Alpine, Kali,
Parrot, Qubes, Tails, Proxmox VE and Backup Server, TrueNAS, FreeBSD, pfSense,
Ubuntu Core, CentOS 7, SystemRescue, Rescuezilla, Clonezilla, netboot.xyz,
Hiren's BootCD PE, Tiny Core, Q4OS, Batocera, FydeOS, EasyOS, HexOS, NiceHash
OS, AtlasOS, and Windows 10 and 11.
