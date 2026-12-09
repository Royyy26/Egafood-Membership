import type { Metadata } from "next";
import "@fontsource/inter/400.css";
import "@fontsource/inter/500.css";
import "@fontsource/inter/600.css";
import "@fontsource/inter/700.css";
import "@fontsource/jetbrains-mono/500.css";
import "@/styles/egafood-ui.css";
import "@/styles/egafood-admin.css";
import "@/styles/app.css";
import "@/styles/egafood-v2.css"; // design system v2 (dokumen 47) paling akhir: menimpa gaya dasar dan per layar
import { IconSprite } from "@/components/IconSprite";

export const metadata: Metadata = {
  title: { default: "Ega Vaganza · Web admin", template: "%s · Ega Vaganza" },
  icons: { icon: "/egavaganza-mark.svg" },
  robots: { index: false, follow: false },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="id">
      <body>
        <IconSprite />
        {children}
      </body>
    </html>
  );
}
