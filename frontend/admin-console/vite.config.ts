import { defineConfig, loadEnv } from "vite";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

// Internal Back-Office Console proxies ONLY to internal-admin-gateway.
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");
  const apiPrefix = (env.VITE_INTERNAL_API_PREFIX || "/internal/v1").trim();
  const proxyRoot = `/${apiPrefix.replace(/^\/+/, "").split("/")[0] || "internal"}`;
  const devTarget = env.VITE_DEV_INTERNAL_API_TARGET || "http://localhost:8090";

  return {
    plugins: [react(), tailwindcss()],
    server: {
      port: 3001,
      proxy: {
        [proxyRoot]: {
          target: devTarget,
          changeOrigin: true,
        },
      },
    },
  };
});
