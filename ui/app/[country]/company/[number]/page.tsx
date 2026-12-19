import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Suspense } from "react";
import { getCompanyGraph } from "@/client/api";
import { Home } from "@/components/Home";

const VALID_COUNTRIES = new Set(["uk"]);

type Props = { params: Promise<{ country: string; number: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { country, number } = await params;
  if (!VALID_COUNTRIES.has(country)) return {};

  // Server-side: lib/custom-fetch.ts calls API_URL directly. A failed lookup
  // falls back to the bare company number rather than failing the page.
  const data = await getCompanyGraph(
    number,
    { country },
    { next: { revalidate: 3600 } },
  ).catch(() => undefined);

  const companyNode = data?.nodes?.find(
    (n) => n.id === `company:${number.toUpperCase()}`,
  );
  const name = companyNode?.label ?? number;

  return {
    title: `${name} — Diktyon`,
    description: `Officers, PSCs and corporate network for ${name} (${number}).`,
  };
}

export default async function CompanyPage({ params }: Props) {
  const { country, number } = await params;
  if (!VALID_COUNTRIES.has(country)) notFound();

  return (
    <Suspense>
      <Home rootCompany={number} />
    </Suspense>
  );
}
