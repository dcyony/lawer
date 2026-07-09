/** @type {import('next').NextConfig} */
const nextConfig = {
  output: "standalone",
  // /api/* 由 app/api/[...path]/route.ts 运行时代理，读取 BACKEND_URL 环境变量
};

export default nextConfig;
