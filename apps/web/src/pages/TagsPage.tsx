import { useEffect } from "react";
import { useSearchParams } from "react-router-dom";
import { trpc } from "../lib/trpc";
import { EntityDetailDrawer } from "../components/entities/EntityDetailDrawer";
import { EntityCard } from "../components/entities/EntityCard";
import { useEntityDrawer } from "../hooks/useEntityDrawer";

export function TagsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const tagParam = searchParams.get("tag");
  const drawer = useEntityDrawer();

  // Derive selected tag directly from URL - single source of truth
  const selectedTag = tagParam;

  const { data: tagsList, isLoading: tagsLoading } = trpc.tags.list.useQuery();

  const { data: tagEntities, isLoading: entitiesLoading } =
    trpc.tags.getEntitiesByTag.useQuery(
      { tag: selectedTag! },
      { enabled: !!selectedTag }
    );

  // Close drawer when tag changes
  useEffect(() => {
    drawer.close();
  }, [selectedTag]);

  const handleTagSelect = (tag: string) => {
    setSearchParams({ tag });
  };

  return (
    <div className="h-full flex">
      {/* Tags list sidebar */}
      <div className="w-64 border-r border-base-300 overflow-y-auto bg-base-100 shrink-0">
        <div className="p-4 border-b border-base-300 sticky top-0 bg-base-100 z-10">
          <h2 className="font-semibold">All Tags</h2>
          {tagsList && (
            <p className="text-xs text-base-content/60 mt-1">
              {tagsList.length} unique tags
            </p>
          )}
        </div>
        <div className="p-2">
          {tagsLoading ? (
            <div className="flex justify-center py-4">
              <span className="loading loading-spinner" />
            </div>
          ) : tagsList?.length === 0 ? (
            <div className="text-center py-4 text-base-content/50 text-sm">
              No tags found
            </div>
          ) : (
            <ul className="space-y-1">
              {tagsList?.map(({ tag, count }) => (
                <li key={tag}>
                  <button
                    type="button"
                    className={`btn btn-ghost btn-sm w-full justify-between ${
                      selectedTag === tag ? "btn-active" : ""
                    }`}
                    onClick={() => handleTagSelect(tag)}
                  >
                    <span className="truncate">{tag}</span>
                    <span className="badge badge-sm badge-ghost">{count}</span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      </div>

      {/* Entities with selected tag */}
      <div className="flex-1 p-4 overflow-y-auto min-w-0">
        {selectedTag ? (
          <>
            <div className="mb-4">
              <h2 className="text-lg font-semibold">
                Entities tagged "{selectedTag}"
              </h2>
              {tagEntities && (
                <p className="text-sm text-base-content/60">
                  {tagEntities.length} entities
                </p>
              )}
            </div>
            {entitiesLoading ? (
              <div className="flex justify-center py-8">
                <span className="loading loading-spinner loading-lg" />
              </div>
            ) : tagEntities?.length === 0 ? (
              <div className="text-center py-8 text-base-content/50">
                No entities with this tag
              </div>
            ) : (
              <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-3">
                {tagEntities?.map((entity) => (
                  <EntityCard
                    key={entity.id}
                    entity={entity}
                    onClick={() => drawer.open(entity.id)}
                  />
                ))}
              </div>
            )}
          </>
        ) : (
          <div className="flex flex-col items-center justify-center h-full text-base-content/50">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              className="h-16 w-16 mb-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={1}
                d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A1.994 1.994 0 013 12V7a4 4 0 014-4z"
              />
            </svg>
            <p>Select a tag to see entities</p>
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
