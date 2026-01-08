import { useEffect } from "react";
import { useNavigate } from "react-router-dom";
import { trpc } from "../../lib/trpc";
import { type EntityMetadata } from "../../constants/entities";

const MAX_VISIBLE_LINKS = 15;

interface EntityDetailDrawerProps {
  entityId: string | null;
  isOpen: boolean;
  onClose: () => void;
  onNavigateToEntity?: (entityId: string) => void;
}

export function EntityDetailDrawer({
  entityId,
  isOpen,
  onClose,
  onNavigateToEntity,
}: EntityDetailDrawerProps) {
  const navigate = useNavigate();

  const { data: entity, isLoading } = trpc.entities.get.useQuery(
    { id: entityId ?? "" },
    { enabled: !!entityId && isOpen }
  );

  const sourceId = entity?.kind === "note" ? entity.sourceId : null;
  const { data: noteContent, isLoading: noteLoading } = trpc.notes.get.useQuery(
    { id: sourceId ?? "" },
    { enabled: !!sourceId }
  );

  // Close on Escape key
  useEffect(() => {
    if (!isOpen) return;

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        onClose();
      }
    };

    document.addEventListener("keydown", handleKeyDown);
    return () => document.removeEventListener("keydown", handleKeyDown);
  }, [isOpen, onClose]);

  const handleEntityClick = (targetEntityId: string) => {
    if (onNavigateToEntity) {
      onNavigateToEntity(targetEntityId);
    }
  };

  const handleTagClick = (tag: string) => {
    onClose();
    navigate(`/tags?tag=${encodeURIComponent(tag)}`);
  };

  const folderName =
    entity?.kind === "note" && entity.metadata
      ? (entity.metadata as EntityMetadata).folderName
      : null;

  return (
    <>
      {/* Backdrop */}
      {isOpen && (
        <div className="fixed inset-0 bg-black/20 z-40" onClick={onClose} />
      )}

      {/* Slide-over panel */}
      <div
        role="dialog"
        aria-modal="true"
        aria-label="Entity details"
        className={`fixed top-0 right-0 h-full w-[480px] max-w-full bg-base-100 shadow-xl z-50 transform transition-transform duration-200 ease-in-out ${
          isOpen ? "translate-x-0" : "translate-x-full"
        }`}
      >
        <div className="h-full flex flex-col">
          {/* Header */}
          <div className="flex justify-between items-start p-4 border-b border-base-300 shrink-0">
            <div className="flex-1 min-w-0 pr-2">
              {entity ? (
                <>
                  <h2 className="text-lg font-bold truncate">{entity.name}</h2>
                  <div className="flex items-center gap-2 mt-1">
                    <span className="badge badge-primary badge-sm capitalize">
                      {entity.kind}
                    </span>
                    {folderName && (
                      <span className="text-xs text-base-content/60">
                        in {folderName}
                      </span>
                    )}
                  </div>
                </>
              ) : (
                <h2 className="text-lg font-bold">Entity Details</h2>
              )}
            </div>
            <button
              type="button"
              className="btn btn-sm btn-ghost btn-circle shrink-0"
              onClick={onClose}
              aria-label="Close"
            >
              <svg
                xmlns="http://www.w3.org/2000/svg"
                className="h-5 w-5"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M6 18L18 6M6 6l12 12"
                />
              </svg>
            </button>
          </div>

          {/* Content */}
          <div className="flex-1 overflow-y-auto p-4">
            {isLoading && (
              <div className="flex justify-center py-8">
                <span className="loading loading-spinner loading-lg"></span>
              </div>
            )}

            {entity && (
              <div className="space-y-5">
                {/* Description */}
                {entity.description && (
                  <div>
                    <h4 className="text-sm font-semibold text-base-content/60 mb-1">
                      Description
                    </h4>
                    <p className="text-sm">{entity.description}</p>
                  </div>
                )}

                {/* Note Content - Only for note entities */}
                {entity.kind === "note" && entity.sourceId && (
                  <div>
                    <h4 className="text-sm font-semibold text-base-content/60 mb-1">
                      Note Content
                    </h4>
                    {noteLoading ? (
                      <div className="flex justify-center py-4">
                        <span className="loading loading-spinner loading-sm"></span>
                      </div>
                    ) : noteContent ? (
                      <div className="bg-base-200 rounded-lg p-3 max-h-80 overflow-y-auto">
                        {noteContent.bodyHtml ? (
                          <div
                            className="prose prose-sm max-w-none"
                            dangerouslySetInnerHTML={{
                              __html: noteContent.bodyHtml,
                            }}
                          />
                        ) : noteContent.bodyPlain ? (
                          <pre className="whitespace-pre-wrap text-sm font-sans">
                            {noteContent.bodyPlain}
                          </pre>
                        ) : (
                          <p className="text-sm text-base-content/50 italic">
                            No content available
                          </p>
                        )}
                      </div>
                    ) : (
                      <p className="text-sm text-base-content/50 italic">
                        Note content not found
                      </p>
                    )}
                  </div>
                )}

                {/* Tags */}
                {entity.tags.length > 0 && (
                  <div>
                    <h4 className="text-sm font-semibold text-base-content/60 mb-2">
                      Tags
                    </h4>
                    <div className="flex flex-wrap gap-1">
                      {entity.tags.map((t) => (
                        <button
                          type="button"
                          key={t.id}
                          className="badge badge-outline badge-sm hover:badge-primary cursor-pointer transition-colors"
                          onClick={() => handleTagClick(t.tag)}
                        >
                          {t.tag}
                        </button>
                      ))}
                    </div>
                  </div>
                )}

                {/* Outgoing Links */}
                {entity.outgoingLinks.length > 0 && (
                  <div>
                    <h4 className="text-sm font-semibold text-base-content/60 mb-2">
                      References ({entity.outgoingLinks.length})
                    </h4>
                    <div className="space-y-1">
                      {entity.outgoingLinks.slice(0, MAX_VISIBLE_LINKS).map((link) => (
                        <button
                          type="button"
                          key={link.id}
                          className="flex items-center gap-2 w-full text-left p-2 rounded hover:bg-base-200 transition-colors group"
                          onClick={() => handleEntityClick(link.toEntityId)}
                        >
                          <span className="badge badge-ghost badge-xs capitalize shrink-0">
                            {link.toEntityKind || "?"}
                          </span>
                          <span className="text-sm truncate flex-1 group-hover:text-primary">
                            {link.toEntityName || link.toEntityId}
                          </span>
                          <span className="text-xs text-base-content/40 shrink-0">
                            {link.linkType}
                          </span>
                        </button>
                      ))}
                      {entity.outgoingLinks.length > MAX_VISIBLE_LINKS && (
                        <p className="text-xs text-base-content/50 pl-2">
                          +{entity.outgoingLinks.length - MAX_VISIBLE_LINKS} more
                        </p>
                      )}
                    </div>
                  </div>
                )}

                {/* Incoming Links */}
                {entity.incomingLinks.length > 0 && (
                  <div>
                    <h4 className="text-sm font-semibold text-base-content/60 mb-2">
                      Referenced By ({entity.incomingLinks.length})
                    </h4>
                    <div className="space-y-1">
                      {entity.incomingLinks.slice(0, MAX_VISIBLE_LINKS).map((link) => (
                        <button
                          type="button"
                          key={link.id}
                          className="flex items-center gap-2 w-full text-left p-2 rounded hover:bg-base-200 transition-colors group"
                          onClick={() => handleEntityClick(link.fromEntityId)}
                        >
                          <span className="badge badge-ghost badge-xs capitalize shrink-0">
                            {link.fromEntityKind || "?"}
                          </span>
                          <span className="text-sm truncate flex-1 group-hover:text-primary">
                            {link.fromEntityName || link.fromEntityId}
                          </span>
                          <span className="text-xs text-base-content/40 shrink-0">
                            {link.linkType}
                          </span>
                        </button>
                      ))}
                      {entity.incomingLinks.length > MAX_VISIBLE_LINKS && (
                        <p className="text-xs text-base-content/50 pl-2">
                          +{entity.incomingLinks.length - MAX_VISIBLE_LINKS} more
                        </p>
                      )}
                    </div>
                  </div>
                )}

                {/* Timestamps */}
                <div className="pt-4 border-t border-base-300 text-xs text-base-content/50">
                  <p>Created: {new Date(entity.createdAt).toLocaleString()}</p>
                  <p>Updated: {new Date(entity.updatedAt).toLocaleString()}</p>
                </div>
              </div>
            )}

            {!isLoading && !entity && entityId && (
              <div className="text-center py-8 text-base-content/50">
                Entity not found
              </div>
            )}
          </div>
        </div>
      </div>
    </>
  );
}
