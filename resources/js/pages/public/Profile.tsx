import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { plainText } from '@/lib/plain-text';

interface Setting {
    id: number;
    key: string;
    value?: string | null;
}

export default function Profile({ settings = [] }: { settings: Setting[] }) {
    return (
        <PublicLayout>
            <Head title="Profil JDIH" />
            <Card>
                <CardHeader>
                    <h1 className="text-2xl font-semibold tracking-tight">Profil JDIH</h1>
                </CardHeader>
                <CardContent>
                    <dl className="flex flex-col gap-4 text-sm">
                        {settings.map((s, index) => (
                            <div key={s.id} className="flex flex-col gap-3">
                                {index > 0 ? <Separator /> : null}
                                <div className="flex flex-col gap-1">
                                    <dt className="font-medium">{s.key}</dt>
                                    <dd className="whitespace-pre-line text-muted-foreground">
                                        {plainText(s.value ?? '') || '-'}
                                    </dd>
                                </div>
                            </div>
                        ))}
                    </dl>
                </CardContent>
            </Card>
        </PublicLayout>
    );
}
