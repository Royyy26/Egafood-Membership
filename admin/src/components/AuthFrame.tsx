/** Kerangka layar masuk, undangan, dan halaman publik (komponen a-card dari fondasi admin). */
export function AuthFrame({ children, wide, sub = "Web admin", foot }: {
  children: React.ReactNode;
  wide?: boolean;
  sub?: string;
  foot?: React.ReactNode;
}) {
  return (
    <div className="auth">
      <main className="auth-main">
        <div className={"a-card auth-card" + (wide ? " wide" : "")}>
          <div className="auth-brand">
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src="/egafood-logo.webp" alt="Egafood" />
            <span><b>Program Loyalitas</b><small>{sub}</small></span>
          </div>
          {children}
        </div>
      </main>
      <footer className="auth-foot a-xs">{foot ?? "Khusus admin terdaftar. Setiap masuk dan perubahan data tercatat di audit log."}</footer>
    </div>
  );
}
