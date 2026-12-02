import { redirect } from "next/navigation";

// Menu A-09 Verifikasi member digabung ke tab "Menunggu verifikasi" di Daftar member (F-5, dokumen 47). Rute lama
// tetap ada agar tautan yang tersimpan tidak putus.
export default function MemberVerifyPage() {
  redirect("/member?status=PENDING_VERIFICATION");
}
