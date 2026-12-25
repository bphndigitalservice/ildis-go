import { router, useForm } from "@inertiajs/react";
import { AdminLayout } from "../../../components/AdminLayout";

interface NewsRow {
  id: number;
  title: string;
  is_published: boolean;
}

interface SettingRow {
  id: number;
  key: string;
  value?: string | null;
}

interface FeedbackRow {
  id: number;
  sender_name: string;
  comment: string;
  status: string;
}

export default function CmsIndex({
  news = [],
  settings = [],
  feedback = [],
}: {
  news: NewsRow[];
  settings: SettingRow[];
  feedback: FeedbackRow[];
}) {
  const newsForm = useForm({ title: "", body: "", is_published: true });
  const settingForm = useForm({ key: "", value: "" });

  function submitNews(e: React.FormEvent) {
    e.preventDefault();
    newsForm.post("/admin/cms/news", { onSuccess: () => newsForm.reset() });
  }

  function submitSetting(e: React.FormEvent) {
    e.preventDefault();
    settingForm.post("/admin/cms/settings", { onSuccess: () => settingForm.reset() });
  }

  return (
    <AdminLayout title="CMS, Berita & Moderasi">
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <section className="bg-white rounded-lg border border-slate-200 p-6 space-y-4">
          <h2 className="text-base font-semibold text-slate-900">Berita ({news.length})</h2>
          <form onSubmit={submitNews} className="space-y-3">
            <input
              type="text"
              required
              placeholder="Judul berita"
              value={newsForm.data.title}
              onChange={(e) => newsForm.setData("title", e.target.value)}
              className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
            />
            <textarea
              rows={3}
              required
              placeholder="Isi berita"
              value={newsForm.data.body}
              onChange={(e) => newsForm.setData("body", e.target.value)}
              className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
            />
            <button
              type="submit"
              disabled={newsForm.processing}
              className="px-4 py-2 rounded-md bg-slate-900 text-white text-sm font-medium cursor-pointer"
            >
              Publikasikan Berita
            </button>
          </form>
          <ul className="divide-y divide-slate-100 text-sm">
            {news.map((n) => (
              <li key={n.id} className="py-2 flex justify-between">
                <span>{n.title}</span>
                <span className="text-xs text-slate-500">{n.is_published ? "Publik" : "Draft"}</span>
              </li>
            ))}
          </ul>
        </section>

        <div className="space-y-6">
          <section className="bg-white rounded-lg border border-slate-200 p-6 space-y-4">
            <h2 className="text-base font-semibold text-slate-900">Pengaturan Situs</h2>
            <form onSubmit={submitSetting} className="flex gap-2">
              <input
                type="text"
                required
                placeholder="Key"
                value={settingForm.data.key}
                onChange={(e) => settingForm.setData("key", e.target.value)}
                className="w-1/3 border border-slate-300 rounded-md px-3 py-2 text-sm"
              />
              <input
                type="text"
                placeholder="Value"
                value={settingForm.data.value}
                onChange={(e) => settingForm.setData("value", e.target.value)}
                className="flex-1 border border-slate-300 rounded-md px-3 py-2 text-sm"
              />
              <button
                type="submit"
                className="px-3 py-2 rounded-md bg-slate-900 text-white text-sm font-medium cursor-pointer"
              >
                Simpan
              </button>
            </form>
            <ul className="divide-y divide-slate-100 text-xs">
              {settings.map((s) => (
                <li key={s.id} className="py-1.5 flex justify-between">
                  <code className="font-mono text-slate-700">{s.key}</code>
                  <span className="text-slate-500">{s.value ?? ""}</span>
                </li>
              ))}
            </ul>
          </section>

          <section className="bg-white rounded-lg border border-slate-200 p-6 space-y-3">
            <h2 className="text-base font-semibold text-slate-900">Moderasi Masukan ({feedback.length})</h2>
            <ul className="divide-y divide-slate-100 text-sm">
              {feedback.map((f) => (
                <li key={f.id} className="py-2 flex items-center justify-between gap-2">
                  <div>
                    <div className="font-medium text-slate-900">{f.sender_name}</div>
                    <div className="text-xs text-slate-600">{f.comment}</div>
                  </div>
                  {f.status !== "approved" ? (
                    <button
                      type="button"
                      onClick={() => router.post(`/admin/cms/feedback/${f.id}/approve`)}
                      className="text-xs px-2.5 py-1 rounded bg-emerald-600 text-white cursor-pointer"
                    >
                      Setujui
                    </button>
                  ) : (
                    <span className="text-xs text-emerald-700">Disetujui</span>
                  )}
                </li>
              ))}
            </ul>
          </section>
        </div>
      </div>
    </AdminLayout>
  );
}
