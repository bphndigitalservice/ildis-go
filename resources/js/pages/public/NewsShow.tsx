import { Head } from '@inertiajs/react';
import { useState } from 'react';

import { LazyImage } from '@/components/LazyImage';
import { type NewsCoverItem } from '@/components/NewsCover';
import PublicLayout from '@/components/PublicLayout';
import { PublicPageBody, PublicPageHeader, RichText } from '@/components/PublicPage';
import { formatDate } from '@/lib/datetime';

interface NewsItem extends NewsCoverItem {
    published_date: string;
    body: string;
}

export default function NewsShow({ item }: { item: NewsItem }) {
    const [coverFailed, setCoverFailed] = useState(false);
    const coverUrl = item.cover?.url;

    return (
        <PublicLayout>
            <Head title={item.title} />
            <article>
                <PublicPageHeader
                    title={item.title}
                    description={formatDate(item.published_date)}
                    back={{ href: '/berita', label: 'Berita' }}
                />
                <PublicPageBody className="flex flex-col gap-10">
                    {item.cover?.has_cover && coverUrl && !coverFailed ? (
                        <LazyImage
                            src={coverUrl}
                            alt={item.title}
                            blurhash={item.cover.blurhash}
                            loading="eager"
                            className="max-h-[32rem] w-full max-w-4xl border border-border object-cover"
                            onError={() => setCoverFailed(true)}
                        />
                    ) : null}
                    <RichText html={item.body} />
                </PublicPageBody>
            </article>
        </PublicLayout>
    );
}
