package integration

import (
	"github.com/ryanmccool/static-comics/integration/anilist"
	"github.com/ryanmccool/static-comics/source"
)

// Integrator is the interface that wraps the basic integration methods.
type Integrator interface {
	// MarkRead marks a chapter as read
	MarkRead(chapter *source.Chapter) error
}

var (
	Anilist Integrator = anilist.New()
)
