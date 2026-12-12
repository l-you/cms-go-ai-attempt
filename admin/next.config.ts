import type { NextConfig } from "next";

const config: NextConfig = {
  basePath: "/admin",
  output: "export",
  trailingSlash: true,
};

export { config as default };
