//go:build !windows

package spec

import (
	"testing"

	"github.com/mackerelio/mackerel-client-go"

	"github.com/mackerelio/mackerel-agent/util"
)

func TestFilesystemGenerate(t *testing.T) {
	g := &FilesystemGenerator{}

	result, err := g.Generate()
	if err != nil {
		t.Skipf("Generate() failed: %s", err)
	}

	_, resultTypeOk := result.(mackerel.FileSystem)
	if !resultTypeOk {
		t.Errorf("Return type of Generate() shuold be mackerel.FileSystem")
	}
}

func mountOf(t *testing.T, fs mackerel.FileSystem, name string) string {
	t.Helper()
	entry, ok := fs[name].(map[string]any)
	if !ok {
		t.Fatalf("filesystem %q should be in the spec: %#v", name, fs)
	}
	mount, ok := entry["mount"].(string)
	if !ok {
		t.Fatalf("mount of filesystem %q should be a string: %#v", name, entry)
	}
	return mount
}

func TestFilesystemSpecDuplicatedDeviceName(t *testing.T) {
	// btrfs subvolumes and tmpfs are reported with the same device name.
	filesystems := []*util.DfStat{
		{Name: "tmpfs", Blocks: 400, Used: 4, Available: 396, Capacity: 1, Mounted: "/run"},
		{Name: "/dev/mapper/nixos-root", Blocks: 1000, Used: 500, Available: 500, Capacity: 50, Mounted: "/"},
		{Name: "tmpfs", Blocks: 800, Used: 0, Available: 800, Capacity: 0, Mounted: "/dev/shm"},
		{Name: "/dev/mapper/nixos-root", Blocks: 1000, Used: 500, Available: 500, Capacity: 50, Mounted: "/var/log"},
		{Name: "/dev/mapper/nixos-root", Blocks: 1000, Used: 500, Available: 500, Capacity: 50, Mounted: "/nix/store"},
		{Name: "/dev/nvme0n1p1", Blocks: 200, Used: 20, Available: 180, Capacity: 10, Mounted: "/boot"},
		{Name: "/dev/mapper/nixos-root", Blocks: 1000, Used: 500, Available: 500, Capacity: 50, Mounted: "/tmp"},
		{Name: "/dev/mapper/nixos-root", Blocks: 1000, Used: 500, Available: 500, Capacity: 50, Mounted: "/var/tmp"},
		{Name: "tmpfs", Blocks: 100, Used: 0, Available: 100, Capacity: 0, Mounted: "/run/systemd/nspawn/unix-export/foo"},
	}

	result := filesystemSpec(filesystems)

	if len(result) != 3 {
		t.Errorf("spec should have an entry per device name: %#v", result)
	}
	expectedMounts := map[string]string{
		"/dev/mapper/nixos-root": "/",
		"tmpfs":                  "/run",
		"/dev/nvme0n1p1":         "/boot",
	}
	for name, expected := range expectedMounts {
		if mount := mountOf(t, result, name); mount != expected {
			t.Errorf("mount of %q should be %q but got %q", name, expected, mount)
		}
	}

	// The other values should come from the same line as the mount point.
	tmpfs := result["tmpfs"].(map[string]any)
	if tmpfs["kb_size"] != uint64(400) {
		t.Errorf("kb_size of tmpfs should be that of /run but got %v", tmpfs["kb_size"])
	}
	if tmpfs["percent_used"] != "1%" {
		t.Errorf("percent_used of tmpfs should be that of /run but got %v", tmpfs["percent_used"])
	}
}

func TestFilesystemSpecDoesNotDependOnOrder(t *testing.T) {
	forward := []*util.DfStat{
		{Name: "tmpfs", Mounted: "/run"},
		{Name: "tmpfs", Mounted: "/tmp"},
		{Name: "tmpfs", Mounted: "/dev/shm"},
	}
	backward := []*util.DfStat{forward[2], forward[1], forward[0]}

	for _, filesystems := range [][]*util.DfStat{forward, backward} {
		if mount := mountOf(t, filesystemSpec(filesystems), "tmpfs"); mount != "/run" {
			t.Errorf("mount of tmpfs should be /run but got %q", mount)
		}
	}
}
