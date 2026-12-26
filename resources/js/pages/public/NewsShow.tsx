import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { PublicPageBody, PublicPageHeader, RichText } from '@/components/PublicPage';
import { formatDate } from '@/lib/datetime';

interface NewsItem {
    id: number;
    title: string;
    published_date: string;
    body: string;
}

export default function NewsShow({ item }: { item: NewsItem }) {
    return (
        <PublicLayout>
            <Head title={item.title} />
            <article>
                <PublicPageHeader
                    title={item.title}
                    description={formatDate(item.published_date)}
                    back={{ href: '/berita', label: 'Berita' }}
                />
                <PublicPageBody>
                    <RichText html={item.body} />
                </PublicPageBody>
            </article>
        </PublicLayout>
    );
}
