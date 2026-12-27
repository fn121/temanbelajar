import type { CreateClientConfig } from "./client/client.gen";

const apiUrl = process.env.API_URL;
if (process.env.SKIP_ENV_VALIDATION !== "1") {
  if (!apiUrl) throw new Error("missing API_URL env");
}

export const createClientConfig: CreateClientConfig = (config) => ({
  ...config,
  baseUrl: apiUrl,
});
