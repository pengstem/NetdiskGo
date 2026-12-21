package remote

import (
	"path"
	"strings"
)

// Relocation is shared by the folder picker and both file managers.
type Relocation bool

const (
	Move Relocation = false
	Copy Relocation = true
)

func (op Relocation) Method() string {
	if op == Copy {
		return "copy"
	}
	return "move"
}

func (op Relocation) Label() string {
	if op == Copy {
		return "复制"
	}
	return "移动"
}

func (op Relocation) Allows(src, dir string) bool {
	return src != dir && !strings.HasPrefix(dir, src+"/") && (op == Copy || path.Dir(src) != dir)
}
