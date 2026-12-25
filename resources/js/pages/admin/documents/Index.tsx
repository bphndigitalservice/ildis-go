import { Link, router } from "@inertiajs/react";
import { useState } from "react";
import { AdminLayout } from "../../../components/AdminLayout";

interface DocumentRow {
  id: number;
  document_type_code: number;
  title: string;
  slug?: string | null;
  publication_year?: string | null;
  is_published: boolean;
}

const typeLabels: Record<number, string> = {
  1: "Peraturan",
  2: "Monografi",
  3: "Artikel",
  4: "Putusan",
};

export default function DocumentsIndex({
  documents = [],
  filters = { q: "", type: "" },
}: {
  documents: DocumentRow[];
  filters: { q: string; type: string };
}) {
  const [q, setQ] = useState(filters.q ?? "");
  const [type, setType] = useState(filters.type ?? "");

  function handleFilter(e: React.FormEvent) {
    e.preventDefault();
    router.get("/admin/documents", { q, type }, { preserveState: true });
  }

  return (
    <AdminLayout title="Dokumen Hukum">
      <div className="flex flex-wrap items-center justify-between gap-4 mb-6">
        <form onSubmit={handleFilter} className="flex flex-wrap items-center gap-2">
          <input
            type="text"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Cari judul atau TEU..."
            className="border border-slate-300 rounded-md px-3 py-2 text-sm bg-white w-64"
          />
          <select
            value={type}
            onChange={(e) => setType(e.target.value)}
            className="border border-slate-300 rounded-md px-3 py-2 text-sm bg-white"
          >
            <option value="">Semua Tipe</option>
            <option value="1">Peraturan</option>
            <option value="2">Monografi</option>
            <option value="3">Artikel</option>
            <option value="4">Putusan</option>
          </select>
          <button
            type="submit"
            className="px-4 py-2 rounded-md bg-slate-800 text-white text-sm font-medium hover:bg-slate-700 cursor-pointer"
          >
            Filter
          </button>
        </form>

        <Link
          href="/admin/documents/create"
          className="px-4 py-2 rounded-md bg-emerald-600 text-white text-sm font-medium hover:bg-emerald-700"
        >
          + Tambah Dokumen
        </Link>
      </div>

      <div className="bg-white rounded-lg border border-slate-200 overflow-x-auto">
        <table className="w-full text-sm text-left">
          <thead className="bg-slate-50 border-b border-slate-200 text-slate-600">
            <tr>
              <th className="px-4 py-3 font-medium">ID</th>
              <th className="px-4 py-3 font-medium">Tipe</th>
              <th className="px-4 py-3 font-medium">Judul</th>
              <th className="px-4 py-3 font-medium">Tahun</th>
              <th className="px-4 py-3 font-medium">Status</th>
              <th className="px-4 py-3 font-medium text-right">Aksi</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {documents.map((doc) => (
              <tr key={doc.id} className="hover:bg-slate-50">
                <td className="px-4 py-3 text-slate-500">{doc.id}</td>
                <td className="px-4 py-3">{typeLabels[doc.document_type_code] ?? doc.document_type_code}</td>
                <td className="px-4 py-3 font-medium text-slate-900">{doc.title}</td>
                <td className="px-4 py-3 text-slate-600">{doc.publication_year ?? "-"}</td>
                <td className="px-4 py-3">
                  <span
                    className={`inline-block px-2 py-0.5 text-xs font-medium rounded ${
                      doc.is_published
                        ? "bg-emerald-100 text-emerald-800"
                        : "bg-amber-100 text-amber-800"
                    }`}
                  >
                    {doc.is_published ? "Publik" : "Draft"}
                  </span>
                </td>
                <td className="px-4 py-3 text-right space-x-3">
                  <Link
                    href={`/admin/documents/${doc.id}/edit`}
                    className="text-blue-600 hover:underline font-medium"
                  >
                    Edit
                  </Link>
                  <button
                    type="button"
                    onClick={() => router.delete(`/admin/documents/${doc.id}`)}
                    className="text-rose-600 hover:underline font-medium cursor-pointer"
                  >
                    Hapus
                  </button>
                </td>
              </tr>
            ))}
            {documents.length === 0 && (
              <tr>
                <td colSpan={6} className="px-4 py-8 text-center text-slate-500">
                  Belum ada dokumen.
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
    </AdminLayout>
  );
}
