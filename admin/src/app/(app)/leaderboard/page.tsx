import type { Metadata } from "next";
import { Placeholder } from "@/components/Placeholder";
import { getMe } from "@/lib/server/me";
import { LeaderboardScreen } from "./LeaderboardScreen";

export const metadata: Metadata = { title: "Leaderboard tahunan" };

export default async function LeaderboardPage() {
  const me = await getMe();
  const permissions = new Set(me.permissions);
  if (!permissions.has("leaderboard:view")) return <Placeholder title="Leaderboard tahunan" group="Poin" denied />;
  if (!me.data_scope.all_databases) {
    return (
      <>
        <div className="a-pagehd"><div className="t"><h1 className="a-h1">Leaderboard tahunan</h1></div></div>
        <div className="a-card"><div className="a-empty">
          <p>Leaderboard bersifat global dan hanya tersedia untuk admin dengan cakupan semua perusahaan.</p>
        </div></div>
      </>
    );
  }
  return <LeaderboardScreen canReview={permissions.has("leaderboard:review")} />;
}
