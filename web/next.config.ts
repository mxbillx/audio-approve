import type { NextConfig } from "next";

// Dev-прокси API — те же два правила, что у nginx в проде: auth под своим
// префиксом, остальное — rooms. По умолчанию цели — dev-стек; чтобы ткнуть
// в прод-стек (8083/8085), запустите:
//   API_AUTH_ORIGIN=http://127.0.0.1:8083 API_ORIGIN=http://127.0.0.1:8085 npm run dev
const apiAuthOrigin = process.env.API_AUTH_ORIGIN ?? "http://127.0.0.1:8082";
const apiOrigin = process.env.API_ORIGIN ?? "http://127.0.0.1:8084";

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  // Dev-ресурсы (HMR, React) по умолчанию блокируются для всех хостов, кроме
  // localhost. 127.0.0.1 — тот же сервер, но другой origin: без этой строки
  // страница открывается «мёртвой» — без hydration, формы уходят нативным GET.
  allowedDevOrigins: ["127.0.0.1"],
  async rewrites() {
    return [
      { source: "/api/auth/:path*", destination: `${apiAuthOrigin}/api/auth/:path*` },
      { source: "/api/:path*", destination: `${apiOrigin}/api/:path*` },
    ];
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
