import { MantineProvider } from "@mantine/core";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createBrowserRouter, RouterProvider } from "react-router";

import { AdminEventTypesPage } from "./pages/AdminEventTypesPage";
import { BookPage } from "./pages/BookPage";
import { HomePage } from "./pages/HomePage";

const router = createBrowserRouter([
  { path: "/", element: <HomePage /> },
  { path: "/book", element: <BookPage /> },
  { path: "/admin/event-types", element: <AdminEventTypesPage /> },
]);

export function App() {
  const queryClient = new QueryClient();

  return (
    <MantineProvider>
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    </MantineProvider>
  );
}
