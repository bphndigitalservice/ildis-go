import { Head, Link } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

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
            <div className="flex flex-col gap-6">
                <h1 className="text-2xl font-semibold tracking-tight">Berita JDIH</h1>
                <div className="flex flex-col gap-3">
                    {news.map((n) => (
                        <Link key={n.id} href={`/berita/${n.slug || n.id}`} className="block">
                            <Card size="sm">
                                <CardHeader>
                                    <CardTitle>{n.title}</CardTitle>
                                    <CardDescription>{n.published_date.slice(0, 10)}</CardDescription>
                                </CardHeader>
                            </Card>
                        </Link>
                    ))}
                </div>
            </div>
        </PublicLayout>
    );
}
