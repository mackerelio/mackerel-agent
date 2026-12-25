//go:build !windows

package spec

import (
	"fmt"

	"github.com/mackerelio/mackerel-client-go"

	"github.com/mackerelio/mackerel-agent/util"
)

// FilesystemGenerator generates filesystem spec.
type FilesystemGenerator struct {
}

// Generate specs of filesystems.
func (g *FilesystemGenerator) Generate() (any, error) {
	filesystems, err := util.CollectDfValues()
	if err != nil {
		return nil, err
	}
	return filesystemSpec(filesystems), nil
}

// filesystemSpec builds the filesystem spec keyed by device name.
//
// df reports the same device name on several lines when a filesystem is
// mounted more than once, e.g. btrfs subvolumes or tmpfs. Only one mount
// point can be kept per device name, so the shortest one is chosen, which
// is the root of the mount tree in the typical case (`/` rather than
// `/var/log`). Ties are broken lexicographically so that the result does
// not depend on the order of the df output.
func filesystemSpec(filesystems []*util.DfStat) mackerel.FileSystem {
	chosen := make(map[string]*util.DfStat, len(filesystems))
	for _, v := range filesystems {
		if old, ok := chosen[v.Name]; ok && !isPreferredMount(v.Mounted, old.Mounted) {
			continue
		}
		chosen[v.Name] = v
	}
	ret := make(mackerel.FileSystem, len(chosen))
	for name, v := range chosen {
		ret[name] = map[string]any{
			"kb_size":      v.Blocks,
			"kb_used":      v.Used,
			"kb_available": v.Available,
			"percent_used": fmt.Sprintf("%d%%", v.Capacity),
			"mount":        v.Mounted,
		}
	}
	return ret
}

// isPreferredMount reports whether the mount point a should be shown
// instead of b for the same device name.
func isPreferredMount(a, b string) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	return a < b
}
