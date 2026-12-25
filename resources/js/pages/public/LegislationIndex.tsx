import { Head, Link } from '@inertiajs/react';
import PublicLayout from '../../components/PublicLayout';

interface Draft {
    id: number;
    title: string;
    slug?: string | null;
    year?: string | null;
    summary?: string | null;
}

export default function LegislationIndex({ drafts = [] }: { drafts: Draft[] }) {
    return (
        <PublicLayout>
            <Head title="Pembentukan PUU" />
            <h1 className="text-2xl font-bold mb-6">Pembentukan Peraturan Perundang-undangan</h1>
            <div className="space-y-3">
                {drafts.map((d) => (
                    <Link
                        key={d.id}
                        href={`/pembentukan-puu/${d.slug || d.id}`}
                        className="block rounded-xl bg-white p-5 border border-slate-200 hover:border-slate-400"
                    >
                        <div className="font-semibold text-slate-900">{d.title}</div>
                        {d.year && <div className="text-xs text-slate-500 mt-1">Tahun {d.year}</div>}
                    </Link>
                ))}
            </div>
        </PublicLayout>
    );
}
