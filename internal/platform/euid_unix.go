//go:build !windows

package platform

import "os"

func isRoot() bool {
	return os.Geteuid() == 0
}
