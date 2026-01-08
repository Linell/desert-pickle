package notes

import (
	"context"
	"fmt"
	"time"
)

// Note represents a note fetched from Apple Notes.
type Note struct {
	ID                string
	Title             string
	FolderName        string
	FolderID          string
	Account           string
	BodyHTML          string
	BodyPlain         string
	CreatedAt         time.Time
	ModifiedAt        time.Time
	Shared            bool
	PasswordProtected bool
	Locked            bool
	Attachments       []Attachment
	Tags              []string   // Extracted hashtags (e.g., ["daily", "work"])
	NoteLinks         []NoteLink // Links to other notes
}

// Attachment represents an attachment on a note.
type Attachment struct {
	ID         string
	Name       string
	ContentID  string
	FilePath   string
	URL        string
	CreatedAt  time.Time
	ModifiedAt time.Time
}

// noteExtractionCore is the AppleScript logic for extracting note data.
// It's shared between FetchAll and FetchByIDs, with the ID filtering injected.
const noteExtractionCore = `
		set noteTitle to name of n
		set noteBody to body of n
		set notePlainText to plaintext of n
		set noteShared to shared of n
		set notePasswordProtected to password protected of n

		set noteContainer to container of n
		try
			set folderName to name of noteContainer
			set folderId to id of noteContainer
		on error
			set folderName to "Unknown"
			set folderId to ""
		end try

		try
			set accountName to name of container of noteContainer
		on error
			set accountName to "Unknown"
		end try

		set noteCreated to creation date of n
		set noteModified to modification date of n
		set createdStr to my formatDate(noteCreated)
		set modifiedStr to my formatDate(noteModified)

		set attachmentsStr to ""
		repeat with a in attachments of n
			set aId to id of a
			set aName to name of a
			set aContentId to content identifier of a
			try
				set propRecord to properties of a
				set fileRef to contents of propRecord
				set aFilePath to POSIX path of fileRef
			on error
				set aFilePath to ""
			end try
			try
				set aUrl to URL of a as text
				if aUrl is "missing value" then set aUrl to ""
			on error
				set aUrl to ""
			end try
			set aCreatedStr to my formatDate(creation date of a)
			set aModifiedStr to my formatDate(modification date of a)
			set attachmentsStr to attachmentsStr & aId & "<<<A>>>" & aName & "<<<A>>>" & aContentId & "<<<A>>>" & aFilePath & "<<<A>>>" & aUrl & "<<<A>>>" & aCreatedStr & "<<<A>>>" & aModifiedStr & "<<<E>>>"
		end repeat

		set output to output & noteId & "<<<F>>>" & noteTitle & "<<<F>>>" & folderName & "<<<F>>>" & folderId & "<<<F>>>" & accountName & "<<<F>>>" & noteBody & "<<<F>>>" & notePlainText & "<<<F>>>" & createdStr & "<<<F>>>" & modifiedStr & "<<<F>>>" & noteShared & "<<<F>>>" & notePasswordProtected & "<<<F>>>" & attachmentsStr & "<<<N>>>"`

// FetchAll retrieves all notes from Apple Notes via AppleScript.
func FetchAll(ctx context.Context) ([]Note, error) {
	script := `tell application "Notes"
	set output to ""
	repeat with n in notes
		set noteId to id of n` + noteExtractionCore + `
	end repeat
	return output
end tell
` + appleScriptDateHelpers

	out, err := runAppleScript(ctx, script)
	if err != nil {
		return nil, fmt.Errorf("applescript failed: %w", err)
	}

	if out == "" {
		return nil, nil
	}

	return parseNotes(out), nil
}

// FetchByIDs retrieves specific notes by their IDs from Apple Notes.
// This is used for targeted fetching after manifest comparison.
func FetchByIDs(ctx context.Context, ids []string) ([]Note, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	idList := formatIDListForAppleScript(ids)

	script := fmt.Sprintf(`tell application "Notes"
	set targetIds to {%s}
	set output to ""
	repeat with n in notes
		set noteId to id of n
		if targetIds contains noteId then`+noteExtractionCore+`
		end if
	end repeat
	return output
end tell
`+appleScriptDateHelpers, idList)

	out, err := runAppleScript(ctx, script)
	if err != nil {
		return nil, fmt.Errorf("applescript failed: %w", err)
	}

	if out == "" {
		return nil, nil
	}

	return parseNotes(out), nil
}

