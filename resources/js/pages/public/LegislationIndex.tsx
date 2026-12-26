import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { PublicEmpty, PublicPageBody, PublicPageHeader, RecordList, RecordRow } from '@/components/PublicPage';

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
            <PublicPageHeader
                title="Pembentukan Peraturan Perundang-undangan"
                description="Rancangan peraturan yang sedang disusun."
            />
            <PublicPageBody>
                {drafts.length > 0 ? (
                    <RecordList>
                        {drafts.map((d) => (
                            <RecordRow
                                key={d.id}
                                href={`/pembentukan-puu/${d.slug || d.id}`}
                                title={d.title}
                                meta={d.year ? `Tahun ${d.year}` : null}
                            />
                        ))}
                    </RecordList>
                ) : (
                    <PublicEmpty
                        title="Belum ada rancangan"
                        description="Rancangan peraturan yang diterbitkan akan tampil di sini."
                    />
                )}
            </PublicPageBody>
        </PublicLayout>
    );
}
