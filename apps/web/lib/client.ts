import { HttpApiClient, type ApiClient } from "./api";
import { MockApiClient } from "./mock-api";

/**
 * Client factory. Mock mode is the default while the Go API writer is being
 * integrated; set NEXT_PUBLIC_API_MODE=http and NEXT_PUBLIC_API_BASE to target
 * the real stack (compose exposes 127.0.0.1:8080).
 */
let instance: ApiClient | null = null;

export function getApiClient(): ApiClient {
  if (!instance) {
    const mode = process.env.NEXT_PUBLIC_API_MODE ?? "mock";
    instance =
      mode === "http"
        ? new HttpApiClient(process.env.NEXT_PUBLIC_API_BASE ?? "http://127.0.0.1:8080")
        : new MockApiClient();
  }
  return instance;
}

export function isMockMode(): boolean {
  return (process.env.NEXT_PUBLIC_API_MODE ?? "mock") !== "http";
}
