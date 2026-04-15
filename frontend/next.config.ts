import type { NextConfig } from "next";

const BACKEND_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:3000";

const nextConfig: NextConfig = {
  async rewrites() {
    return [
      // Proxy API requests to Go backend
      {
        source: "/api/:path*",
        destination: `${BACKEND_URL}/api/:path*`,
      },
      // Proxy Git smart HTTP protocol requests
      {
        source: "/:owner/:repo.git/:path*",
        destination: `${BACKEND_URL}/:owner/:repo.git/:path*`,
      },
    ];
  },
};

export default nextConfig;
