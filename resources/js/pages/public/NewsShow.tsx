import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card';
import { plainText } from '@/lib/plain-text';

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
            <article className="mx-auto flex w-full max-w-3xl flex-col gap-6">
                <Card>
                    <CardHeader>
                        <h1 className="text-2xl font-semibold tracking-tight">{item.title}</h1>
                        <CardDescription>{item.published_date.slice(0, 10)}</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <div className="text-sm whitespace-pre-line text-muted-foreground">{plainText(item.body)}</div>
                    </CardContent>
                </Card>
            </article>
        </PublicLayout>
    );
}
