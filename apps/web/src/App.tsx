import { QueryClientProvider } from "@tanstack/react-query";
import { trpc, trpcClient, queryClient } from "./lib/trpc";
import { Layout } from "./components/layout/Layout";
import { GraphPage } from "./pages/GraphPage";

export function App() {
  return (
    <trpc.Provider client={trpcClient} queryClient={queryClient}>
      <QueryClientProvider client={queryClient}>
        <Layout>
          <GraphPage />
        </Layout>
      </QueryClientProvider>
    </trpc.Provider>
  );
}
