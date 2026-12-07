package web

import "testing"

func TestWhyQEMUStoppedLeavesOutTheKVMNotes(t *testing.T) {
	said := "qemu-system-x86_64: -accel kvm: Could not access KVM kernel module: No such file or directory\n" +
		"qemu-system-x86_64: -accel kvm: failed to initialize kvm: No such file or directory\n" +
		"qemu-system-x86_64: falling back to tcg\n" +
		"qemu: could not load PC BIOS '/x'\n"
	if got := whyStopped(said); got != "qemu: could not load PC BIOS '/x'" {
		t.Errorf("got %q", got)
	}
}
