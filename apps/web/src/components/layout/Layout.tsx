import { ReactNode } from "react";

interface LayoutProps {
  children: ReactNode;
}

export function Layout({ children }: LayoutProps) {
  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <header className="navbar bg-base-200 border-b border-base-300">
        <div className="flex-1">
          <span className="text-xl font-semibold px-4">Desert Pickle</span>
        </div>
        <div className="flex-none">
          <span className="text-sm text-base-content/60 px-4">
            Knowledge Graph
          </span>
        </div>
      </header>

      {/* Main content */}
      <main className="flex-1 overflow-hidden">{children}</main>
    </div>
  );
}
