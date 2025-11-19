package bubbletea_model

import (
	"fmt"
)

type ErrEntryDirCopyFailed struct {
	path string
	err  error
}

func (e ErrEntryDirCopyFailed) Error() string {
	return fmt.Sprintf("Skip File '%s': '%s'", e.path, e.err)
}
