import { Head } from '@inertiajs/react';
import { useState } from 'react';

import { type NewsCoverItem, newsPath } from '@/components/NewsCover';
import PublicLayout from '@/components/PublicLayout';
import { PublicPageBody, PublicPageHeader, RichText } from '@/components/PublicPage';
import { formatDate } from '@/lib/datetime';

interface NewsItem extends NewsCoverItem {
    published_date: string;
    body: string;
}

export default function NewsShow({ item }: { item: NewsItem }) {
    const [coverFailed, setCoverFailed] = useState(false);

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
                    {item.image_path && !coverFailed ? (
                        <img
                            src={`${newsPath(item)}/sampul`}
                            alt=""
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
