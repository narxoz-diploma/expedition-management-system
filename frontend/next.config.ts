import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Сборка для Docker: в образ кладётся только нужное для запуска, без
  // всего node_modules.
  output: "standalone",
  experimental: {
    serverActions: {
      // Снимки уменьшает браузер, но бланк расписки идёт как есть, до 10 МБ,
      // плюс служебные байты multipart.
      bodySizeLimit: "11mb",
    },
  },
};

export default nextConfig;
