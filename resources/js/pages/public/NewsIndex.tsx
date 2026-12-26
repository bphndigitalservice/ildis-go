import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { PublicEmpty, PublicPageBody, PublicPageHeader, RecordList, RecordRow } from '@/components/PublicPage';
import { formatDate } from '@/lib/datetime';

interface NewsItem {
    id: number;
    title: string;
    slug?: string | null;
    published_date: string;
}

export default function NewsIndex({ news = [] }: { news: NewsItem[] }) {
    return (
        <PublicLayout>
            <Head title="Berita" />
            <PublicPageHeader title="Berita JDIH" description="Kabar dan kegiatan pengelolaan dokumentasi hukum." />
            <PublicPageBody>
                {news.length > 0 ? (
                    <RecordList>
                        {news.map((n) => (
                            <RecordRow
                                key={n.id}
                                href={`/berita/${n.slug || n.id}`}
                                title={n.title}
                                meta={formatDate(n.published_date)}
                            />
                        ))}
                    </RecordList>
                ) : (
                    <PublicEmpty title="Belum ada berita" description="Berita yang diterbitkan akan tampil di sini." />
                )}
            </PublicPageBody>
        </PublicLayout>
    );
}
