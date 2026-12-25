import { Link, router, useForm } from "@inertiajs/react";
import { AdminLayout } from "../../../components/AdminLayout";

interface DocumentData {
  id: number;
  document_type_code: number;
  title: string;
  publication_year?: string | null;
  teu?: string | null;
  abstract?: string | null;
  is_published: boolean;
}

interface Attachment {
  id: number;
  title: string;
  file_path?: string | null;
}

interface VerificationNote {
  id: number;
  note: string;
  created_at?: string | null;
}

export default function DocumentFormPage({
  document,
  regulation,
  attachments = [],
  verification_notes = [],
}: {
  document?: DocumentData | null;
  regulation?: { regulation_number?: string | null } | null;
  attachments?: Attachment[];
  verification_notes?: VerificationNote[];
}) {
  const isEdit = Boolean(document);

  const form = useForm({
    document_type_code: document?.document_type_code ?? 1,
    title: document?.title ?? "",
    publication_year: document?.publication_year ?? "",
    regulation_number: regulation?.regulation_number ?? "",
    teu: document?.teu ?? "",
    abstract: document?.abstract ?? "",
    is_published: document?.is_published ?? false,
  });

  const uploadForm = useForm<{ title: string; file: File | null }>({
    title: "",
    file: null,
  });

  const publishForm = useForm({
    note: "",
  });

  function submitDocument(e: React.FormEvent) {
    e.preventDefault();
    if (isEdit && document) {
      form.put(`/admin/documents/${document.id}`);
    } else {
      form.post("/admin/documents");
    }
  }

  function submitAttachment(e: React.FormEvent) {
    e.preventDefault();
    if (!document) return;
    uploadForm.post(`/admin/documents/${document.id}/attachments`, {
      forceFormData: true,
      onSuccess: () => uploadForm.reset(),
    });
  }

  function submitPublish(e: React.FormEvent) {
    e.preventDefault();
    if (!document) return;
    publishForm.post(`/admin/documents/${document.id}/publish`, {
      onSuccess: () => publishForm.reset(),
    });
  }

  return (
    <AdminLayout title={isEdit ? `Edit Dokumen #${document?.id}` : "Tambah Dokumen Baru"}>
      <div className="mb-4">
        <Link href="/admin/documents" className="text-sm text-slate-600 hover:text-slate-900">
          ← Kembali ke Daftar Dokumen
        </Link>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <form
          onSubmit={submitDocument}
          className="lg:col-span-2 bg-white rounded-lg border border-slate-200 p-6 space-y-4"
        >
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Tipe Dokumen</label>
            <select
              value={form.data.document_type_code}
              onChange={(e) => form.setData("document_type_code", Number(e.target.value))}
              className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
            >
              <option value={1}>Peraturan Perundang-undangan</option>
              <option value={2}>Monografi Hukum</option>
              <option value={3}>Artikel Hukum</option>
              <option value={4}>Putusan Pengadilan</option>
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Judul</label>
            <input
              type="text"
              value={form.data.title}
              onChange={(e) => form.setData("title", e.target.value)}
              required
              className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
            />
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Tahun</label>
              <input
                type="text"
                value={form.data.publication_year}
                onChange={(e) => form.setData("publication_year", e.target.value)}
                className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Nomor Peraturan</label>
              <input
                type="text"
                value={form.data.regulation_number}
                onChange={(e) => form.setData("regulation_number", e.target.value)}
                className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
              />
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">TEU Badan / Pengarang</label>
            <input
              type="text"
              value={form.data.teu}
              onChange={(e) => form.setData("teu", e.target.value)}
              className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Abstrak</label>
            <textarea
              rows={4}
              value={form.data.abstract}
              onChange={(e) => form.setData("abstract", e.target.value)}
              className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
            />
          </div>

          <label className="flex items-center gap-2 text-sm text-slate-700">
            <input
              type="checkbox"
              checked={form.data.is_published}
              onChange={(e) => form.setData("is_published", e.target.checked)}
            />
            Publikasikan dokumen
          </label>

          <button
            type="submit"
            disabled={form.processing}
            className="px-4 py-2 rounded-md bg-slate-900 text-white text-sm font-medium hover:bg-slate-800 cursor-pointer"
          >
            {isEdit ? "Simpan Perubahan" : "Simpan Dokumen"}
          </button>
        </form>

        {isEdit && document && (
          <div className="space-y-6">
            <section className="bg-white rounded-lg border border-slate-200 p-5 space-y-3">
              <h2 className="text-sm font-semibold text-slate-900">Verifikasi & Publikasi</h2>
              <form onSubmit={submitPublish} className="space-y-3">
                <textarea
                  rows={3}
                  required
                  placeholder="Catatan verifikasi..."
                  value={publishForm.data.note}
                  onChange={(e) => publishForm.setData("note", e.target.value)}
                  className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
                />
                <button
                  type="submit"
                  disabled={publishForm.processing}
                  className="w-full px-3 py-2 rounded-md bg-emerald-600 text-white text-sm font-medium hover:bg-emerald-700 cursor-pointer"
                >
                  Verifikasi & Publikasikan
                </button>
              </form>
              {verification_notes.length > 0 && (
                <ul className="pt-2 border-t border-slate-100 space-y-2 text-xs text-slate-600">
                  {verification_notes.map((n) => (
                    <li key={n.id} className="bg-slate-50 rounded p-2">
                      {n.note}
                    </li>
                  ))}
                </ul>
              )}
            </section>

            <section className="bg-white rounded-lg border border-slate-200 p-5 space-y-3">
              <h2 className="text-sm font-semibold text-slate-900">Lampiran Dokumen</h2>
              <form onSubmit={submitAttachment} className="space-y-3">
                <input
                  type="text"
                  placeholder="Judul lampiran"
                  value={uploadForm.data.title}
                  onChange={(e) => uploadForm.setData("title", e.target.value)}
                  className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
                />
                <input
                  type="file"
                  onChange={(e) => uploadForm.setData("file", e.target.files?.[0] ?? null)}
                  className="w-full text-sm"
                />
                <button
                  type="submit"
                  disabled={uploadForm.processing}
                  className="w-full px-3 py-2 rounded-md bg-slate-800 text-white text-sm font-medium hover:bg-slate-700 cursor-pointer"
                >
                  Unggah Lampiran
                </button>
              </form>

              {attachments.length > 0 && (
                <ul className="pt-2 border-t border-slate-100 space-y-2 text-xs">
                  {attachments.map((att) => (
                    <li key={att.id} className="flex items-center justify-between gap-2">
                      <span className="truncate text-slate-700">{att.title}</span>
                      <button
                        type="button"
                        onClick={() =>
                          router.delete(`/admin/documents/${document.id}/attachments/${att.id}`)
                        }
                        className="text-rose-600 hover:underline shrink-0 cursor-pointer"
                      >
                        Hapus
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          </div>
        )}
      </div>
    </AdminLayout>
  );
}
