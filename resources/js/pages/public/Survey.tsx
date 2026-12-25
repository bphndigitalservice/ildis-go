import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import PublicLayout from '../../components/PublicLayout';

interface Option {
    id: number;
    label: string;
}

export default function Survey({ options = [] }: { options: Option[] }) {
    const form = useForm({
        satisfaction_option_id: options[0]?.id ?? 0,
        comment: '',
    });

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.post('/survey-kepuasan');
    }

    return (
        <PublicLayout>
            <Head title="Survei Kepuasan" />
            <div className="max-w-xl rounded-2xl bg-white border border-slate-200 p-8">
                <h1 className="text-2xl font-bold mb-6">Survei Kepuasan Layanan</h1>
                <form onSubmit={handleSubmit} className="space-y-4">
                    <div className="space-y-2">
                        {options.map((opt) => (
                            <label key={opt.id} className="flex items-center gap-2 text-sm">
                                <input
                                    type="radio"
                                    name="satisfaction_option_id"
                                    checked={form.data.satisfaction_option_id === opt.id}
                                    onChange={() => form.setData('satisfaction_option_id', opt.id)}
                                />
                                {opt.label}
                            </label>
                        ))}
                    </div>
                    <textarea
                        placeholder="Saran tambahan (opsional)"
                        rows={3}
                        value={form.data.comment}
                        onChange={(e) => form.setData('comment', e.target.value)}
                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                    />
                    <button type="submit" disabled={form.processing} className="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white">
                        Kirim Survei
                    </button>
                </form>
            </div>
        </PublicLayout>
    );
}
