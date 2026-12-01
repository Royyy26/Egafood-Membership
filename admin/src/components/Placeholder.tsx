import { Icon } from "@/components/Icon";

/**
 * Halaman sementara untuk menu yang layarnya dibangun di tahap berikutnya (dokumen 17 §12).
 * Tidak menampilkan data contoh: isinya hanya judul, status tahap, dan arah ke tahap yang membangunnya.
 */
export function Placeholder({ title, group, denied }: { title: string; group?: string; stage?: string; denied?: boolean }) {
  return (
    <>
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">{title}</h1>
          {group && <p className="a-sm">{group}</p>}
        </div>
      </div>
      <div className="a-card a-ph">
        {denied ? (
          <div className="a-empty">
            <Icon id="i-lock" />
            <h3>Anda tidak punya akses ke halaman ini</h3>
            <p>Role Anda belum mencakup izin untuk halaman ini. Minta Super Admin menambahkannya bila memang diperlukan.</p>
          </div>
        ) : (
          <div className="a-empty">
            <Icon id="i-hourglass" />
            <h3>Layar belum tersedia</h3>
            <p>Menu ini sudah disiapkan, tetapi layarnya belum dibangun. Layar menyusul secara bertahap.</p>
          </div>
        )}
      </div>
    </>
  );
}
