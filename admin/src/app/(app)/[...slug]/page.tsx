import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Placeholder } from "@/components/Placeholder";
import { allowed, locate } from "@/lib/nav";
import { getMe } from "@/lib/server/me";

type Props = { params: Promise<{ slug: string[] }> };

const pathOf = (slug: string[]) => "/" + slug.map(encodeURIComponent).join("/");

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const here = locate(pathOf((await params).slug));
  return { title: here?.item?.label ?? here?.group.label ?? "Tidak ditemukan" };
}

// Halaman sementara untuk setiap menu yang belum dibangun. Hanya rute yang ada di menu yang dilayani.
export default async function MenuPage({ params }: Props) {
  const here = locate(pathOf((await params).slug));
  if (!here) notFound();
  const me = await getMe();
  const target = here.item ?? here.group;
  const ok = allowed(new Set(me.permissions), target.anyOf);
  return (
    <Placeholder
      title={target.label}
      group={here.item ? here.group.label : undefined}
      stage={target.stage}
      denied={!ok}
    />
  );
}
