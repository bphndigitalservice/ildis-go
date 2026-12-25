import { useState } from "react";
import { AdminLayout } from "../../../components/AdminLayout";

interface VerificationNote {
  id: number;
  document_id: number;
  note: string;
  created_at?: string | null;
}

interface ActivityLog {
  id: number;
  action?: string | null;
  description?: string | null;
  created_at?: string | null;
}

interface VisitorStat {
  id: number;
  stat_type: string;
  stat_date: string;
  total_visits: number;
  unique_visits: number;
}

export default function ReportsIndex({
  verification_notes = [],
  activity_logs = [],
  visitor_stats = [],
}: {
  verification_notes: VerificationNote[];
  activity_logs: ActivityLog[];
  visitor_stats: VisitorStat[];
}) {
  const [feedMessage, setFeedMessage] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function triggerFeed() {
    setLoading(true);
    setFeedMessage(null);
    try {
      const res = await fetch("/admin/reports/feed", {
        method: "POST",
        headers: { "X-Requested-With": "XMLHttpRequest" },
      });
      const data = await res.json();
      setFeedMessage(
        res.ok
          ? `Feed JDIHN berhasil diperbarui (${data.count} dokumen).`
          : `Gagal memperbarui feed.`
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <AdminLayout title="Laporan, Audit & Feed JDIHN">
      <section className="bg-white rounded-lg border border-slate-200 p-6 mb-6 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="text-base font-semibold text-slate-900">Integrasi Feed JDIHN</h2>
          <p className="text-sm text-slate-600">
            Regenerasi file <code>/feed/document.json</code> secara manual dari dokumen yang sudah terpublikasi.
          </p>
          {feedMessage && <p className="text-sm text-emerald-700 mt-2">{feedMessage}</p>}
        </div>
        <button
          type="button"
          onClick={triggerFeed}
          disabled={loading}
          className="px-4 py-2 rounded-md bg-emerald-600 text-white text-sm font-medium hover:bg-emerald-700 cursor-pointer"
        >
          {loading ? "Memproses..." : "Generate Feed JDIHN"}
        </button>
      </section>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <section className="bg-white rounded-lg border border-slate-200 p-6">
          <h2 className="text-base font-semibold text-slate-900 mb-3">Catatan Verifikasi Terbaru</h2>
          <ul className="divide-y divide-slate-100 text-sm">
            {verification_notes.map((n) => (
              <li key={n.id} className="py-2">
                <span className="text-xs font-mono text-slate-500 mr-2">Doc #{n.document_id}</span>
                {n.note}
              </li>
            ))}
            {verification_notes.length === 0 && (
              <li className="py-4 text-slate-500">Belum ada catatan verifikasi.</li>
            )}
          </ul>
        </section>

        <section className="bg-white rounded-lg border border-slate-200 p-6">
          <h2 className="text-base font-semibold text-slate-900 mb-3">Statistik Pengunjung</h2>
          <table className="w-full text-sm text-left">
            <thead className="border-b border-slate-200 text-slate-600">
              <tr>
                <th className="py-1.5">Periode</th>
                <th className="py-1.5">Tanggal</th>
                <th className="py-1.5 text-right">Total</th>
                <th className="py-1.5 text-right">Unik</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {visitor_stats.map((s) => (
                <tr key={s.id}>
                  <td className="py-1.5">{s.stat_type}</td>
                  <td className="py-1.5 text-slate-600">{s.stat_date}</td>
                  <td className="py-1.5 text-right">{s.total_visits}</td>
                  <td className="py-1.5 text-right">{s.unique_visits}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      </div>

      <section className="bg-white rounded-lg border border-slate-200 p-6 mt-6">
        <h2 className="text-base font-semibold text-slate-900 mb-3">Log Aktivitas ({activity_logs.length})</h2>
        <ul className="divide-y divide-slate-100 text-sm">
          {activity_logs.map((l) => (
            <li key={l.id} className="py-2 flex justify-between gap-4">
              <span>
                <strong className="mr-2">{l.action}</strong>
                {l.description}
              </span>
              <span className="text-xs text-slate-400">{l.created_at ?? ""}</span>
            </li>
          ))}
        </ul>
      </section>
    </AdminLayout>
  );
}
