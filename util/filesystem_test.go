//go:build linux || darwin || freebsd || netbsd

package util

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCollectDfValues(t *testing.T) {
	_, err := CollectDfValues()
	if err != nil {
		t.Errorf("err should be nil but: %s", err)
	}
}

func TestCollectDfValues_ExitStatus(t *testing.T) {
	const header = "Filesystem 1024-blocks Used Available Capacity Mounted on\n"
	root := []*DfStat{
		{
			Name:      "/dev/sda1",
			Blocks:    19734388,
			Used:      16868164,
			Available: 1863772,
			Capacity:  91,
			Mounted:   "/",
		},
	}
	tests := []struct {
		name   string
		stdout string
		status string
		expect []*DfStat
	}{
		{"success", header + "/dev/sda1 19734388 16868164 1863772 91% /\n", "0", root},
		{"one unreadable filesystem", header + "/dev/sda1 19734388 16868164 1863772 91% /\n", "1", root},
		{"no filesystem", "", "1", nil},
		{"other status", header + "/dev/sda1 19734388 16868164 1863772 91% /\n", "2", nil},
		{"command not found", "", "127", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			script := "#!/bin/sh\nprintf '%s' '" + tt.stdout + "'\n" +
				"echo 'df: /mnt/bucket: Transport endpoint is not connected' >&2\n" +
				"exit " + tt.status + "\n"
			if err := os.WriteFile(filepath.Join(dir, "df"), []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

			got, err := CollectDfValues()
			if err != nil {
				t.Fatalf("err should be nil but: %s", err)
			}
			if !reflect.DeepEqual(got, tt.expect) {
				t.Errorf("CollectDfValues() = %v; want %v", got, tt.expect)
			}
		})
	}
}

func TestParseDfLines(t *testing.T) {
	dfout := `Filesystem                         1024-blocks     Used Available Capacity Mounted on
/dev/sda1                             19734388 16868164 1863772        91% /
tmpfs                                   517224        0  517224         0% /lib/init/rw
udev                                    512780       96  512684         1% /dev
tmpfs                                   517224        4  517220         1% /dev/shm
/dev/mapper/docker-000:0-000-00000    10190136   168708 9480756         2% /var/lib/docker/devicemapper/mnt/00000
/dev/dm-4                             10474496   149684 10324812        2% /var/lib/docker/devicemapper/mnt/11111
`
	expect := []*DfStat{
		{
			Name:      "/dev/sda1",
			Blocks:    19734388,
			Used:      16868164,
			Available: 1863772,
			Capacity:  91,
			Mounted:   "/",
		},
		{
			Name:      "tmpfs",
			Blocks:    517224,
			Used:      0,
			Available: 517224,
			Capacity:  0,
			Mounted:   "/lib/init/rw",
		},
		{
			Name:      "udev",
			Blocks:    512780,
			Used:      96,
			Available: 512684,
			Capacity:  1,
			Mounted:   "/dev",
		},
		{
			Name:      "tmpfs",
			Blocks:    517224,
			Used:      4,
			Available: 517220,
			Capacity:  1,
			Mounted:   "/dev/shm",
		},
	}
	ret := parseDfLines(dfout)
	if !reflect.DeepEqual(ret, expect) {
		t.Errorf("dfvalues are not expected: %#v", ret)
	}
}
