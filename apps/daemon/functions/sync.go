package functions

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/inngest/inngestgo"
	"github.com/inngest/inngestgo/step"

	"desert-pickle/events"
	"desert-pickle/internal/app"
	"desert-pickle/internal/sync"
)

// RegisterSync registers the sync function with the Inngest client.
func RegisterSync(a *app.App) {
	inngestgo.CreateFunction(
		a.Inngest,
		inngestgo.FunctionOpts{
			ID:   "sync",
			Name: "Sync Apple Notes",
		},
		inngestgo.MultipleTriggers{
			inngestgo.CronTrigger(a.Config.Sync.Cron),
			inngestgo.EventTrigger(events.SyncTrigger, nil),
		},
		makeSyncHandler(a),
	)
}

func makeSyncHandler(a *app.App) func(ctx context.Context, input inngestgo.Input[events.SyncTriggerData]) (any, error) {
	return func(ctx context.Context, input inngestgo.Input[events.SyncTriggerData]) (any, error) {
		syncID := uuid.NewString()
		log := slog.With("sync_id", syncID)

		if a.DB == nil {
			log.Error("database not initialized")
			return nil, fmt.Errorf("database not initialized")
		}

		if a.Inngest == nil {
			log.Error("inngest client not initialized")
			return nil, fmt.Errorf("inngest client not initialized")
		}

		// Create an emitter that sends events as each change is processed
		emitter := func(ctx context.Context, eventType string, change any) error {
			var eventName string
			var eventData any

			switch eventType {
			case "created", "updated", "deleted":
				noteChange, ok := change.(sync.NoteChange)
				if !ok {
					return fmt.Errorf("invalid change type for %s event", eventType)
				}
				switch eventType {
				case "created":
					eventName = events.NoteCreated
				case "updated":
					eventName = events.NoteUpdated
				case "deleted":
					eventName = events.NoteDeleted
				}

					eventData = events.NoteEventData{
					NoteID:   noteChange.ID,
					Title:    noteChange.Title,
					FolderID: noteChange.FolderID,
					SyncID:   syncID,
				}
			case "attachment_created", "attachment_updated", "attachment_deleted":
				attachChange, ok := change.(sync.AttachmentChange)
				if !ok {
					return fmt.Errorf("invalid change type for %s event", eventType)
				}
				switch eventType {
				case "attachment_created":
					eventName = events.AttachmentCreated
				case "attachment_updated":
					eventName = events.AttachmentUpdated
				case "attachment_deleted":
					eventName = events.AttachmentDeleted
				}
				eventData = events.AttachmentEventData{
					AttachmentID: attachChange.ID,
					NoteID:       attachChange.NoteID,
					Filename:     attachChange.Filename,
					ManagedPath:  attachChange.ManagedPath,
					SyncID:       syncID,
				}
			default:
				return fmt.Errorf("unknown event type: %s", eventType)
			}

			log.Info("emitting event", "type", eventName, "data", eventData)

			_, err := a.Inngest.Send(ctx, map[string]any{
				"name": eventName,
				"data": eventData,
			})
			if err != nil {
				log.Error("failed to send event", "type", eventName, "error", err)
			}
			return err
		}

		// Run the sync as a single step - events are emitted as we go
		result, err := step.Run(ctx, "sync-notes", func(ctx context.Context) (*sync.Result, error) {
			return sync.Run(ctx, a.DB, a.FileStore, syncID, emitter)
		})
		if err != nil {
			log.Error("sync failed", "error", err)
			return nil, err
		}

		// Return minimal summary
		return map[string]any{
			"sync_id":             syncID,
			"created":             result.NotesCreated,
			"updated":             result.NotesUpdated,
			"deleted":             result.NotesDeleted,
			"attachments_created": result.AttachmentsCreated,
			"attachments_updated": result.AttachmentsUpdated,
			"attachments_deleted": result.AttachmentsDeleted,
		}, nil
	}
}
