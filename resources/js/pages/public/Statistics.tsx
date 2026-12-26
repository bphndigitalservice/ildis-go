import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { PublicEmpty, PublicPageBody, PublicPageHeader } from '@/components/PublicPage';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatDate } from '@/lib/datetime';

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

const statTypeLabels: Record<string, string> = {
    daily: 'Harian',
    weekly: 'Mingguan',
    monthly: 'Bulanan',
    yearly: 'Tahunan',
    all_time: 'Keseluruhan',
};

function formatStatType(type: string) {
    return statTypeLabels[type] ?? type;
}

export default function Statistics({
    byYear,
    visitorStats,
}: {
    byYear?: YearStat[] | null;
    visitorStats?: VisitorStat[] | null;
}) {
    const years = byYear ?? [];
    const visits = visitorStats ?? [];

    return (
        <PublicLayout>
            <Head title="Statistik" />
            <PublicPageHeader
                title="Statistik Dokumen & Pengunjung"
                description="Jumlah dokumen hukum menurut tahun terbit dan ringkasan kunjungan situs."
            />
            <PublicPageBody className="grid items-start gap-12 lg:grid-cols-2 lg:gap-16">
                <section className="flex min-w-0 flex-col gap-4">
                    <h2 className="text-xl font-medium tracking-tight">Dokumen per Tahun</h2>
                    {years.length > 0 ? (
                        <div className="border-y border-border">
                            <Table>
                                <TableHeader>
                                    <TableRow className="hover:bg-transparent">
                                        <TableHead className="px-0 text-muted-foreground">Tahun</TableHead>
                                        <TableHead className="px-0 text-right text-muted-foreground">Jumlah</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {years.map((row) => (
                                        <TableRow key={row.year ?? 'unknown'}>
                                            <TableCell className="px-0 py-3 font-medium">
                                                {row.year || 'Tidak diketahui'}
                                            </TableCell>
                                            <TableCell className="px-0 py-3 text-right font-medium tabular-nums">
                                                {row.count.toLocaleString('id-ID')}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    ) : (
                        <PublicEmpty
                            title="Belum ada dokumen"
                            description="Jumlah per tahun akan tampil setelah ada dokumen."
                        />
                    )}
                </section>

                <section className="flex min-w-0 flex-col gap-4">
                    <h2 className="text-xl font-medium tracking-tight">Ringkasan Kunjungan</h2>
                    {visits.length > 0 ? (
                        <div className="border-y border-border">
                            <Table>
                                <TableHeader>
                                    <TableRow className="hover:bg-transparent">
                                        <TableHead className="px-0 text-muted-foreground">Periode</TableHead>
                                        <TableHead className="px-0 text-right text-muted-foreground">
                                            Kunjungan
                                        </TableHead>
                                        <TableHead className="px-0 text-right text-muted-foreground">Unik</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {visits.map((row) => (
                                        <TableRow key={row.id}>
                                            <TableCell className="px-0 py-3">
                                                <span className="font-medium">{formatStatType(row.stat_type)}</span>
                                                <span className="ml-2 text-muted-foreground">
                                                    {formatDate(row.stat_date)}
                                                </span>
                                            </TableCell>
                                            <TableCell className="px-0 py-3 text-right font-medium tabular-nums">
                                                {row.total_visits.toLocaleString('id-ID')}
                                            </TableCell>
                                            <TableCell className="px-0 py-3 text-right text-muted-foreground tabular-nums">
                                                {row.unique_visits.toLocaleString('id-ID')}
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    ) : (
                        <PublicEmpty
                            title="Belum ada kunjungan"
                            description="Ringkasan kunjungan akan tampil setelah tercatat."
                        />
                    )}
                </section>
            </PublicPageBody>
        </PublicLayout>
    );
}
