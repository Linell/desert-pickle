import { useState } from "react";
import { trpc } from "../lib/trpc";
import { EntityDetailDrawer } from "../components/entities/EntityDetailDrawer";
import { EntityCard } from "../components/entities/EntityCard";
import { useEntityDrawer } from "../hooks/useEntityDrawer";
import { ENTITY_KINDS, type EntityKind } from "../constants/entities";

export function EntitiesPage() {
  const [selectedKinds, setSelectedKinds] = useState<EntityKind[]>([]);
  const [searchQuery, setSearchQuery] = useState("");
  const drawer = useEntityDrawer();

  const { data: entities, isLoading } = trpc.entities.list.useQuery({
    kinds: selectedKinds.length > 0 ? selectedKinds : undefined,
    limit: 200,
  });

  // Filter by search locally for responsiveness
  const filteredEntities = entities?.filter((e) =>
    e.name.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const handleKindToggle = (kind: EntityKind) => {
    setSelectedKinds((prev) =>
      prev.includes(kind) ? prev.filter((k) => k !== kind) : [...prev, kind]
    );
  };

  return (
    <div className="h-full flex flex-col p-4">
      {/* Toolbar */}
      <div className="flex items-center gap-4 mb-4">
        <input
          type="text"
          placeholder="Search entities..."
          className="input input-bordered flex-1 max-w-md"
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
        />
        <span className="text-sm text-base-content/60">
          {filteredEntities?.length ?? 0} entities
        </span>
      </div>

      {/* Kind filters */}
      <div className="flex flex-wrap gap-2 mb-4">
        {ENTITY_KINDS.map((kind) => (
          <label key={kind} className="cursor-pointer flex items-center gap-1">
            <input
              type="checkbox"
              className="checkbox checkbox-sm checkbox-primary"
              checked={selectedKinds.includes(kind)}
              onChange={() => handleKindToggle(kind)}
            />
            <span className="text-sm capitalize">{kind}</span>
          </label>
        ))}
      </div>

      {/* Entity list */}
      <div className="flex-1 overflow-y-auto">
        {isLoading ? (
          <div className="flex justify-center py-8">
            <span className="loading loading-spinner loading-lg" />
          </div>
        ) : filteredEntities?.length === 0 ? (
          <div className="text-center py-8 text-base-content/50">
            No entities found
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
            {filteredEntities?.map((entity) => (
              <EntityCard
                key={entity.id}
                entity={entity}
                onClick={() => drawer.open(entity.id)}
              />
            ))}
          </div>
        )}
      </div>

      <EntityDetailDrawer
        entityId={drawer.selectedEntityId}
        isOpen={drawer.isOpen}
        onClose={drawer.close}
        onNavigateToEntity={drawer.navigateTo}
      />
    </div>
  );
}
