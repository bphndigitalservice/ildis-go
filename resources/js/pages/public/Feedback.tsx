import { Head, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import PublicLayout from '../../components/PublicLayout';

export default function Feedback() {
    const form = useForm({
        sender_name: '',
        sender_email: '',
        institution: '',
        comment: '',
    });

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.post('/masukan-masyarakat');
    }

    return (
        <PublicLayout>
            <Head title="Masukan Masyarakat" />
            <div className="max-w-xl rounded-2xl bg-white border border-slate-200 p-8">
                <h1 className="text-2xl font-bold mb-6">Masukan Masyarakat</h1>
                <form onSubmit={handleSubmit} className="space-y-4">
                    <input
                        placeholder="Nama Pengirim"
                        value={form.data.sender_name}
                        onChange={(e) => form.setData('sender_name', e.target.value)}
                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                        required
                    />
                    <input
                        placeholder="Email"
                        type="email"
                        value={form.data.sender_email}
                        onChange={(e) => form.setData('sender_email', e.target.value)}
                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                    />
                    <textarea
                        placeholder="Masukan atau komentar..."
                        rows={4}
                        value={form.data.comment}
                        onChange={(e) => form.setData('comment', e.target.value)}
                        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm"
                        required
                    />
                    <button type="submit" disabled={form.processing} className="rounded-lg bg-slate-900 px-4 py-2 text-sm font-medium text-white">
                        Kirim Masukan
                    </button>
                </form>
            </div>
        </PublicLayout>
    );
}
