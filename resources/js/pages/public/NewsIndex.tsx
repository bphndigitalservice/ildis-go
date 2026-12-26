import { Head, Link } from '@inertiajs/react';

import { NewsCover, type NewsCoverItem, newsPath } from '@/components/NewsCover';
import PublicLayout from '@/components/PublicLayout';
import { PublicContainer, PublicEmpty, PublicPageBody, PublicPageHeader } from '@/components/PublicPage';
import { formatDate } from '@/lib/datetime';

interface NewsItem extends NewsCoverItem {
    published_date: string;
}

export default function NewsIndex({ news }: { news: NewsItem[] }) {
    return (
        <PublicLayout>
            <Head title="Berita" />
            <PublicPageHeader title="Berita JDIH" description="Kabar dan kegiatan pengelolaan dokumentasi hukum." />
            {news.length > 0 ? (
                <PublicContainer>
                    {/* The background draws the column rules at every half cell. */}
                    <ul className="grid border-r border-border bg-[linear-gradient(to_right,var(--border)_1px,transparent_1px)] bg-size-[100%_100%] pb-16 sm:bg-size-[50%_100%] lg:grid-cols-2 lg:bg-size-[25%_100%]">
                        {news.map((item) => (
                            <li key={item.id} className="pt-10 sm:pt-16">
                                <NewsCard item={item} />
                            </li>
                        ))}
                    </ul>
                </PublicContainer>
            ) : (
                <PublicPageBody>
                    <PublicEmpty title="Belum ada berita" description="Berita yang diterbitkan akan tampil di sini." />
                </PublicPageBody>
            )}
        </PublicLayout>
    );
}

function NewsCard({ item }: { item: NewsItem }) {
    return (
        <Link
            href={newsPath(item)}
            className="group relative grid h-full outline-none focus-visible:ring-2 focus-visible:ring-ring sm:grid-cols-2"
        >
            <NewsCover item={item} className="aspect-video sm:aspect-auto sm:min-h-40" />
            <div className="relative flex min-w-0 flex-col gap-2 p-6">
                <span
                    aria-hidden="true"
                    className="hatch absolute inset-0 opacity-0 transition-opacity duration-300 group-hover:opacity-60 group-focus-visible:opacity-60 motion-reduce:transition-none"
                />
                <time dateTime={item.published_date.slice(0, 10)} className="relative text-sm text-muted-foreground">
                    {formatDate(item.published_date)}
                </time>
                <h2 className="relative line-clamp-4 text-base leading-snug font-medium tracking-tight break-words">
                    {item.title}
                </h2>
            </div>
            <span
                aria-hidden="true"
                className="absolute inset-x-0 bottom-0 h-0.5 origin-left scale-x-0 bg-foreground transition-transform duration-300 ease-out group-hover:scale-x-100 group-focus-visible:scale-x-100 motion-reduce:transition-none"
            />
        </Link>
    );
}
