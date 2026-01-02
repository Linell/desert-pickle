package functions

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/inngest/inngestgo"
	"github.com/inngest/inngestgo/step"

	"desert-pickle/events"
	"desert-pickle/internal/app"
	"desert-pickle/internal/notes"
	"desert-pickle/internal/store"
)

// RegisterWriteHandlers registers the write action handlers with the Inngest client.
func RegisterWriteHandlers(a *app.App) {
	registerNoteCreate(a)
	registerNoteUpdate(a)
}

func registerNoteCreate(a *app.App) {
	inngestgo.CreateFunction(
		a.Inngest,
		inngestgo.FunctionOpts{
			ID:   "write-note-create",
			Name: "Create Note",
		},
		inngestgo.EventTrigger(events.NoteCreate, nil),
		func(ctx context.Context, input inngestgo.Input[events.NoteCreateData]) (any, error) {
			data := input.Event.Data

			// Use config defaults if not specified in event
			folder := data.Folder
			if folder == "" {
				folder = a.Config.Write.DefaultFolder
			}
			account := data.Account
			if account == "" {
				account = a.Config.Write.DefaultAccount
			}

			log := slog.With("title", data.Title, "folder", folder, "account", account)
			log.Info("creating note")

			// Execute AppleScript to create the note
			_, err := step.Run(ctx, "create-note", func(ctx context.Context) (bool, error) {
				return true, notes.CreateNote(ctx, data.Title, data.BodyHTML, folder, account)
			})

			// Log the write operation
			logWrite(ctx, a.DB, store.WriteLog{
				Timestamp: time.Now().UTC(),
				Operation: "create",
				NoteTitle: data.Title,
				Folder:    folder,
				BodyHash:  store.HashBody(data.BodyHTML),
				Error:     errString(err),
			})

			if err != nil {
				log.Error("failed to create note", "error", err)
				return nil, err
			}

			log.Info("note created successfully")
			return map[string]any{"status": "created", "title": data.Title}, nil
		},
	)
}

func registerNoteUpdate(a *app.App) {
	inngestgo.CreateFunction(
		a.Inngest,
		inngestgo.FunctionOpts{
			ID:   "write-note-update",
			Name: "Update Note",
		},
		inngestgo.EventTrigger(events.NoteUpdate, nil),
		func(ctx context.Context, input inngestgo.Input[events.NoteUpdateData]) (any, error) {
			data := input.Event.Data

			mode := notes.UpdateMode(data.Mode)
			if mode != notes.ModeReplace && mode != notes.ModeAppend {
				return nil, fmt.Errorf("invalid mode: %s (must be 'replace' or 'append')", data.Mode)
			}

			// Use config default for separator if not specified in event
			separator := data.Separator
			if separator == "" && mode == notes.ModeAppend {
				separator = a.Config.Write.AppendSeparator
			}

			// Check max append size guardrail
			if mode == notes.ModeAppend && a.Config.Write.MaxAppendBytes > 0 {
				if len(data.BodyHTML) > a.Config.Write.MaxAppendBytes {
					return nil, fmt.Errorf("append content exceeds max size: %d > %d bytes",
						len(data.BodyHTML), a.Config.Write.MaxAppendBytes)
				}
			}

			log := slog.With("note_id", data.NoteID, "mode", data.Mode)
			log.Info("updating note")

			// Execute AppleScript to update the note
			_, err := step.Run(ctx, "update-note", func(ctx context.Context) (bool, error) {
				return true, notes.UpdateNote(ctx, data.NoteID, data.BodyHTML, mode, separator)
			})

			// Log the write operation
			logWrite(ctx, a.DB, store.WriteLog{
				Timestamp: time.Now().UTC(),
				Operation: "update",
				NoteID:    data.NoteID,
				BodyHash:  store.HashBody(data.BodyHTML),
				Mode:      data.Mode,
				Error:     errString(err),
			})

			if err != nil {
				log.Error("failed to update note", "error", err)
				return nil, err
			}

			log.Info("note updated successfully")
			return map[string]any{"status": "updated", "note_id": data.NoteID}, nil
		},
	)
}

func logWrite(ctx context.Context, db *store.DB, log store.WriteLog) {
	if db == nil {
		slog.Warn("database not initialized, skipping write log")
		return
	}
	if _, err := db.LogWrite(ctx, log); err != nil {
		slog.Error("failed to log write operation", "error", err)
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
