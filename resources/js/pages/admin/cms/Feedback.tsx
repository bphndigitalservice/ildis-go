import { Link, router } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { useMemo } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';

interface FeedbackRow {
    id: number;
    sender_name: string;
    comment: string;
    status: string;
}

const feedbackStatuses: Record<string, string> = { approved: 'Disetujui', pending: 'Menunggu' };

export default function FeedbackIndex({ feedback = [] }: { feedback?: FeedbackRow[] }) {
    const loading = useInertiaLoading();

    const columns = useMemo<ColumnDef<DataGridFeatures, FeedbackRow>[]>(
        () => [
            {
                accessorKey: 'sender_name',
                header: ({ column }) => <DataGridColumnHeader title="Pengirim" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.sender_name}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-28" /> },
            },
            {
                accessorKey: 'comment',
                header: ({ column }) => <DataGridColumnHeader title="Komentar" column={column} />,
                meta: { skeleton: <Skeleton className="h-4 w-48" />, autoSize: true },
            },
            {
                accessorKey: 'status',
                header: ({ column }) => <DataGridColumnHeader title="Status" column={column} />,
                cell: ({ row }) => (
                    <Badge variant={row.original.status === 'approved' ? 'default' : 'outline'}>
                        {feedbackStatuses[row.original.status] ?? row.original.status}
                    </Badge>
                ),
                meta: { skeleton: <Skeleton className="h-4 w-16" /> },
            },
            {
                id: 'actions',
                header: 'Aksi',
                enableSorting: false,
                enableCellSelection: false,
                cell: ({ row }) =>
                    row.original.status !== 'approved' ? (
                        <div className="flex justify-end">
                            <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                aria-label={`Setujui masukan dari ${row.original.sender_name}`}
                                onClick={() =>
                                    router.post(
                                        `/admin/cms/feedback/${row.original.id}/approve`,
                                        {},
                                        { preserveScroll: true },
                                    )
                                }
                            >
                                Setujui
                            </Button>
                        </div>
                    ) : (
                        '-'
                    ),
                meta: {
                    headerClassName: 'text-end [&>div]:justify-end',
                    cellClassName: 'text-end',
                    skeleton: <Skeleton className="h-4 w-16" />,
                },
            },
        ],
        [],
    );

    return (
        <AdminLayout title="Masukan masyarakat" description="Setujui masukan masyarakat sebelum tampil di portal.">
            <Card>
                <CardHeader>
                    <CardTitle>Daftar masukan</CardTitle>
                </CardHeader>
                <CardContent className="min-w-0">
                    <RecordsGrid
                        data={feedback}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={feedback.length}
                        isLoading={loading}
                        emptyMessage={
                            <GridEmpty
                                title="Belum ada masukan"
                                description="Masukan masyarakat akan tampil di sini."
                                action={
                                    <Button
                                        size="sm"
                                        variant="outline"
                                        render={<Link href="/masukan-masyarakat" />}
                                        nativeButton={false}
                                    >
                                        Lihat formulir
                                    </Button>
                                }
                            />
                        }
                    />
                </CardContent>
                <CardFooter className="text-muted-foreground">
                    Masukan yang disetujui tetap tercatat di daftar ini.
                </CardFooter>
            </Card>
        </AdminLayout>
    );
}
