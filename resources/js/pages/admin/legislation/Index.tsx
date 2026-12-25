import { router, useForm } from "@inertiajs/react";
import { AdminLayout } from "../../../components/AdminLayout";

interface Draft {
  id: number;
  title: string;
  year?: string | null;
  is_published: boolean;
}

interface DraftRequest {
  id: number;
  requester_name: string;
  subject?: string | null;
  status: string;
}

export default function LegislationIndex({
  drafts = [],
  requests = [],
}: {
  drafts: Draft[];
  requests: DraftRequest[];
}) {
  const form = useForm({
    title: "",
    year: "",
    summary: "",
    is_published: true,
  });

  function submit(e: React.FormEvent) {
    e.preventDefault();
    form.post("/admin/legislation", { onSuccess: () => form.reset() });
  }

  return (
    <AdminLayout title="Pembentukan PUU">
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2 bg-white rounded-lg border border-slate-200 p-6">
          <h2 className="text-base font-semibold text-slate-900 mb-4">Daftar Rancangan PUU</h2>
          <table className="w-full text-sm text-left">
            <thead className="border-b border-slate-200 text-slate-600">
              <tr>
                <th className="py-2">Judul</th>
                <th className="py-2">Tahun</th>
                <th className="py-2">Status</th>
                <th className="py-2 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {drafts.map((d) => (
                <tr key={d.id}>
                  <td className="py-2.5 font-medium text-slate-900">{d.title}</td>
                  <td className="py-2.5 text-slate-600">{d.year ?? "-"}</td>
                  <td className="py-2.5">{d.is_published ? "Publik" : "Draft"}</td>
                  <td className="py-2.5 text-right">
                    <button
                      type="button"
                      onClick={() => router.delete(`/admin/legislation/${d.id}`)}
                      className="text-rose-600 hover:underline cursor-pointer"
                    >
                      Hapus
                    </button>
                  </td>
                </tr>
              ))}
              {drafts.length === 0 && (
                <tr>
                  <td colSpan={4} className="py-6 text-center text-slate-500">
                    Belum ada rancangan PUU.
                  </td>
                </tr>
              )}
            </tbody>
          </table>

          <h3 className="text-sm font-semibold text-slate-900 mt-8 mb-3">Usulan Masyarakat ({requests.length})</h3>
          <ul className="divide-y divide-slate-100 text-sm">
            {requests.map((req) => (
              <li key={req.id} className="py-2 flex justify-between">
                <span>
                  <strong>{req.requester_name}</strong> — {req.subject ?? "-"}
                </span>
                <span className="text-xs text-slate-500">{req.status}</span>
              </li>
            ))}
          </ul>
        </div>

        <form onSubmit={submit} className="bg-white rounded-lg border border-slate-200 p-6 space-y-4 h-fit">
          <h2 className="text-base font-semibold text-slate-900">Tambah Rancangan</h2>
          <input
            type="text"
            required
            placeholder="Judul rancangan"
            value={form.data.title}
            onChange={(e) => form.setData("title", e.target.value)}
            className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
          />
          <input
            type="text"
            placeholder="Tahun (misal 2026)"
            value={form.data.year}
            onChange={(e) => form.setData("year", e.target.value)}
            className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
          />
          <textarea
            rows={3}
            placeholder="Ringkasan"
            value={form.data.summary}
            onChange={(e) => form.setData("summary", e.target.value)}
            className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
          />
          <button
            type="submit"
            disabled={form.processing}
            className="w-full px-4 py-2 rounded-md bg-slate-900 text-white text-sm font-medium cursor-pointer"
          >
            Simpan
          </button>
        </form>
      </div>
    </AdminLayout>
  );
}
