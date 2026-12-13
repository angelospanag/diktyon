// Fetch wrapper used by the Orval-generated client (see orval.config.ts).
// Spec paths already start with /api, so the browser calls them relative to
// the page and the Next.js proxy (app/api/[...path]/route.ts) forwards them.
// Server code (e.g. generateMetadata) calls the Go API directly via API_URL
// and can pass Next.js fetch options, e.g. { next: { revalidate: 3600 } }.
// Non-2xx responses throw the parsed body.

export type ErrorType<E> = E;
export type BodyType<B> = B;

function baseUrl() {
  return typeof window === "undefined"
    ? (process.env.API_URL ?? "http://localhost:8080")
    : "";
}

async function parseBody(res: Response): Promise<unknown> {
  if (res.status === 204) return undefined;
  const text = await res.text();
  if (!text) return undefined;
  const contentType = res.headers.get("content-type") ?? "";
  return contentType.includes("json") ? JSON.parse(text) : text;
}

export async function customFetch<T>(
  url: string,
  options: RequestInit = {},
): Promise<T> {
  const res = await fetch(`${baseUrl()}${url}`, options);
  const body = await parseBody(res);
  if (!res.ok) throw body ?? { status: res.status, detail: res.statusText };
  return body as T;
}
