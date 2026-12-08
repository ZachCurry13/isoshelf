// Package testboot starts an image in QEMU, a free program that pretends to
// be a computer, so it can be tried before it goes on a USB stick.
//
// Nothing here writes to the image: a CD image is attached read-only, a disk
// image is plugged in as a pretend USB stick laid over it (stick.go), whose
// writes are thrown away when the test ends. An empty throwaway drive lets an
// installer be tried (machine.go). There is no network unless asked for. isoshelf never
// installs QEMU; it only looks for it.
package testboot

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

var (
	// ErrNoQEMU means the program that runs the test isn't installed.
	ErrNoQEMU = errors.New("QEMU isn't installed")
	// ErrUnpack means the file is compressed: unpack it (Make bootable) first.
	ErrUnpack = errors.New("this file is compressed; unpack it first")
	// ErrKind means the file isn't something a virtual computer can start.
	ErrKind = errors.New("only .iso, .img and .raw files can be test booted")
)

// Find returns the path of QEMU's 64-bit PC program, or "" when it isn't
// installed.
func Find() string {
	name := "qemu-system-x86_64"
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	if runtime.GOOS == "windows" {
		for _, dir := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
			if dir == "" {
				continue
			}
			p := filepath.Join(dir, "qemu", name+".exe")
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

// Firmware returns a UEFI firmware file for QEMU, or "" when none is found.
// Without one the test starts the old way (BIOS), which is what a CD image
// made for older computers needs anyway.
func Firmware(qemu string) string {
	// Complete firmware images first. The "CODE" files are one half of a
	// pair, and have to be attached differently (see ArgsWith).
	list := []string{
		"/usr/share/OVMF/OVMF.fd",
		"/usr/share/edk2/x64/OVMF.4m.fd",
		"/usr/share/edk2/x64/OVMF.fd",
		"/usr/share/ovmf/OVMF.fd",
		"/usr/share/ovmf/bios.bin",
		"/usr/share/edk2/OVMF_CODE_4M.fd",
		"/usr/share/edk2/x64/OVMF_CODE.4m.fd",
		"/usr/share/OVMF/OVMF_CODE_4M.fd",
		"/usr/share/OVMF/OVMF_CODE.fd",
		"/usr/share/qemu/edk2-x86_64-code.fd",
	}
	if qemu != "" {
		list = append(list, filepath.Join(filepath.Dir(qemu), "share", "edk2-x86_64-code.fd"))
	}
	for _, p := range list {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// Options is how one test is to be run.
type Options struct {
	// Firmware is a UEFI firmware file, empty to start the old way (BIOS).
	Firmware string
	// VNC, when set, offers the screen at that address instead of opening a
	// window: "unix:/path" for a socket only this machine's isoshelf can
	// reach, or "127.0.0.1:N" for a port on this machine.
	VNC string
	// Network connects the virtual computer through this one. It can then
	// reach this computer and its network too, not only the internet.
	Network bool
	// Stick is the overlay a disk image is plugged in as (see newStick).
	Stick string
	// Disk is an empty drive for an installer to use, "" for none.
	Disk string
	// MemoryMB and CPUs size the computer; 0 is 2048 and 2.
	MemoryMB, CPUs int
}

// ArgsWith is the argument list that starts image in a virtual computer. image
// must be an absolute path to a file. A comma in a QEMU option's value ends
// it, so one in a file name is doubled.
func ArgsWith(image string, o Options) ([]string, error) {
	if !filepath.IsAbs(image) {
		return nil, fmt.Errorf("testboot: %q is not an absolute path", image)
	}
	escape := func(s string) string { return strings.ReplaceAll(s, ",", ",,") }
	var media []string
	switch strings.ToLower(filepath.Ext(image)) {
	case ".iso":
		media = []string{"-drive", "file=" + escape(image) + ",media=cdrom,readonly=on", "-boot", "d"}
	case ".img", ".raw":
		if o.Stick == "" {
			return nil, errors.New("testboot: a disk image needs its pretend stick")
		}
		media = []string{
			"-drive", "if=none,id=stick,format=qcow2,file=" + escape(o.Stick),
			"-device", "qemu-xhci,id=xhci",
			"-device", "usb-storage,bus=xhci.0,drive=stick,removable=on,bootindex=0",
		}
	case ".xz", ".gz", ".zip":
		return nil, ErrUnpack
	default:
		return nil, ErrKind
	}
	nic := "none"
	if o.Network {
		nic = "user"
	}
	firmware, vnc := o.Firmware, o.VNC
	args := []string{
		"-name", "isoshelf test: " + strings.ReplaceAll(filepath.Base(image), ",", " "),
		"-m", strconv.Itoa(cmp.Or(o.MemoryMB, 2048)), "-smp", strconv.Itoa(cmp.Or(o.CPUs, 2)), "-cpu", "max", "-nic", nic,
		// A tablet says where the pointer is, which is what a screen seen from
		// somewhere else needs; a plain mouse only says how far it moved.
		"-usb", "-device", "usb-tablet",
	}
	args = append(args, media...)
	if o.Disk != "" {
		// After a CD in the boot order: it is empty until something installs.
		args = append(args, "-drive", "format=qcow2,if=ide,index=1,file="+escape(o.Disk))
	}
	switch runtime.GOOS {
	case "linux":
		args = append(args, "-accel", "kvm", "-accel", "tcg")
	case "windows":
		args = append(args, "-accel", "whpx", "-accel", "tcg")
	}
	switch {
	case firmware == "":
	case strings.Contains(strings.ToLower(filepath.Base(firmware)), "code"):
		// Half of a pair: QEMU can't load it as a BIOS ("could not load PC
		// BIOS", #134), only as the flash chip it is.
		args = append(args, "-drive", "if=pflash,format=raw,readonly=on,file="+escape(firmware))
	default:
		args = append(args, "-bios", firmware)
	}
	if vnc != "" {
		// No window, and no way in but the screen: the console that QEMU
		// would otherwise open on its own is switched off.
		args = append(args, "-display", "none", "-vnc", escape(vnc), "-monitor", "none", "-serial", "none", "-parallel", "none")
	}
	return args, nil
}
