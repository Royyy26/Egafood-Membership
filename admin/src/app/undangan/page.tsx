import type { Metadata } from "next";
import { AuthFrame } from "@/components/AuthFrame";
import { AcceptInvitation } from "./AcceptInvitation";

export const metadata: Metadata = { title: "Terima undangan" };

export default function UndanganPage() {
  return (
    <AuthFrame>
      <AcceptInvitation localDemoAuth={
        process.env.NODE_ENV !== "production" && process.env.ADMIN_LOCAL_DEMO_AUTH === "true"
      } />
    </AuthFrame>
  );
}
