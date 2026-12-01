package domain

import (
	"time"

	lisette "github.com/ivov/lisette/prelude"
)

type ProcessSnapshot struct {
	Done      bool
	Error     lisette.Option[string]
	StartedAt time.Time
}
