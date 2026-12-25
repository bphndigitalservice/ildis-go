import { router, useForm } from "@inertiajs/react";
import { AdminLayout } from "../../../components/AdminLayout";

interface NamedItem {
  id: number;
  name: string;
}

export default function ReferenceIndex({
  document_types = [],
  legal_fields = [],
  languages = [],
  publishers = [],
  initiators = [],
}: {
  document_types: NamedItem[];
  legal_fields: NamedItem[];
  languages: NamedItem[];
  publishers: NamedItem[];
  initiators: NamedItem[];
}) {
  const form = useForm({ name: "" });

  function submitLegalField(e: React.FormEvent) {
    e.preventDefault();
    form.post("/admin/reference/legal-fields", { onSuccess: () => form.reset() });
  }

  return (
    <AdminLayout title="Data Referensi & Taksonomi">
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <section className="bg-white rounded-lg border border-slate-200 p-6 space-y-4">
          <h2 className="text-base font-semibold text-slate-900">Bidang Hukum ({legal_fields.length})</h2>
          <form onSubmit={submitLegalField} className="flex gap-2">
            <input
              type="text"
              required
              placeholder="Nama bidang hukum baru..."
              value={form.data.name}
              onChange={(e) => form.setData("name", e.target.value)}
              className="flex-1 border border-slate-300 rounded-md px-3 py-2 text-sm"
            />
            <button
              type="submit"
              disabled={form.processing}
              className="px-4 py-2 rounded-md bg-slate-900 text-white text-sm font-medium cursor-pointer"
            >
              Tambah
            </button>
          </form>
          <ul className="divide-y divide-slate-100 text-sm">
            {legal_fields.map((item) => (
              <li key={item.id} className="py-2 flex items-center justify-between">
                <span>{item.name}</span>
                <button
                  type="button"
                  onClick={() => router.delete(`/admin/reference/legal-fields/${item.id}`)}
                  className="text-xs text-rose-600 hover:underline cursor-pointer"
                >
                  Hapus
                </button>
              </li>
            ))}
          </ul>
        </section>

        <section className="bg-white rounded-lg border border-slate-200 p-6 space-y-4">
          <h2 className="text-base font-semibold text-slate-900">Ringkasan Master Referensi</h2>
          <dl className="divide-y divide-slate-100 text-sm">
            <div className="py-2.5 flex justify-between">
              <dt className="text-slate-600">Jenis Dokumen</dt>
              <dd className="font-semibold">{document_types.length}</dd>
            </div>
            <div className="py-2.5 flex justify-between">
              <dt className="text-slate-600">Bahasa</dt>
              <dd className="font-semibold">{languages.length}</dd>
            </div>
            <div className="py-2.5 flex justify-between">
              <dt className="text-slate-600">Penerbit</dt>
              <dd className="font-semibold">{publishers.length}</dd>
            </div>
            <div className="py-2.5 flex justify-between">
              <dt className="text-slate-600">Pemrakarsa</dt>
              <dd className="font-semibold">{initiators.length}</dd>
            </div>
          </dl>
        </section>
      </div>
    </AdminLayout>
  );
}
