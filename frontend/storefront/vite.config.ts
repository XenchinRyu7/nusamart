import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// Public DMZ storefront proxies ONLY to public-api-gateway.
// Internal staff routes (/internal) are never reachable from this application.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");
  const apiPrefix = (env.VITE_API_PREFIX || "/api/v1").trim();
  const proxyRoot = `/${apiPrefix.replace(/^\/+/, "").split("/")[0] || "api"}`;
  const devTarget = env.VITE_DEV_API_TARGET || "http://localhost:8080";

  return {
    plugins: [react(), tailwindcss()],
    server: {
      port: 3000,
      proxy: {
        [proxyRoot]: {
          target: devTarget,
          changeOrigin: true,
        },
      },
    },
  };
});
