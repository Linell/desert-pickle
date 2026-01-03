/**
 * Inngest Functions Index
 *
 * Exports all Inngest functions for registration with the serve handler.
 */

import {
  onNoteCreated,
  onNoteUpdated,
  onNoteDeleted,
  onAttachmentCreated,
} from "./notes";

// Export individual functions for testing
export { onNoteCreated, onNoteUpdated, onNoteDeleted, onAttachmentCreated };

// Export all functions as array for serve()
export const functions = [
  onNoteCreated,
  onNoteUpdated,
  onNoteDeleted,
  onAttachmentCreated,
];
