import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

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

export default function Statistics({
    byYear = [],
    visitorStats = [],
}: {
    byYear: YearStat[];
    visitorStats: VisitorStat[];
}) {
    return (
        <PublicLayout>
            <Head title="Statistik" />
            <div className="flex flex-col gap-6">
                <h1 className="text-2xl font-semibold tracking-tight">Statistik Dokumen & Pengunjung</h1>
                <div className="grid gap-6 md:grid-cols-2">
                    <Card>
                        <CardHeader>
                            <CardTitle>Dokumen per Tahun</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Tahun</TableHead>
                                        <TableHead className="text-right">Jumlah</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {byYear.map((row, i) => (
                                        <TableRow key={i}>
                                            <TableCell>{row.year || 'Tidak diketahui'}</TableCell>
                                            <TableCell className="text-right font-medium">{row.count}</TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </CardContent>
                    </Card>
                    <Card>
                        <CardHeader>
                            <CardTitle>Ringkasan Kunjungan</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Periode</TableHead>
                                        <TableHead className="text-right">Kunjungan</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {visitorStats.map((v) => (
                                        <TableRow key={v.id}>
                                            <TableCell>
                                                {v.stat_type} ({v.stat_date.slice(0, 10)})
                                            </TableCell>
                                            <TableCell className="text-right font-medium">
                                                {v.total_visits} / {v.unique_visits} unik
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </CardContent>
                    </Card>
                </div>
            </div>
        </PublicLayout>
    );
}
