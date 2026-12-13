import { defineConfig } from "orval";

export default defineConfig({
  diktyon: {
    input: { target: "../api/openapi.yaml" },
    output: {
      target: "client/api.ts",
      schemas: "client/model",
      client: "fetch",
      clean: true,
      override: {
        mutator: { path: "./lib/custom-fetch.ts", name: "customFetch" },
        fetch: { includeHttpResponseReturnType: false },
      },
    },
  },
});
