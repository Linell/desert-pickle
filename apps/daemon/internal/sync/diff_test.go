package sync

import (
	"testing"
	"time"

	"desert-pickle/internal/notes"
	"desert-pickle/internal/store"
)

func TestComputeDiff(t *testing.T) {
	now := time.Now().UTC()
	earlier := now.Add(-1 * time.Hour)
	later := now.Add(1 * time.Hour)

	tests := []struct {
		name         string
		manifest     []notes.ManifestEntry
		dbManifests  []store.NoteManifest
		wantToFetch  int
		wantDeleted  int
		wantFetchIDs []string
		wantDelIDs   []string
	}{
		{
			name:         "empty inputs",
			manifest:     nil,
			dbManifests:  nil,
			wantToFetch:  0,
			wantDeleted:  0,
			wantFetchIDs: nil,
			wantDelIDs:   nil,
		},
		{
			name: "new note in manifest",
			manifest: []notes.ManifestEntry{
				{ID: "note1", ModifiedAt: now},
			},
			dbManifests:  nil,
			wantToFetch:  1,
			wantDeleted:  0,
			wantFetchIDs: []string{"note1"},
			wantDelIDs:   nil,
		},
		{
			name:     "deleted note (in DB, not in manifest)",
			manifest: nil,
			dbManifests: []store.NoteManifest{
				{ID: "note1", ModifiedAt: now, DeletedAt: nil},
			},
			wantToFetch:  0,
			wantDeleted:  1,
			wantFetchIDs: nil,
			wantDelIDs:   []string{"note1"},
		},
		{
			name: "updated note (manifest has later ModifiedAt)",
			manifest: []notes.ManifestEntry{
				{ID: "note1", ModifiedAt: later},
			},
			dbManifests: []store.NoteManifest{
				{ID: "note1", ModifiedAt: earlier, DeletedAt: nil},
			},
			wantToFetch:  1,
			wantDeleted:  0,
			wantFetchIDs: []string{"note1"},
			wantDelIDs:   nil,
		},
		{
			name: "unchanged note (same ModifiedAt)",
			manifest: []notes.ManifestEntry{
				{ID: "note1", ModifiedAt: now},
			},
			dbManifests: []store.NoteManifest{
				{ID: "note1", ModifiedAt: now, DeletedAt: nil},
			},
			wantToFetch:  0,
			wantDeleted:  0,
			wantFetchIDs: nil,
			wantDelIDs:   nil,
		},
		{
			name: "ignore already-deleted notes in DB",
			manifest: []notes.ManifestEntry{
				{ID: "note2", ModifiedAt: now},
			},
			dbManifests: []store.NoteManifest{
				{ID: "note1", ModifiedAt: now, DeletedAt: &now}, // already deleted
			},
			wantToFetch:  1,
			wantDeleted:  0,
			wantFetchIDs: []string{"note2"},
			wantDelIDs:   nil,
		},
		{
			name: "mixed scenario",
			manifest: []notes.ManifestEntry{
				{ID: "new1", ModifiedAt: now},
				{ID: "existing", ModifiedAt: later},
				{ID: "unchanged", ModifiedAt: now},
			},
			dbManifests: []store.NoteManifest{
				{ID: "existing", ModifiedAt: earlier, DeletedAt: nil},
				{ID: "unchanged", ModifiedAt: now, DeletedAt: nil},
				{ID: "deleted", ModifiedAt: now, DeletedAt: nil},
			},
			wantToFetch: 2,
			wantDeleted: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diff := ComputeDiff(tt.manifest, tt.dbManifests)

			if len(diff.ToFetch) != tt.wantToFetch {
				t.Errorf("ToFetch: got %d, want %d", len(diff.ToFetch), tt.wantToFetch)
			}
			if len(diff.Deleted) != tt.wantDeleted {
				t.Errorf("Deleted: got %d, want %d", len(diff.Deleted), tt.wantDeleted)
			}

			if tt.wantFetchIDs != nil {
				for _, id := range tt.wantFetchIDs {
					if !contains(diff.ToFetch, id) {
						t.Errorf("expected %s in ToFetch", id)
					}
				}
			}

			if tt.wantDelIDs != nil {
				for _, id := range tt.wantDelIDs {
					if !contains(diff.Deleted, id) {
						t.Errorf("expected %s in Deleted", id)
					}
				}
			}
		})
	}
}

func TestComputeAttachmentDiff(t *testing.T) {
	now := time.Now().UTC()
	earlier := now.Add(-1 * time.Hour)
	later := now.Add(1 * time.Hour)

	tests := []struct {
		name       string
		existing   map[string]store.Attachment
		current    map[string]notes.Attachment
		wantCreate int
		wantUpdate int
		wantDelete int
	}{
		{
			name:       "empty inputs",
			existing:   map[string]store.Attachment{},
			current:    map[string]notes.Attachment{},
			wantCreate: 0,
			wantUpdate: 0,
			wantDelete: 0,
		},
		{
			name:     "new attachment",
			existing: map[string]store.Attachment{},
			current: map[string]notes.Attachment{
				"att1": {ID: "att1", ModifiedAt: now},
			},
			wantCreate: 1,
			wantUpdate: 0,
			wantDelete: 0,
		},
		{
			name: "deleted attachment",
			existing: map[string]store.Attachment{
				"att1": {ID: "att1", ModifiedAt: now},
			},
			current:    map[string]notes.Attachment{},
			wantCreate: 0,
			wantUpdate: 0,
			wantDelete: 1,
		},
		{
			name: "updated attachment",
			existing: map[string]store.Attachment{
				"att1": {ID: "att1", ModifiedAt: earlier},
			},
			current: map[string]notes.Attachment{
				"att1": {ID: "att1", ModifiedAt: later},
			},
			wantCreate: 0,
			wantUpdate: 1,
			wantDelete: 0,
		},
		{
			name: "unchanged attachment",
			existing: map[string]store.Attachment{
				"att1": {ID: "att1", ModifiedAt: now},
			},
			current: map[string]notes.Attachment{
				"att1": {ID: "att1", ModifiedAt: now},
			},
			wantCreate: 0,
			wantUpdate: 0,
			wantDelete: 0,
		},
		{
			name: "mixed changes",
			existing: map[string]store.Attachment{
				"keep":    {ID: "keep", ModifiedAt: now},
				"update":  {ID: "update", ModifiedAt: earlier},
				"deleted": {ID: "deleted", ModifiedAt: now},
			},
			current: map[string]notes.Attachment{
				"keep":   {ID: "keep", ModifiedAt: now},
				"update": {ID: "update", ModifiedAt: later},
				"new":    {ID: "new", ModifiedAt: now},
			},
			wantCreate: 1,
			wantUpdate: 1,
			wantDelete: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			diff := ComputeAttachmentDiff(tt.existing, tt.current)

			if len(diff.ToCreate) != tt.wantCreate {
				t.Errorf("ToCreate: got %d, want %d", len(diff.ToCreate), tt.wantCreate)
			}
			if len(diff.ToUpdate) != tt.wantUpdate {
				t.Errorf("ToUpdate: got %d, want %d", len(diff.ToUpdate), tt.wantUpdate)
			}
			if len(diff.ToDelete) != tt.wantDelete {
				t.Errorf("ToDelete: got %d, want %d", len(diff.ToDelete), tt.wantDelete)
			}
		})
	}
}

func TestBuildExistingNoteIDSet(t *testing.T) {
	now := time.Now().UTC()

	tests := []struct {
		name      string
		manifests []store.NoteManifest
		wantIDs   []string
		wantMiss  []string
	}{
		{
			name:      "empty input",
			manifests: nil,
			wantIDs:   nil,
			wantMiss:  nil,
		},
		{
			name: "active notes only",
			manifests: []store.NoteManifest{
				{ID: "active1", DeletedAt: nil},
				{ID: "active2", DeletedAt: nil},
			},
			wantIDs:  []string{"active1", "active2"},
			wantMiss: nil,
		},
		{
			name: "filters out deleted notes",
			manifests: []store.NoteManifest{
				{ID: "active", DeletedAt: nil},
				{ID: "deleted", DeletedAt: &now},
			},
			wantIDs:  []string{"active"},
			wantMiss: []string{"deleted"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildExistingNoteIDSet(tt.manifests)

			for _, id := range tt.wantIDs {
				if !result[id] {
					t.Errorf("expected %s to be in set", id)
				}
			}

			for _, id := range tt.wantMiss {
				if result[id] {
					t.Errorf("expected %s to NOT be in set", id)
				}
			}
		})
	}
}

func TestBuildExistingAttachmentMap(t *testing.T) {
	attachments := []store.Attachment{
		{ID: "att1", Name: "file1.png"},
		{ID: "att2", Name: "file2.pdf"},
	}

	result := BuildExistingAttachmentMap(attachments)

	if len(result) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(result))
	}

	if result["att1"].Name != "file1.png" {
		t.Errorf("att1 name mismatch")
	}
	if result["att2"].Name != "file2.pdf" {
		t.Errorf("att2 name mismatch")
	}
}

func TestBuildCurrentAttachmentMap(t *testing.T) {
	attachments := []notes.Attachment{
		{ID: "att1", Name: "file1.png"},
		{ID: "att2", Name: "file2.pdf"},
	}

	result := BuildCurrentAttachmentMap(attachments)

	if len(result) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(result))
	}

	if result["att1"].Name != "file1.png" {
		t.Errorf("att1 name mismatch")
	}
	if result["att2"].Name != "file2.pdf" {
		t.Errorf("att2 name mismatch")
	}
}

func TestToStoreNote(t *testing.T) {
	now := time.Now().UTC()
	created := now.Add(-24 * time.Hour)
	modified := now.Add(-1 * time.Hour)

	note := notes.Note{
		ID:                "x-coredata://123",
		Title:             "Test Note",
		BodyHTML:          "<div>Hello</div>",
		BodyPlain:         "Hello",
		FolderID:          "folder1",
		FolderName:        "My Folder",
		Account:           "iCloud",
		CreatedAt:         created,
		ModifiedAt:        modified,
		Shared:            true,
		PasswordProtected: false,
		Locked:            false,
		Attachments: []notes.Attachment{
			{ID: "att1"},
			{ID: "att2"},
		},
	}

	result := ToStoreNote(note, now)

	if result.ID != note.ID {
		t.Errorf("ID mismatch: got %s, want %s", result.ID, note.ID)
	}
	if result.Title != note.Title {
		t.Errorf("Title mismatch")
	}
	if result.BodyHTML != note.BodyHTML {
		t.Errorf("BodyHTML mismatch")
	}
	if result.SyncedAt != now {
		t.Errorf("SyncedAt should be %v, got %v", now, result.SyncedAt)
	}
	if result.ContentHash == "" {
		t.Errorf("ContentHash should not be empty")
	}
	if !result.Shared {
		t.Errorf("Shared should be true")
	}
}

func TestToStoreAttachment(t *testing.T) {
	now := time.Now().UTC()
	created := now.Add(-24 * time.Hour)
	modified := now.Add(-1 * time.Hour)

	attachment := notes.Attachment{
		ID:         "att123",
		Name:       "image.png",
		ContentID:  "content123",
		FilePath:   "/path/to/source.png",
		URL:        "file:///path",
		CreatedAt:  created,
		ModifiedAt: modified,
	}

	result := ToStoreAttachment(attachment, "note123", "/managed/path.png", "image/png", 1024, now)

	if result.ID != attachment.ID {
		t.Errorf("ID mismatch")
	}
	if result.NoteID != "note123" {
		t.Errorf("NoteID mismatch")
	}
	if result.Name != attachment.Name {
		t.Errorf("Name mismatch")
	}
	if result.ManagedPath != "/managed/path.png" {
		t.Errorf("ManagedPath mismatch")
	}
	if result.MimeType != "image/png" {
		t.Errorf("MimeType mismatch")
	}
	if result.Size != 1024 {
		t.Errorf("Size mismatch")
	}
	if result.SyncedAt != now {
		t.Errorf("SyncedAt mismatch")
	}
}
