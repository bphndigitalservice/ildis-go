import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

interface Props {
    children: ReactNode;
}

export default function PublicLayout({ children }: Props) {
    return (
        <div className="min-h-screen flex flex-col bg-slate-50 text-slate-900">
            <header className="bg-white border-b border-slate-200">
                <div className="mx-auto max-w-6xl px-4 py-4 flex flex-wrap items-center justify-between gap-4">
                    <Link href="/" className="text-lg font-bold tracking-tight text-slate-900">
                        JDIH / ILDIS
                    </Link>
                    <nav className="flex flex-wrap items-center gap-4 text-sm text-slate-600">
                        <Link href="/dokumen" className="hover:text-slate-900">
                            Dokumen
                        </Link>
                        <Link href="/peraturan" className="hover:text-slate-900">
                            Peraturan
                        </Link>
                        <Link href="/monografi" className="hover:text-slate-900">
                            Monografi
                        </Link>
                        <Link href="/artikel" className="hover:text-slate-900">
                            Artikel
                        </Link>
                        <Link href="/putusan" className="hover:text-slate-900">
                            Putusan
                        </Link>
                        <Link href="/pembentukan-puu" className="hover:text-slate-900">
                            Pembentukan PUU
                        </Link>
                        <Link href="/berita" className="hover:text-slate-900">
                            Berita
                        </Link>
                        <Link href="/statistik" className="hover:text-slate-900">
                            Statistik
                        </Link>
                        <Link href="/profil" className="hover:text-slate-900">
                            Profil
                        </Link>
                        <Link
                            href="/login"
                            className="rounded-md bg-slate-900 px-3 py-1.5 text-white hover:bg-slate-800"
                        >
                            Admin
                        </Link>
                    </nav>
                </div>
            </header>
            <main className="flex-1 mx-auto w-full max-w-6xl px-4 py-8">{children}</main>
            <footer className="bg-white border-t border-slate-200 py-6 text-sm text-slate-500">
                <div className="mx-auto max-w-6xl px-4 flex flex-wrap items-center justify-between gap-4">
                    <span>Jaringan Dokumentasi dan Informasi Hukum</span>
                    <div className="flex gap-4">
                        <Link href="/masukan-masyarakat" className="hover:text-slate-900">
                            Masukan Masyarakat
                        </Link>
                        <Link href="/survey-kepuasan" className="hover:text-slate-900">
                            Survei Kepuasan
                        </Link>
                        <a href="/feed/document.json" className="hover:text-slate-900">
                            Feed JDIHN
                        </a>
                    </div>
                </div>
            </footer>
        </div>
    );
}
