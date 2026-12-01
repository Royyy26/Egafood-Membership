import { redirect } from "next/navigation";
import { AuthFrame } from "@/components/AuthFrame";
import { ResetPasswordForm } from "./ResetPasswordForm";

export default function LocalPasswordResetPage() {
  if (process.env.NODE_ENV === "production" || process.env.ADMIN_LOCAL_DEMO_AUTH !== "true") redirect("/masuk");
  return (
    <AuthFrame>
      <h1 className="a-h2">Reset kata sandi demo</h1>
      <p className="a-sm" style={{ margin: "4px 0 0" }}>Buat kata sandi baru untuk akun admin lokal.</p>
      <ResetPasswordForm />
    </AuthFrame>
  );
}
