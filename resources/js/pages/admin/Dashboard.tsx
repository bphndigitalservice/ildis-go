import { Link } from "@inertiajs/react";
import { AdminLayout } from "../../components/AdminLayout";

interface Summary {
  total_documents: number;
  published_documents: number;
  unpublished_documents: number;
  draft_regulations: number;
  total_users: number;
  pending_feedback: number;
}

interface ActivityLog {
  id: number;
  controller?: string | null;
  action?: string | null;
  description?: string | null;
  created_at?: string | null;
}

export default function Dashboard({
  summary,
  recent_logs = [],
}: {
  summary: Summary;
  recent_logs: ActivityLog[];
}) {
  const cards = [
    { label: "Total Dokumen", value: summary.total_documents, href: "/admin/documents" },
    { label: "Terpublikasi", value: summary.published_documents, href: "/admin/documents" },
    { label: "Belum Dipublikasi", value: summary.unpublished_documents, href: "/admin/documents" },
    { label: "Rancangan PUU", value: summary.draft_regulations, href: "/admin/legislation" },
    { label: "Pengguna", value: summary.total_users, href: "/admin/users" },
    { label: "Masukan Menunggu", value: summary.pending_feedback, href: "/admin/cms" },
  ];

  return (
    <AdminLayout title="Dashboard">
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 mb-8">
        {cards.map((card) => (
          <Link
            key={card.label}
            href={card.href}
            className="bg-white rounded-lg border border-slate-200 p-5 hover:border-slate-300 transition-colors"
          >
            <div className="text-sm text-slate-500">{card.label}</div>
            <div className="text-3xl font-bold text-slate-900 mt-1">{card.value}</div>
          </Link>
        ))}
      </div>

      <section className="bg-white rounded-lg border border-slate-200 p-6">
        <h2 className="text-base font-semibold text-slate-900 mb-4">Aktivitas Terbaru</h2>
        {recent_logs.length === 0 ? (
          <p className="text-sm text-slate-500">Belum ada aktivitas tercatat.</p>
        ) : (
          <ul className="divide-y divide-slate-100 text-sm">
            {recent_logs.map((log) => (
              <li key={log.id} className="py-2.5 flex items-center justify-between gap-4">
                <div>
                  <span className="inline-block px-2 py-0.5 text-xs font-medium rounded bg-slate-100 text-slate-700 mr-2">
                    {log.action ?? "event"}
                  </span>
                  <span className="text-slate-800">{log.description ?? "-"}</span>
                </div>
                <span className="text-xs text-slate-400 shrink-0">{log.created_at ?? ""}</span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </AdminLayout>
  );
}
