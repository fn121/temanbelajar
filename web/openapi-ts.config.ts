import { defineConfig } from "@hey-api/openapi-ts";

export default defineConfig({
  input: "../api/openapi.yaml",
  output: {
    path: "client",
  },
  plugins: [
    "@hey-api/typescript",
    "@hey-api/sdk",
    {
      name: "@hey-api/client-next",
      runtimeConfigPath: "./hey-api.ts", // menghubungkan config runtime custom
    },
  ],
});
