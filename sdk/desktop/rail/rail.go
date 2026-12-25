// Package rail exposes the shared message navigation tick rail and filter popover.
package rail

import (
	internalrail "github.com/sailry/sailry-harness/internal/desktop/rail"
)

const (
	RailWidth  = internalrail.RailWidth
	RailHeader = internalrail.RailHeader
	MinWidth   = internalrail.MinWidth
)

type (
	Entry  = internalrail.Entry
	Source = internalrail.Source
	State  = internalrail.State
)

func New() *State { return internalrail.New() }
