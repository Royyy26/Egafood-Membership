type Props = { id: string; size?: "md" | "sm"; className?: string };

/** Ikon dari sprite design system (design/egafood-icons.js). Dekoratif: label ada di teks atau aria-label pemanggil. */
export function Icon({ id, size, className }: Props) {
  const cls = ["i", size, className].filter(Boolean).join(" ");
  return (
    <svg className={cls} aria-hidden="true">
      <use href={`#${id}`} />
    </svg>
  );
}
