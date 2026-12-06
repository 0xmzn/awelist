package cli

import (
	"github.com/0xmzn/awelist"
	"github.com/0xmzn/awelist/internal/store"
)

type Dependencies struct {
	Store    *store.FileStore
	Enricher *awelist.Enricher
}
