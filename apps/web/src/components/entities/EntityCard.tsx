import { type EntityMetadata } from "../../constants/entities";

interface EntityCardProps {
  entity: {
    id: string;
    name: string;
    kind: string;
    description: string | null;
    sourceDb: string | null;
    metadata?: EntityMetadata | null;
  };
  onClick: () => void;
}

export function EntityCard({ entity, onClick }: EntityCardProps) {
  const folderName =
    entity.kind === "note" && entity.metadata
      ? entity.metadata.folderName
      : null;

  return (
    <button
      type="button"
      className="card bg-base-200 cursor-pointer hover:bg-base-300 transition-colors text-left w-full"
      onClick={onClick}
    >
      <div className="card-body p-4">
        <h3 className="font-medium truncate">{entity.name}</h3>
        <div className="flex items-center gap-2 flex-wrap">
          <span className="badge badge-primary badge-sm capitalize">
            {entity.kind}
          </span>
          {folderName && (
            <span className="text-xs text-base-content/60">in {folderName}</span>
          )}
        </div>
        {entity.description && (
          <p className="text-sm text-base-content/70 line-clamp-2 mt-1">
            {entity.description}
          </p>
        )}
      </div>
    </button>
  );
}
