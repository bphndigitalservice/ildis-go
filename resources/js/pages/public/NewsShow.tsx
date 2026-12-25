import { Head } from '@inertiajs/react';
import PublicLayout from '../../components/PublicLayout';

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
            <article className="rounded-2xl bg-white border border-slate-200 p-8">
                <h1 className="text-2xl font-bold mb-2">{item.title}</h1>
                <p className="text-xs text-slate-500 mb-6">{item.published_date.slice(0, 10)}</p>
                <div className="text-sm text-slate-700 whitespace-pre-line">{item.body}</div>
            </article>
        </PublicLayout>
    );
}
