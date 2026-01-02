package app

import (
	"github.com/inngest/inngestgo"

	"desert-pickle/config"
	"desert-pickle/internal/files"
	"desert-pickle/internal/store"
)

// App holds application dependencies.
type App struct {
	Config    *config.Config
	DB        *store.DB
	FileStore *files.Store
	Inngest   inngestgo.Client
}

// New creates a new App with the given dependencies.
func New(cfg *config.Config, db *store.DB, fs *files.Store, client inngestgo.Client) *App {
	return &App{
		Config:    cfg,
		DB:        db,
		FileStore: fs,
		Inngest:   client,
	}
}
