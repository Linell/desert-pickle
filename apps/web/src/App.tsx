import { BrowserRouter, Routes, Route } from "react-router-dom";
import { QueryClientProvider } from "@tanstack/react-query";
import { trpc, trpcClient, queryClient } from "./lib/trpc";
import { AppLayout } from "./components/layout/AppLayout";
import { GraphPage } from "./pages/GraphPage";
import { EntitiesPage } from "./pages/EntitiesPage";
import { TagsPage } from "./pages/TagsPage";

export function App() {
  return (
    <trpc.Provider client={trpcClient} queryClient={queryClient}>
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <AppLayout>
            <Routes>
              <Route path="/" element={<GraphPage />} />
              <Route path="/entities" element={<EntitiesPage />} />
              <Route path="/tags" element={<TagsPage />} />
            </Routes>
          </AppLayout>
        </BrowserRouter>
      </QueryClientProvider>
    </trpc.Provider>
  );
}
