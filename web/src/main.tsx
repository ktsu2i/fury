import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App, createAppRouter, createQueryClient } from "./app";
import "./index.css";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App queryClient={createQueryClient()} router={createAppRouter()} />
  </StrictMode>,
);
