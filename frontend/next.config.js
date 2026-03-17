/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  // output: 'export' only for production build, not dev
  ...(process.env.NODE_ENV === 'production' ? { output: 'export', distDir: 'dist' } : {}),
  // For development only - in production Go serves the static files
  async rewrites() {
    return [
      {
        source: '/api/:path*',
        destination: 'http://localhost:8080/api/:path*',
      },
    ];
  },
};

module.exports = nextConfig;
