import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { PublicPageBody, PublicPageHeader } from '@/components/PublicPage';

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
            <article>
                <PublicPageHeader
                    title={draft.title}
                    description={draft.year ? `Tahun ${draft.year}` : undefined}
                    back={{ href: '/pembentukan-puu', label: 'Pembentukan PUU' }}
                />
                <PublicPageBody>
                    {draft.summary ? (
                        <p className="max-w-[70ch] text-base leading-relaxed whitespace-pre-line">{draft.summary}</p>
                    ) : (
                        <p className="text-base text-muted-foreground">Ringkasan belum tersedia.</p>
                    )}
                </PublicPageBody>
            </article>
        </PublicLayout>
    );
}
