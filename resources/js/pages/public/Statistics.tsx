import { Head } from '@inertiajs/react';
import PublicLayout from '../../components/PublicLayout';

interface YearStat {
    year?: string | null;
    count: number;
}

interface VisitorStat {
    id: number;
    stat_type: string;
    stat_date: string;
    total_visits: number;
    unique_visits: number;
}

export default function Statistics({ byYear = [], visitorStats = [] }: { byYear: YearStat[]; visitorStats: VisitorStat[] }) {
    return (
        <PublicLayout>
            <Head title="Statistik" />
            <h1 className="text-2xl font-bold mb-6">Statistik Dokumen & Pengunjung</h1>
            <div className="grid md:grid-cols-2 gap-6">
                <section className="rounded-xl bg-white border border-slate-200 p-6">
                    <h2 className="font-semibold mb-4">Dokumen per Tahun</h2>
                    <ul className="space-y-2 text-sm">
                        {byYear.map((row, i) => (
                            <li key={i} className="flex justify-between border-b border-slate-100 pb-1">
                                <span>{row.year || 'Tidak diketahui'}</span>
                                <span className="font-semibold">{row.count}</span>
                            </li>
                        ))}
                    </ul>
                </section>
                <section className="rounded-xl bg-white border border-slate-200 p-6">
                    <h2 className="font-semibold mb-4">Ringkasan Kunjungan</h2>
                    <ul className="space-y-2 text-sm">
                        {visitorStats.map((v) => (
                            <li key={v.id} className="flex justify-between border-b border-slate-100 pb-1">
                                <span>{v.stat_type} ({v.stat_date.slice(0, 10)})</span>
                                <span className="font-semibold">{v.total_visits} / {v.unique_visits} unik</span>
                            </li>
                        ))}
                    </ul>
                </section>
            </div>
        </PublicLayout>
    );
}
