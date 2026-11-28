import type { NextConfig } from "next";

const config: NextConfig = {
  // the local stack is reached through both localhost and 127.0.0.1 depending on
  // which side of the WSL boundary the browser sits on
  allowedDevOrigins: ["127.0.0.1", "localhost"],
};

export default config;
