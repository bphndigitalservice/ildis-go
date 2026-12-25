import { Head, Link } from '@inertiajs/react';
import PublicLayout from '../../components/PublicLayout';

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
            <h1 className="text-2xl font-bold mb-6">Berita JDIH</h1>
            <div className="space-y-3">
                {news.map((n) => (
                    <Link
                        key={n.id}
                        href={`/berita/${n.slug || n.id}`}
                        className="block rounded-xl bg-white p-5 border border-slate-200 hover:border-slate-400"
                    >
                        <div className="font-semibold text-slate-900">{n.title}</div>
                        <div className="text-xs text-slate-500 mt-1">{n.published_date.slice(0, 10)}</div>
                    </Link>
                ))}
            </div>
        </PublicLayout>
    );
}
