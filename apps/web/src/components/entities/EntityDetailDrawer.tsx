import { trpc } from "../../lib/trpc";

interface EntityDetailDrawerProps {
  entityId: string | null;
  isOpen: boolean;
  onClose: () => void;
}

export function EntityDetailDrawer({
  entityId,
  isOpen,
  onClose,
}: EntityDetailDrawerProps) {
  const { data: entity, isLoading } = trpc.entities.get.useQuery(
    { id: entityId! },
    { enabled: !!entityId && isOpen }
  );

  return (
    <div className={`drawer drawer-end ${isOpen ? "drawer-open" : ""}`}>
      <input
        type="checkbox"
        className="drawer-toggle"
        checked={isOpen}
        readOnly
      />
      <div className="drawer-side z-50">
        <label className="drawer-overlay" onClick={onClose}></label>
        <div className="menu bg-base-100 text-base-content min-h-full w-96 p-4 border-l border-base-300">
          {/* Header */}
          <div className="flex justify-between items-start mb-4">
            <h2 className="text-lg font-bold">Entity Details</h2>
            <button className="btn btn-sm btn-ghost btn-circle" onClick={onClose}>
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
          {isLoading && (
            <div className="flex justify-center py-8">
              <span className="loading loading-spinner loading-lg"></span>
            </div>
          )}

          {entity && (
            <div className="space-y-4">
              {/* Name and Kind */}
              <div>
                <h3 className="text-xl font-semibold">{entity.name}</h3>
                <span className="badge badge-primary capitalize mt-1">
                  {entity.kind}
                </span>
              </div>

              {/* Description */}
              {entity.description && (
                <div>
                  <h4 className="text-sm font-semibold text-base-content/60 mb-1">
                    Description
                  </h4>
                  <p className="text-sm">{entity.description}</p>
                </div>
              )}

              {/* Source Info */}
              {entity.sourceDb && (
                <div>
                  <h4 className="text-sm font-semibold text-base-content/60 mb-1">
                    Source
                  </h4>
                  <p className="text-sm">
                    {entity.sourceDb}
                    {entity.sourceId && ` (${entity.sourceId.slice(0, 8)}...)`}
                  </p>
                </div>
              )}

              {/* Metadata */}
              {entity.metadata &&
                Object.keys(entity.metadata).length > 0 && (
                  <div>
                    <h4 className="text-sm font-semibold text-base-content/60 mb-1">
                      Metadata
                    </h4>
                    <pre className="text-xs bg-base-200 p-2 rounded overflow-auto max-h-32">
                      {JSON.stringify(entity.metadata, null, 2)}
                    </pre>
                  </div>
                )}

              {/* Tags */}
              {entity.tags.length > 0 && (
                <div>
                  <h4 className="text-sm font-semibold text-base-content/60 mb-1">
                    Tags
                  </h4>
                  <div className="flex flex-wrap gap-1">
                    {entity.tags.map((t) => (
                      <span key={t.id} className="badge badge-outline badge-sm">
                        {t.tag}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              {/* Outgoing Links */}
              {entity.outgoingLinks.length > 0 && (
                <div>
                  <h4 className="text-sm font-semibold text-base-content/60 mb-1">
                    Outgoing Links ({entity.outgoingLinks.length})
                  </h4>
                  <ul className="text-sm space-y-1">
                    {entity.outgoingLinks.slice(0, 10).map((link) => (
                      <li
                        key={link.id}
                        className="flex items-center gap-2 text-xs"
                      >
                        <span className="badge badge-ghost badge-xs">
                          {link.linkType}
                        </span>
                        <span className="truncate">{link.toEntityId}</span>
                      </li>
                    ))}
                    {entity.outgoingLinks.length > 10 && (
                      <li className="text-xs text-base-content/50">
                        +{entity.outgoingLinks.length - 10} more
                      </li>
                    )}
                  </ul>
                </div>
              )}

              {/* Incoming Links */}
              {entity.incomingLinks.length > 0 && (
                <div>
                  <h4 className="text-sm font-semibold text-base-content/60 mb-1">
                    Incoming Links ({entity.incomingLinks.length})
                  </h4>
                  <ul className="text-sm space-y-1">
                    {entity.incomingLinks.slice(0, 10).map((link) => (
                      <li
                        key={link.id}
                        className="flex items-center gap-2 text-xs"
                      >
                        <span className="badge badge-ghost badge-xs">
                          {link.linkType}
                        </span>
                        <span className="truncate">{link.fromEntityId}</span>
                      </li>
                    ))}
                    {entity.incomingLinks.length > 10 && (
                      <li className="text-xs text-base-content/50">
                        +{entity.incomingLinks.length - 10} more
                      </li>
                    )}
                  </ul>
                </div>
              )}

              {/* Timestamps */}
              <div className="pt-4 border-t border-base-300">
                <p className="text-xs text-base-content/50">
                  Created: {new Date(entity.createdAt).toLocaleString()}
                </p>
                <p className="text-xs text-base-content/50">
                  Updated: {new Date(entity.updatedAt).toLocaleString()}
                </p>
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
  );
}
