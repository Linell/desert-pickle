package files

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Store manages attachment files in a local directory.
type Store struct {
	BaseDir string
}

// NewStore creates a new file store with the given base directory.
func NewStore(baseDir string) (*Store, error) {
	// Expand ~ to home directory
	if strings.HasPrefix(baseDir, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		baseDir = filepath.Join(home, baseDir[1:])
	}

	// Create base directory if it doesn't exist (user-only permissions for sensitive data)
	if err := os.MkdirAll(baseDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create attachments directory: %w", err)
	}

	return &Store{BaseDir: baseDir}, nil
}

// CopyAttachment copies an attachment file to the managed location.
// Returns the managed path and file size, or an error.
// If the source file doesn't exist, returns empty string and size 0 (not an error).
func (s *Store) CopyAttachment(noteID, contentID, filename, sourcePath string) (managedPath string, size int64, err error) {
	// Check if source exists
	srcInfo, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			slog.Warn("attachment source file not found", "source", sourcePath, "note_id", noteID)
			return "", 0, nil
		}
		return "", 0, fmt.Errorf("failed to stat source file: %w", err)
	}

	// Create note subdirectory (user-only permissions)
	noteDir := filepath.Join(s.BaseDir, sanitizeID(noteID))
	if err := os.MkdirAll(noteDir, 0700); err != nil {
		return "", 0, fmt.Errorf("failed to create note directory: %w", err)
	}

	// Build managed filename: {contentID}_{filename}
	managedFilename := fmt.Sprintf("%s_%s", sanitizeID(contentID), sanitizeFilename(filename))
	managedPath = filepath.Join(noteDir, managedFilename)

	// Open source file
	src, err := os.Open(sourcePath)
	if err != nil {
		return "", 0, fmt.Errorf("failed to open source file: %w", err)
	}
	defer src.Close()

	// Write to temp file first, then rename (atomic)
	tmpPath := managedPath + ".tmp"
	dst, err := os.Create(tmpPath)
	if err != nil {
		return "", 0, fmt.Errorf("failed to create temp file: %w", err)
	}

	_, err = io.Copy(dst, src)
	if err != nil {
		dst.Close()
		os.Remove(tmpPath)
		return "", 0, fmt.Errorf("failed to copy file: %w", err)
	}

	if err := dst.Close(); err != nil {
		os.Remove(tmpPath)
		return "", 0, fmt.Errorf("failed to close temp file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tmpPath, managedPath); err != nil {
		os.Remove(tmpPath)
		return "", 0, fmt.Errorf("failed to rename temp file: %w", err)
	}

	return managedPath, srcInfo.Size(), nil
}

// DeleteNoteAttachments removes the entire attachment directory for a note.
func (s *Store) DeleteNoteAttachments(noteID string) error {
	noteDir := filepath.Join(s.BaseDir, sanitizeID(noteID))
	if err := os.RemoveAll(noteDir); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove note attachments directory: %w", err)
	}
	return nil
}

// DeleteAttachment removes a specific attachment file.
func (s *Store) DeleteAttachment(managedPath string) error {
	if err := os.Remove(managedPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove attachment file: %w", err)
	}
	return nil
}

// DetectMimeType detects the MIME type of a file by reading its first 512 bytes.
func DetectMimeType(filePath string) string {
	f, err := os.Open(filePath)
	if err != nil {
		return "application/octet-stream"
	}
	defer f.Close()

	// Read first 512 bytes for MIME detection
	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return "application/octet-stream"
	}

	return http.DetectContentType(buf[:n])
}

// sanitizeID replaces characters that are problematic in filenames.
// Apple Notes IDs look like: x-coredata://12345678-1234-1234-1234-123456789ABC/ICNote/p123
func sanitizeID(id string) string {
	// Replace problematic characters with underscores
	r := strings.NewReplacer(
		"/", "_",
		":", "_",
		"\\", "_",
	)
	return r.Replace(id)
}

// sanitizeFilename removes or replaces problematic characters in filenames.
func sanitizeFilename(name string) string {
	// Replace path separators and other problematic characters
	r := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	return r.Replace(name)
}
