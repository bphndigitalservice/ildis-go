import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card';

interface Draft {
    id: number;
    title: string;
    year?: string | null;
    summary?: string | null;
}

export default function LegislationShow({ draft }: { draft: Draft }) {
    return (
        <PublicLayout>
            <Head title={draft.title} />
            <article className="mx-auto flex w-full max-w-3xl flex-col gap-6">
                <Card>
                    <CardHeader>
                        <h1 className="text-2xl font-semibold tracking-tight">{draft.title}</h1>
                        {draft.year ? <CardDescription>Tahun {draft.year}</CardDescription> : null}
                    </CardHeader>
                    {draft.summary ? (
                        <CardContent>
                            <p className="text-sm whitespace-pre-line text-muted-foreground">{draft.summary}</p>
                        </CardContent>
                    ) : null}
                </Card>
            </article>
        </PublicLayout>
    );
}
