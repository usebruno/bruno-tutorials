package graph

import (
	"github.com/usebruno/bruno-doggy-daycare/internal/social"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	Repo social.Repository
}
