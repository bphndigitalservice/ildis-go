import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import PublicLayout from '../../components/PublicLayout';

export default function Guestbook() {
    const form = useForm({
        guest_name: '',
        institution: '',
        email: '',
        phone: '',
        purpose: '',
    });

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.post('/buku-tamu');
    }

    return (
        <PublicLayout>
            <Head title="Buku Tamu" />
            <div className="max-w-xl rounded-2xl bg-white border border-slate-200 p-8">
                <h1 className="text-2xl font-bold mb-6">Buku Tamu</h1>
                <form onSubmit={handleSubmit} className="space-y-4">
                    <input
                        placeholder="Nama Lengkap"
                        value={form.data.guest_name}
                        onChange={(e) => form.setData('guest_name', e.target.value)}
                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                        required
                    />
                    <input
                        placeholder="Institusi"
                        value={form.data.institution}
                        onChange={(e) => form.setData('institution', e.target.value)}
                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                    />
                    <input
                        placeholder="Email"
                        type="email"
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                    />
                    <input
                        placeholder="Keperluan"
                        value={form.data.purpose}
                        onChange={(e) => form.setData('purpose', e.target.value)}
                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                    />
                    <button type="submit" disabled={form.processing} className="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white">
                        Kirim
                    </button>
                </form>
            </div>
        </PublicLayout>
    );
}
