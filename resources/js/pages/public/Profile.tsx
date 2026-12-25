import { Head } from '@inertiajs/react';
import PublicLayout from '../../components/PublicLayout';

interface Setting {
    id: number;
    key: string;
    value?: string | null;
}

export default function Profile({ settings = [] }: { settings: Setting[] }) {
    return (
        <PublicLayout>
            <Head title="Profil JDIH" />
            <div className="rounded-2xl bg-white border border-slate-200 p-8">
                <h1 className="text-2xl font-bold mb-4">Profil JDIH</h1>
                <dl className="space-y-3 text-sm">
                    {settings.map((s) => (
                        <div key={s.id} className="border-b border-slate-100 pb-3">
                            <dt className="font-medium text-slate-700">{s.key}</dt>
                            <dd className="text-slate-600 mt-0.5">{s.value || '-'}</dd>
                        </div>
                    ))}
                </dl>
            </div>
        </PublicLayout>
    );
}
