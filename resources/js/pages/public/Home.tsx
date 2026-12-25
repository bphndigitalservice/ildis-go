import { Head, Link, router } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import PublicLayout from '../../components/PublicLayout';

interface TypeCount {
    document_type_code: number;
    count: number;
}

interface DocSummary {
    id: number;
    document_type_code: number;
    title: string;
    slug?: string | null;
    publication_year?: string | null;
}

interface NewsItem {
    id: number;
    title: string;
    slug?: string | null;
    published_date: string;
}

interface Props {
    counts: TypeCount[];
    latestDocs: DocSummary[];
    latestNews: NewsItem[];
}

const typeLabels: Record<number, { label: string; path: string }> = {
    1: { label: 'Peraturan', path: '/peraturan' },
    2: { label: 'Monografi', path: '/monografi' },
    3: { label: 'Artikel', path: '/artikel' },
    4: { label: 'Putusan', path: '/putusan' },
};

export default function Home({ counts = [], latestDocs = [], latestNews = [] }: Props) {
    const [q, setQ] = useState('');

    function handleSearch(e: FormEvent) {
        e.preventDefault();
        router.get('/dokumen', { q });
    }

    const countMap = new Map(counts.map((c) => [c.document_type_code, c.count]));

    return (
        <PublicLayout>
            <Head title="Beranda" />
            <section className="rounded-2xl bg-slate-900 text-white p-8 mb-8">
                <h1 className="text-3xl font-bold mb-2">Jaringan Dokumentasi dan Informasi Hukum</h1>
                <p className="text-slate-300 mb-6">Cari peraturan perundang-undangan, monografi, artikel hukum, dan putusan.</p>
                <form onSubmit={handleSearch} className="flex gap-2 max-w-2xl">
                    <input
                        type="text"
                        value={q}
                        onChange={(e) => setQ(e.target.value)}
                        placeholder="Cari judul, nomor peraturan, atau subjek..."
                        className="flex-1 rounded-lg bg-white px-4 py-2.5 text-sm text-slate-900 focus:outline-none"
                    />
                    <button type="submit" className="rounded-lg bg-blue-600 px-5 py-2.5 text-sm font-medium text-white hover:bg-blue-500">
                        Cari
                    </button>
                </form>
            </section>

            <section className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-10">
                {[1, 2, 3, 4].map((code) => (
                    <Link
                        key={code}
                        href={typeLabels[code].path}
                        className="rounded-xl bg-white p-5 border border-slate-200 hover:border-slate-400 transition"
                    >
                        <div className="text-2xl font-bold text-slate-900">{countMap.get(code) ?? 0}</div>
                        <div className="text-sm text-slate-600">{typeLabels[code].label}</div>
                    </Link>
                ))}
            </section>

            <div className="grid md:grid-cols-2 gap-8">
                <section>
                    <h2 className="text-lg font-semibold mb-4">Dokumen Terbaru</h2>
                    <div className="space-y-3">
                        {latestDocs.map((d) => {
                            const seg = typeLabels[d.document_type_code]?.path ?? '/dokumen';
                            return (
                                <Link
                                    key={d.id}
                                    href={`${seg}/${d.slug || d.id}`}
                                    className="block rounded-lg bg-white p-4 border border-slate-200 hover:border-slate-400"
                                >
                                    <div className="font-medium text-slate-900">{d.title}</div>
                                    {d.publication_year && <div className="text-xs text-slate-500 mt-1">Tahun {d.publication_year}</div>}
                                </Link>
                            );
                        })}
                    </div>
                </section>

                <section>
                    <h2 className="text-lg font-semibold mb-4">Berita Terbaru</h2>
                    <div className="space-y-3">
                        {latestNews.map((n) => (
                            <Link
                                key={n.id}
                                href={`/berita/${n.slug || n.id}`}
                                className="block rounded-lg bg-white p-4 border border-slate-200 hover:border-slate-400"
                            >
                                <div className="font-medium text-slate-900">{n.title}</div>
                                <div className="text-xs text-slate-500 mt-1">{n.published_date.slice(0, 10)}</div>
                            </Link>
                        ))}
                    </div>
                </section>
            </div>
        </PublicLayout>
    );
}
