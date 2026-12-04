import type { Metadata } from "next";
import { AuthFrame } from "@/components/AuthFrame";
import { AcceptInvitation } from "../undangan/AcceptInvitation";

export const metadata: Metadata = { title: "Reset kata sandi" };

// Lupa kata sandi admin (V-2): tautan sekali pakai dari Super Admin (#token=...).
export default function ResetKataSandiPage() {
  return (
    <AuthFrame>
      <AcceptInvitation reset />
    </AuthFrame>
  );
}
