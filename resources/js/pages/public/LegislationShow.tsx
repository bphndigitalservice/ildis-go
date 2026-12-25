import { Head } from '@inertiajs/react';
import PublicLayout from '../../components/PublicLayout';

interface Draft {
    id: number;
    title: string;
    year?: string | null;
    summary?: string | null;
}

export default function LegislationShow({ draft }: { draft: Draft }) {
    return (
        <PublicLayout>
            <Head title={draft.title} />
            <article className="rounded-2xl bg-white border border-slate-200 p-8">
                <h1 className="text-2xl font-bold mb-2">{draft.title}</h1>
                {draft.year && <p className="text-sm text-slate-500 mb-4">Tahun {draft.year}</p>}
                {draft.summary && <p className="text-sm text-slate-700 whitespace-pre-line">{draft.summary}</p>}
            </article>
        </PublicLayout>
    );
}
