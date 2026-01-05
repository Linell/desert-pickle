import { useState, useCallback } from "react";
import { trpc } from "../lib/trpc";
import { KnowledgeGraph } from "../components/graph/KnowledgeGraph";
import { EntityDetailDrawer } from "../components/entities/EntityDetailDrawer";

const ENTITY_KINDS = [
  "note",
  "event",
  "person",
  "project",
  "place",
  "concept",
] as const;

type EntityKind = (typeof ENTITY_KINDS)[number];

export function GraphPage() {
  const [selectedKinds, setSelectedKinds] = useState<EntityKind[]>([]);
  const [selectedEntityId, setSelectedEntityId] = useState<string | null>(null);
  const [drawerOpen, setDrawerOpen] = useState(false);

  const {
    data: graphData,
    isLoading,
    error,
    refetch,
  } = trpc.graph.getGraph.useQuery(
    {
      kinds: selectedKinds.length > 0 ? selectedKinds : undefined,
      limit: 500,
    },
    {
      refetchOnMount: true,
    }
  );

  const handleKindToggle = useCallback((kind: EntityKind) => {
    setSelectedKinds((prev) =>
      prev.includes(kind) ? prev.filter((k) => k !== kind) : [...prev, kind]
    );
  }, []);

  const handleNodeClick = useCallback((nodeId: string) => {
    setSelectedEntityId(nodeId);
    setDrawerOpen(true);
  }, []);

  const handleCloseDrawer = useCallback(() => {
    setDrawerOpen(false);
  }, []);

  return (
    <div className="h-full flex flex-col">
      {/* Filter bar */}
      <div className="bg-base-200 border-b border-base-300 px-4 py-2 flex items-center gap-4">
        <span className="text-sm font-medium">Filter by type:</span>
        <div className="flex flex-wrap gap-2">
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
        <div className="flex-1" />
        <button
          className="btn btn-sm btn-ghost"
          onClick={() => refetch()}
          disabled={isLoading}
        >
          {isLoading ? (
            <span className="loading loading-spinner loading-xs"></span>
          ) : (
            <svg
              xmlns="http://www.w3.org/2000/svg"
              className="h-4 w-4"
              fill="none"
              viewBox="0 0 24 24"
              stroke="currentColor"
            >
              <path
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth={2}
                d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
              />
            </svg>
          )}
          Refresh
        </button>
        {graphData && (
          <span className="text-sm text-base-content/60">
            {graphData.nodes.length} nodes, {graphData.edges.length} edges
          </span>
        )}
      </div>

      {/* Graph area */}
      <div className="flex-1 relative">
        {isLoading && (
          <div className="absolute inset-0 flex items-center justify-center bg-base-100/50 z-10">
            <div className="text-center">
              <span className="loading loading-spinner loading-lg"></span>
              <p className="mt-2 text-sm text-base-content/60">
                Loading graph...
              </p>
            </div>
          </div>
        )}

        {error && (
          <div className="absolute inset-0 flex items-center justify-center">
            <div className="alert alert-error max-w-md">
              <svg
                xmlns="http://www.w3.org/2000/svg"
                className="stroke-current shrink-0 h-6 w-6"
                fill="none"
                viewBox="0 0 24 24"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth="2"
                  d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z"
                />
              </svg>
              <div>
                <h3 className="font-bold">Failed to load graph</h3>
                <div className="text-xs">{error.message}</div>
              </div>
              <button className="btn btn-sm" onClick={() => refetch()}>
                Retry
              </button>
            </div>
          </div>
        )}

        {graphData && graphData.nodes.length === 0 && (
          <div className="absolute inset-0 flex items-center justify-center">
            <div className="text-center">
              <svg
                xmlns="http://www.w3.org/2000/svg"
                className="h-16 w-16 mx-auto text-base-content/20"
                fill="none"
                viewBox="0 0 24 24"
                stroke="currentColor"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={1}
                  d="M4 7v10c0 2.21 3.582 4 8 4s8-1.79 8-4V7M4 7c0 2.21 3.582 4 8 4s8-1.79 8-4M4 7c0-2.21 3.582-4 8-4s8 1.79 8 4"
                />
              </svg>
              <h3 className="mt-4 text-lg font-medium">No entities found</h3>
              <p className="mt-1 text-sm text-base-content/60">
                Sync some notes to populate the knowledge graph
              </p>
            </div>
          </div>
        )}

        {graphData && graphData.nodes.length > 0 && (
          <KnowledgeGraph
            nodes={graphData.nodes}
            edges={graphData.edges}
            onNodeClick={handleNodeClick}
          />
        )}
      </div>

      {/* Entity detail drawer */}
      <EntityDetailDrawer
        entityId={selectedEntityId}
        isOpen={drawerOpen}
        onClose={handleCloseDrawer}
      />
    </div>
  );
}
