import { defineConfig } from "orval";

export default defineConfig({
  diktyon: {
    input: { target: "../api/openapi.yaml" },
    output: {
      target: "client/api.ts",
      schemas: "client/model",
      client: "react-query",
      httpClient: "fetch",
      clean: true,
      // Spec paths start with /api: the browser calls them relative to the
      // page (the Next.js proxy forwards them); server code such as
      // generateMetadata calls the Go API directly via API_URL.
      baseUrl: {
        runtime:
          'typeof window === "undefined" ? (process.env.API_URL ?? "http://localhost:8080") : ""',
      },
      override: {
        // Return the response body and throw on non-2xx, so TanStack Query
        // gets the data and a typed error ({ status, info: ErrorModel }).
        fetch: {
          includeHttpResponseReturnType: false,
          forceSuccessResponse: true,
        },
        query: { signal: true },
      },
    },
  },
});
