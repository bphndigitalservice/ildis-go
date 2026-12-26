import { Head, router } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { useMemo } from 'react';

import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import PublicLayout from '@/components/PublicLayout';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';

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

export default function Statistics({ byYear, visitorStats }: { byYear: YearStat[]; visitorStats: VisitorStat[] }) {
    const loading = useInertiaLoading();

    const yearColumns = useMemo<ColumnDef<DataGridFeatures, YearStat>[]>(
        () => [
            {
                id: 'year',
                accessorFn: (row) => row.year || 'Tidak diketahui',
                header: ({ column }) => <DataGridColumnHeader title="Tahun" column={column} />,
                meta: { skeleton: <Skeleton className="h-4 w-20" />, autoSize: true },
            },
            {
                accessorKey: 'count',
                header: ({ column }) => <DataGridColumnHeader title="Jumlah" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.count}</span>,
                meta: {
                    headerClassName: 'text-end [&>div]:justify-end',
                    cellClassName: 'text-end tabular-nums',
                    skeleton: <Skeleton className="h-4 w-12" />,
                },
            },
        ],
        [],
    );

    const visitColumns = useMemo<ColumnDef<DataGridFeatures, VisitorStat>[]>(
        () => [
            {
                id: 'period',
                accessorFn: (row) => `${row.stat_type} (${row.stat_date.slice(0, 10)})`,
                header: ({ column }) => <DataGridColumnHeader title="Periode" column={column} />,
                meta: { skeleton: <Skeleton className="h-4 w-32" />, autoSize: true },
            },
            {
                id: 'visits',
                accessorFn: (row) => `${row.total_visits} / ${row.unique_visits} unik`,
                header: ({ column }) => <DataGridColumnHeader title="Kunjungan" column={column} />,
                cell: ({ row }) => (
                    <span className="font-medium tabular-nums">
                        {row.original.total_visits} / {row.original.unique_visits} unik
                    </span>
                ),
                meta: {
                    headerClassName: 'text-end [&>div]:justify-end',
                    cellClassName: 'text-end',
                    skeleton: <Skeleton className="h-4 w-24" />,
                },
            },
        ],
        [],
    );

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
                            <RecordsGrid
                                data={byYear}
                                columns={yearColumns}
                                getRowId={(row) => row.year || 'unknown'}
                                recordCount={byYear.length}
                                isLoading={loading}
                                emptyMessage={
                                    <GridEmpty
                                        title="Belum ada dokumen"
                                        description="Jumlah per tahun akan tampil setelah ada dokumen."
                                        action={
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="outline"
                                                onClick={() => router.reload()}
                                            >
                                                Coba lagi
                                            </Button>
                                        }
                                    />
                                }
                            />
                        </CardContent>
                    </Card>
                    <Card>
                        <CardHeader>
                            <CardTitle>Ringkasan Kunjungan</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <RecordsGrid
                                data={visitorStats}
                                columns={visitColumns}
                                getRowId={(row) => String(row.id)}
                                recordCount={visitorStats.length}
                                isLoading={loading}
                                emptyMessage={
                                    <GridEmpty
                                        title="Belum ada kunjungan"
                                        description="Ringkasan kunjungan akan tampil setelah tercatat."
                                        action={
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="outline"
                                                onClick={() => router.reload()}
                                            >
                                                Coba lagi
                                            </Button>
                                        }
                                    />
                                }
                            />
                        </CardContent>
                    </Card>
                </div>
            </div>
        </PublicLayout>
    );
}
