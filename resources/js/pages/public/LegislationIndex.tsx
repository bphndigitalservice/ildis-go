import { Head, Link } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

interface Draft {
    id: number;
    title: string;
    slug?: string | null;
    year?: string | null;
    summary?: string | null;
}

export default function LegislationIndex({ drafts = [] }: { drafts: Draft[] }) {
    return (
        <PublicLayout>
            <Head title="Pembentukan PUU" />
            <div className="flex flex-col gap-6">
                <h1 className="text-2xl font-semibold tracking-tight">Pembentukan Peraturan Perundang-undangan</h1>
                <div className="flex flex-col gap-3">
                    {drafts.map((d) => (
                        <Link key={d.id} href={`/pembentukan-puu/${d.slug || d.id}`} className="block">
                            <Card size="sm">
                                <CardHeader>
                                    <CardTitle>{d.title}</CardTitle>
                                    {d.year ? <CardDescription>Tahun {d.year}</CardDescription> : null}
                                </CardHeader>
                            </Card>
                        </Link>
                    ))}
                </div>
            </div>
        </PublicLayout>
    );
}
