import type { ReactNode } from "react";
import { AdminQueryProvider } from "../lib/admin-query-provider.tsx";
import "./shell.css";

const title = "RevoTale CMS";
const skipLabel = "Skip to main content";
const mainId = "main-content";

function RootLayout(props: Readonly<{ children: ReactNode }>) {
  return (
    <html lang="en">
      <body>
        <title>{title}</title>
        <a data-slot="skip-link" href={`#${mainId}`}>
          {skipLabel}
        </a>
        <header data-slot="admin-header">{title}</header>
        <nav aria-label="Administration" data-slot="admin-navigation">
          <a href="/admin/">Overview</a>
          <a href="/admin/media/">Media library</a>
        </nav>
        <main data-slot="admin-main" id={mainId} tabIndex={-1}>
          <AdminQueryProvider>{props.children}</AdminQueryProvider>
        </main>
      </body>
    </html>
  );
}

export { RootLayout as default };
