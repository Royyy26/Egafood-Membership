import Link from "next/link";
import { Icon } from "@/components/Icon";

export default function NotFound() {
  return (
    <div className="a-card a-ph">
      <div className="a-empty">
        <Icon id="i-search" />
        <h3>Halaman tidak ditemukan</h3>
        <p>Alamat ini tidak ada di web admin. Pilih menu di samping untuk melanjutkan.</p>
        <div className="a-acts">
          <Link className="a-btn sec" href="/">Ke halaman awal</Link>
        </div>
      </div>
    </div>
  );
}
