import { HttpApiClient, type ApiClient } from "./api";
import { MockApiClient } from "./mock-api";

let instance: ApiClient | null = null;

export function getApiClient(): ApiClient {
  if (!instance) {
    instance = isMockMode()
      ? new MockApiClient()
      : new HttpApiClient(process.env.NEXT_PUBLIC_API_BASE);
  }
  return instance;
}

export function isMockMode(): boolean {
  return process.env.NEXT_PUBLIC_API_MODE === "mock";
}
