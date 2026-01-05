import { useCallback, useEffect, useMemo } from "react";
import {
  ReactFlow,
  Background,
  Controls,
  MiniMap,
  useNodesState,
  useEdgesState,
  type Node,
  type Edge,
  type NodeMouseHandler,
} from "@xyflow/react";
import "@xyflow/react/dist/style.css";

// Color mapping for entity kinds
const KIND_COLORS: Record<string, string> = {
  note: "#3b82f6", // blue
  person: "#22c55e", // green
  project: "#f97316", // orange
  place: "#a855f7", // purple
  concept: "#6b7280", // gray
  event: "#ec4899", // pink
};

interface GraphNode {
  id: string;
  type: string;
  position: { x: number; y: number };
  data: {
    label: string;
    kind: string;
    description: string | null;
    sourceDb: string | null;
    sourceId: string | null;
    metadata: Record<string, unknown> | null;
  };
}

interface GraphEdge {
  id: string;
  source: string;
  target: string;
  label?: string;
  data?: {
    linkType: string;
    source: string;
    context: string | null;
    strength: number | null;
  };
}

interface KnowledgeGraphProps {
  nodes: GraphNode[];
  edges: GraphEdge[];
  onNodeClick?: (nodeId: string) => void;
}

export function KnowledgeGraph({
  nodes: initialNodes,
  edges: initialEdges,
  onNodeClick,
}: KnowledgeGraphProps) {
  // Transform nodes to include styling
  const styledNodes = useMemo<Node[]>(
    () =>
      initialNodes.map((node) => ({
        ...node,
        style: {
          backgroundColor: KIND_COLORS[node.data.kind] || KIND_COLORS.concept,
          color: "white",
          padding: "10px 15px",
          borderRadius: "8px",
          fontSize: "12px",
          fontWeight: 500,
          border: "2px solid rgba(255,255,255,0.3)",
          minWidth: "100px",
          textAlign: "center" as const,
        },
      })),
    [initialNodes]
  );

  // Transform edges to include styling
  const styledEdges = useMemo<Edge[]>(
    () =>
      initialEdges.map((edge) => ({
        ...edge,
        style: { stroke: "#94a3b8", strokeWidth: 1.5 },
        labelStyle: { fontSize: "10px", fill: "#64748b" },
        labelBgStyle: { fill: "white", fillOpacity: 0.8 },
        labelBgPadding: [4, 2] as [number, number],
        labelBgBorderRadius: 4,
      })),
    [initialEdges]
  );

  const [nodes, setNodes, onNodesChange] = useNodesState(styledNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(styledEdges);

  // Update nodes/edges when props change
  useEffect(() => {
    setNodes(styledNodes);
    setEdges(styledEdges);
  }, [styledNodes, styledEdges, setNodes, setEdges]);

  const handleNodeClick: NodeMouseHandler = useCallback(
    (_, node) => {
      if (onNodeClick) {
        onNodeClick(node.id);
      }
    },
    [onNodeClick]
  );

  return (
    <div className="w-full h-full">
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onNodeClick={handleNodeClick}
        fitView
        fitViewOptions={{ padding: 0.2 }}
        minZoom={0.1}
        maxZoom={2}
      >
        <Background color="#e2e8f0" gap={20} />
        <Controls />
        <MiniMap
          nodeColor={(node) => {
            const kind = (node.data as GraphNode["data"])?.kind || "concept";
            return KIND_COLORS[kind] || KIND_COLORS.concept;
          }}
          maskColor="rgba(255, 255, 255, 0.8)"
        />
      </ReactFlow>

      {/* Legend */}
      <div className="absolute bottom-4 left-4 bg-base-100 p-3 rounded-lg shadow-lg border border-base-300">
        <div className="text-xs font-semibold mb-2 text-base-content/70">
          Entity Types
        </div>
        <div className="flex flex-wrap gap-2">
          {Object.entries(KIND_COLORS).map(([kind, color]) => (
            <div key={kind} className="flex items-center gap-1">
              <div
                className="w-3 h-3 rounded"
                style={{ backgroundColor: color }}
              />
              <span className="text-xs capitalize">{kind}</span>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
