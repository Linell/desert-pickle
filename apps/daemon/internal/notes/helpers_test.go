package notes

import (
	"testing"
	"time"
)

func TestEscapeForAppleScript(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple string",
			input: "hello",
			want:  `"hello"`,
		},
		{
			name:  "string with quotes",
			input: `say "hello"`,
			want:  `"say \"hello\""`,
		},
		{
			name:  "string with backslashes",
			input: `path\to\file`,
			want:  `"path\\to\\file"`,
		},
		{
			name:  "string with both",
			input: `say "hello\world"`,
			want:  `"say \"hello\\world\""`,
		},
		{
			name:  "empty string",
			input: "",
			want:  `""`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeForAppleScript(tt.input)
			if got != tt.want {
				t.Errorf("escapeForAppleScript(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseTime(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Time
	}{
		{
			name:  "valid ISO 8601",
			input: "2024-01-15T10:30:45Z",
			want:  time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC),
		},
		{
			name:  "invalid input returns zero time",
			input: "not a date",
			want:  time.Time{},
		},
		{
			name:  "empty string returns zero time",
			input: "",
			want:  time.Time{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseTime(tt.input)
			if !got.Equal(tt.want) {
				t.Errorf("parseTime(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseBool(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"true", true},
		{"false", false},
		{"TRUE", false}, // case sensitive
		{"1", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseBool(tt.input)
			if got != tt.want {
				t.Errorf("parseBool(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseNotes(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantCount  int
		wantFirst  *Note
		wantLocked bool
	}{
		{
			name:      "empty output",
			input:     "",
			wantCount: 0,
		},
		{
			name:      "whitespace only",
			input:     "   \n\n  ",
			wantCount: 0,
		},
		{
			name: "single note without attachments",
			input: "id1<<<F>>>Title<<<F>>>Folder<<<F>>>folder1<<<F>>>iCloud<<<F>>><div>body</div><<<F>>>plain text<<<F>>>2024-01-15T10:30:45Z<<<F>>>2024-01-15T11:30:45Z<<<F>>>false<<<F>>>false<<<F>>>",
			wantCount: 1,
			wantFirst: &Note{
				ID:         "id1",
				Title:      "Title",
				FolderName: "Folder",
				FolderID:   "folder1",
				Account:    "iCloud",
				BodyHTML:   "<div>body</div>",
				BodyPlain:  "plain text",
				Shared:     false,
			},
		},
		{
			name: "locked note (password protected with empty body)",
			input: "id1<<<F>>>Locked Note<<<F>>>Folder<<<F>>>folder1<<<F>>>iCloud<<<F>>><<<F>>><<<F>>>2024-01-15T10:30:45Z<<<F>>>2024-01-15T11:30:45Z<<<F>>>false<<<F>>>true<<<F>>>",
			wantCount:  1,
			wantLocked: true,
		},
		{
			name: "multiple notes",
			input: "id1<<<F>>>Title1<<<F>>>Folder<<<F>>>f1<<<F>>>iCloud<<<F>>>body1<<<F>>>plain1<<<F>>>2024-01-15T10:30:45Z<<<F>>>2024-01-15T11:30:45Z<<<F>>>false<<<F>>>false<<<F>>><<<N>>>id2<<<F>>>Title2<<<F>>>Folder<<<F>>>f2<<<F>>>iCloud<<<F>>>body2<<<F>>>plain2<<<F>>>2024-01-15T10:30:45Z<<<F>>>2024-01-15T11:30:45Z<<<F>>>true<<<F>>>false<<<F>>>",
			wantCount: 2,
		},
		{
			name:      "malformed output (wrong field count)",
			input:     "id1<<<F>>>only<<<F>>>three<<<F>>>fields",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseNotes(tt.input)

			if len(got) != tt.wantCount {
				t.Fatalf("parseNotes() returned %d notes, want %d", len(got), tt.wantCount)
			}

			if tt.wantFirst != nil && len(got) > 0 {
				if got[0].ID != tt.wantFirst.ID {
					t.Errorf("ID = %q, want %q", got[0].ID, tt.wantFirst.ID)
				}
				if got[0].Title != tt.wantFirst.Title {
					t.Errorf("Title = %q, want %q", got[0].Title, tt.wantFirst.Title)
				}
				if got[0].BodyHTML != tt.wantFirst.BodyHTML {
					t.Errorf("BodyHTML = %q, want %q", got[0].BodyHTML, tt.wantFirst.BodyHTML)
				}
			}

			if tt.wantLocked && len(got) > 0 {
				if !got[0].Locked {
					t.Errorf("expected note to be locked")
				}
			}
		})
	}
}

func TestParseAttachments(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantCount int
		wantFirst *Attachment
	}{
		{
			name:      "empty string",
			input:     "",
			wantCount: 0,
		},
		{
			name:      "single attachment",
			input:     "att1<<<A>>>file.png<<<A>>>content1<<<A>>>/path/to/file<<<A>>>file:///url<<<A>>>2024-01-15T10:30:45Z<<<A>>>2024-01-15T11:30:45Z<<<E>>>",
			wantCount: 1,
			wantFirst: &Attachment{
				ID:        "att1",
				Name:      "file.png",
				ContentID: "content1",
				FilePath:  "/path/to/file",
				URL:       "file:///url",
			},
		},
		{
			name:      "multiple attachments",
			input:     "att1<<<A>>>file1.png<<<A>>>c1<<<A>>>/p1<<<A>>>u1<<<A>>>2024-01-15T10:30:45Z<<<A>>>2024-01-15T11:30:45Z<<<E>>>att2<<<A>>>file2.pdf<<<A>>>c2<<<A>>>/p2<<<A>>>u2<<<A>>>2024-01-15T10:30:45Z<<<A>>>2024-01-15T11:30:45Z<<<E>>>",
			wantCount: 2,
		},
		{
			name:      "malformed attachment (wrong field count)",
			input:     "att1<<<A>>>only<<<A>>>three",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseAttachments(tt.input)

			if len(got) != tt.wantCount {
				t.Fatalf("parseAttachments() returned %d, want %d", len(got), tt.wantCount)
			}

			if tt.wantFirst != nil && len(got) > 0 {
				if got[0].ID != tt.wantFirst.ID {
					t.Errorf("ID = %q, want %q", got[0].ID, tt.wantFirst.ID)
				}
				if got[0].Name != tt.wantFirst.Name {
					t.Errorf("Name = %q, want %q", got[0].Name, tt.wantFirst.Name)
				}
			}
		})
	}
}

func TestParseManifest(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantCount int
		wantFirst *ManifestEntry
	}{
		{
			name:      "empty output",
			input:     "",
			wantCount: 0,
		},
		{
			name:      "single entry",
			input:     "id1<<<F>>>2024-01-15T10:30:45Z",
			wantCount: 1,
			wantFirst: &ManifestEntry{
				ID:         "id1",
				ModifiedAt: time.Date(2024, 1, 15, 10, 30, 45, 0, time.UTC),
			},
		},
		{
			name:      "multiple entries",
			input:     "id1<<<F>>>2024-01-15T10:30:45Z<<<N>>>id2<<<F>>>2024-01-16T10:30:45Z",
			wantCount: 2,
		},
		{
			name:      "malformed entry (wrong field count)",
			input:     "id1",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseManifest(tt.input)

			if len(got) != tt.wantCount {
				t.Fatalf("parseManifest() returned %d, want %d", len(got), tt.wantCount)
			}

			if tt.wantFirst != nil && len(got) > 0 {
				if got[0].ID != tt.wantFirst.ID {
					t.Errorf("ID = %q, want %q", got[0].ID, tt.wantFirst.ID)
				}
				if !got[0].ModifiedAt.Equal(tt.wantFirst.ModifiedAt) {
					t.Errorf("ModifiedAt = %v, want %v", got[0].ModifiedAt, tt.wantFirst.ModifiedAt)
				}
			}
		})
	}
}

func TestFormatIDListForAppleScript(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  string
	}{
		{
			name:  "empty list",
			input: nil,
			want:  "",
		},
		{
			name:  "single ID",
			input: []string{"id1"},
			want:  `"id1"`,
		},
		{
			name:  "multiple IDs",
			input: []string{"id1", "id2", "id3"},
			want:  `"id1", "id2", "id3"`,
		},
		{
			name:  "ID with quotes",
			input: []string{`x-coredata://123/Note/p"456`},
			want:  `"x-coredata://123/Note/p\"456"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatIDListForAppleScript(tt.input)
			if got != tt.want {
				t.Errorf("formatIDListForAppleScript() = %q, want %q", got, tt.want)
			}
		})
	}
}
