"use client";

import { useMemo, useState } from "react";
import { Icon } from "@/components/Icon";
import { isApiError, request } from "@/lib/client/api";
import { errText, useAuthFail, useToast } from "../accurate/common";
import { Empty, ErrorCard, type PageMeta, pts, TableFoot, useFetch } from "../_lengkap/shared";

type Entry = { rank: number; member_id: string; name: string; points: number };
type Review = { year: number; winners: Entry[]; note: string; reviewer: string; reviewed_at: string };
type Board = {
  data: { year: number; rankings: Entry[]; winner_candidates: Entry[]; review: Review | null };
  meta: PageMeta;
};

const PAGE_SIZE = 50;
const dateTime = new Intl.DateTimeFormat("id-ID", { dateStyle: "medium", timeStyle: "short" });

export function LeaderboardScreen({ canReview }: { canReview: boolean }) {
  const currentYear = new Date().getFullYear();
  const [year, setYear] = useState(currentYear);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [selected, setSelected] = useState<string[]>([]);
  const [note, setNote] = useState("");
  const [saving, setSaving] = useState(false);
  const [toastEl, toast] = useToast();
  const fail = useAuthFail();
  const url = useMemo(() => `/api/bff/leaderboards/${year}?page=${page}&page_size=${PAGE_SIZE}`, [year, page]);
  const { data, error, busy } = useFetch<Board>(url, reload);
  const board = data?.data;
  const isClosed = year < currentYear;

  function chooseYear(value: number) {
    setYear(value);
    setPage(1);
    setSelected([]);
    setNote("");
  }

  function toggle(id: string) {
    setSelected((current) => current.includes(id) ? current.filter((value) => value !== id) : [...current, id]);
  }

  async function review() {
    if (selected.length !== 5 || note.trim().length < 5 || saving) return;
    setSaving(true);
    try {
      await request("POST", `/api/bff/leaderboards/${year}`, {
        winner_ids: selected,
        note: note.trim(),
      }, { "idempotency-key": crypto.randomUUID() });
      setSelected([]);
      setNote("");
      setReload((value) => value + 1);
      toast({ text: `Pemenang leaderboard ${year} dikonfirmasi.` });
    } catch (e) {
      if (!fail(e)) toast({ text: isApiError(e) ? errText(e) : "Pemenang belum bisa dikonfirmasi. Coba lagi.", err: true });
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="lk">
      {toastEl}
      <div className="a-pagehd">
        <div className="t">
          <h1 className="a-h1">Leaderboard tahunan</h1>
          <p className="a-sm">Peringkat berdasarkan poin bersih yang diposting pada tahun kalender. Seri berbagi peringkat.</p>
        </div>
        <label className="a-in">
          <span className="sr-only">Tahun leaderboard</span>
          <select aria-label="Tahun leaderboard" value={year} onChange={(event) => chooseYear(Number(event.target.value))}>
            {Array.from({ length: currentYear - 1999 }, (_, index) => currentYear - index).map((value) =>
              <option key={value} value={value}>{value}</option>)}
          </select>
        </label>
      </div>

      {error ? <ErrorCard title="Leaderboard tidak bisa dimuat" text={error} onRetry={() => setReload((value) => value + 1)} /> : (
        <>
          <section className="a-card lk-card" aria-label={`Peringkat ${year}`}>
            <div className="a-tbl-wrap">
              <table className="a-tbl lk-tbl">
                <thead><tr><th style={{ width: 100 }}>Peringkat</th><th>Member</th><th className="n" style={{ width: 180 }}>Total poin</th></tr></thead>
                <tbody>
                  {(board?.rankings ?? []).map((entry) => (
                    <tr key={entry.member_id}>
                      <td><strong>#{pts.format(entry.rank)}</strong></td>
                      <td>{entry.name}</td>
                      <td className="n"><strong>{pts.format(entry.points)}</strong></td>
                    </tr>
                  ))}
                </tbody>
              </table>
              {board && board.rankings.length === 0 && <Empty icon="i-chart" title="Belum ada peringkat untuk tahun ini" />}
            </div>
            <TableFoot meta={data?.meta ?? null} shown={board?.rankings.length ?? 0} busy={busy} onPage={setPage} unit="member" />
          </section>

          {board?.review ? (
            <section className="a-card lk-card" aria-labelledby="winner-review-title">
              <h2 className="a-h2" id="winner-review-title">Pemenang terkonfirmasi · {year}</h2>
              <p className="a-sm">Dikonfirmasi {dateTime.format(new Date(board.review.reviewed_at))} oleh {board.review.reviewer}</p>
              <ol>{board.review.winners.map((winner) =>
                <li key={winner.member_id}>#{winner.rank} {winner.name} — {pts.format(winner.points)} poin</li>)}</ol>
              <p className="a-sm">Catatan: {board.review.note}</p>
            </section>
          ) : isClosed && canReview ? (
            <section className="a-card lk-card" aria-labelledby="winner-review-title">
              <h2 className="a-h2" id="winner-review-title">Tinjau lima pemenang</h2>
              <p className="a-sm">Pilih tepat lima kandidat dari peringkat lima besar. Semua kandidat yang seri di batas peringkat kelima ditampilkan.</p>
              {(board?.winner_candidates.length ?? 0) === 0 ? <Empty icon="i-chart" title="Belum ada kandidat dengan poin positif" /> : (
                <div className="a-tbl-wrap">
                  <table className="a-tbl lk-tbl">
                    <thead><tr><th>Pilih</th><th>Peringkat</th><th>Member</th><th className="n">Total poin</th></tr></thead>
                    <tbody>{board?.winner_candidates.map((candidate) => (
                      <tr key={candidate.member_id}>
                        <td><input
                          type="checkbox"
                          aria-label={`Pilih ${candidate.name} sebagai pemenang`}
                          checked={selected.includes(candidate.member_id)}
                          disabled={!selected.includes(candidate.member_id) && selected.length >= 5}
                          onChange={() => toggle(candidate.member_id)}
                        /></td>
                        <td>#{candidate.rank}</td>
                        <td>{candidate.name}</td>
                        <td className="n">{pts.format(candidate.points)}</td>
                      </tr>
                    ))}</tbody>
                  </table>
                </div>
              )}
              <label className="a-field" htmlFor="leaderboard-review-note">
                <span>Catatan review</span>
                <textarea id="leaderboard-review-note" minLength={5} maxLength={500} value={note}
                  onChange={(event) => setNote(event.target.value)} />
              </label>
              <p className="a-sm">{selected.length}/5 pemenang dipilih</p>
              <button type="button" className="a-btn pri" disabled={saving || selected.length !== 5 || note.trim().length < 5 || !board?.winner_candidates.length}
                onClick={review}>
                <Icon id="i-check" />{saving ? "Menyimpan…" : "Konfirmasi pemenang"}
              </button>
            </section>
          ) : !isClosed ? (
            <p className="a-note lk-pend"><Icon id="i-info" /><span className="tx">Review pemenang baru tersedia setelah tahun {year} berakhir.</span></p>
          ) : null}
        </>
      )}
    </div>
  );
}
