package initplanning

import "io/fs"

func modeOf(perm uint32) fs.FileMode { return fs.FileMode(perm) }
