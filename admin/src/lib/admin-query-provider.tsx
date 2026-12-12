"use client";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

function AdminQueryProvider(props: Readonly<{ children: ReactNode }>) {
  const [client] = useState(() => new QueryClient());

  return <QueryClientProvider client={client}>{props.children}</QueryClientProvider>;
}

export { AdminQueryProvider };
