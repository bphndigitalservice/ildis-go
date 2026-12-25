import { Head, Link, router } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import PublicLayout from '../../components/PublicLayout';

interface DocumentHit {
    id: number;
    document_type_code: number;
    document_type_name?: string | null;
    title: string;
    slug?: string | null;
    publication_year?: string | null;
    regulation_number?: string | null;
    legal_status_name?: string | null;
}

interface Props {
    heading: string;
    filters: { q?: string; year?: string };
    result: { items: DocumentHit[]; total: number; page: number; per_page: number };
}

const segMap: Record<number, string> = { 1: 'peraturan', 2: 'monografi', 3: 'artikel', 4: 'putusan' };

export default function DocumentsIndex({ heading, filters, result }: Props) {
    const [q, setQ] = useState(filters?.q ?? '');
    const [year, setYear] = useState(filters?.year ?? '');

    function handleFilter(e: FormEvent) {
        e.preventDefault();
        router.get(window.location.pathname, { q, year });
    }

    return (
        <PublicLayout>
            <Head title={heading} />
            <h1 className="text-2xl font-bold mb-4">{heading}</h1>
            <form onSubmit={handleFilter} className="flex flex-wrap gap-2 mb-6">
                <input
                    type="text"
                    value={q}
                    onChange={(e) => setQ(e.target.value)}
                    placeholder="Kata kunci, nomor peraturan, atau subjek..."
                    className="flex-1 min-w-60 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                />
                <input
                    type="text"
                    value={year}
                    onChange={(e) => setYear(e.target.value)}
                    placeholder="Tahun"
                    className="w-28 rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm"
                />
                <button type="submit" className="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white">
                    Filter
                </button>
            </form>

            <p className="text-sm text-slate-500 mb-4">Menampilkan {result.total} dokumen</p>
            <div className="space-y-3">
                {(result.items ?? []).map((item) => (
                    <Link
                        key={item.id}
                        href={`/${segMap[item.document_type_code] ?? 'dokumen'}/${item.slug || item.id}`}
                        className="block rounded-xl bg-white p-5 border border-slate-200 hover:border-slate-400"
                    >
                        <div className="flex flex-wrap items-center gap-2 text-xs text-slate-500 mb-1">
                            {item.document_type_name && <span className="rounded bg-slate-100 px-2 py-0.5">{item.document_type_name}</span>}
                            {item.regulation_number && <span>No. {item.regulation_number}</span>}
                            {item.publication_year && <span>Tahun {item.publication_year}</span>}
                            {item.legal_status_name && <span className="rounded bg-emerald-50 text-emerald-700 px-2 py-0.5">{item.legal_status_name}</span>}
                        </div>
                        <div className="font-semibold text-slate-900">{item.title}</div>
                    </Link>
                ))}
            </div>
        </PublicLayout>
    );
}
