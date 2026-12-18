import type { CapacitorConfig } from "@capacitor/cli";

const config: CapacitorConfig = {
  appId: "com.sheepmanager.offline",
  appName: "牧记",
  webDir: "dist",
  android: {
    path: "../android",
  },
  server: {
    allowNavigation: ["127.0.0.1"],
  },
};

export default config;
