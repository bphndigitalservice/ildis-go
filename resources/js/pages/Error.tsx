import { Head, Link, usePage } from '@inertiajs/react';

import { Button } from '@/components/ui/button';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

function errorCopy(status: number, message: string): { title: string; body: string } {
    if (status === 404) {
        return {
            title: 'Halaman tidak ditemukan',
            body: 'Dokumen atau halaman yang diminta tidak ada, atau sudah dihapus.',
        };
    }
    if (status === 403) {
        return {
            title: 'Akses ditolak',
            body: 'Anda tidak memiliki izin untuk membuka halaman ini.',
        };
    }
    return {
        title: 'Terjadi kesalahan',
        body: message || 'Permintaan tidak dapat diproses. Coba lagi atau kembali ke halaman sebelumnya.',
    };
}

export default function Error({ error }: Props) {
    const { url } = usePage();
    const copy = errorCopy(error.status, error.message);
    const admin = url.startsWith('/admin');
    const backHref = admin ? '/admin/documents' : '/';
    const backLabel = admin ? 'Kembali ke Dokumen Hukum' : 'Kembali ke beranda';

    return (
        <div className="flex min-h-screen items-center justify-center bg-background px-6 text-foreground">
            <Head title={`${copy.title} · JDIH`} />
            <main className="flex max-w-md flex-col gap-4">
                <p className="text-xs text-muted-foreground tabular-nums">{error.status}</p>
                <h1 className="text-sm font-semibold tracking-tight">{copy.title}</h1>
                <p className="text-sm text-muted-foreground">{copy.body}</p>
                <div>
                    <Button variant="outline" size="sm" render={<Link href={backHref} />} nativeButton={false}>
                        {backLabel}
                    </Button>
                </div>
            </main>
        </div>
    );
}
