import { Link } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';

import { AdminLayout } from '@/components/AdminLayout';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';

interface NamedItem {
    id: number;
    name: string;
}

const resources = {
    languages: { title: 'Bahasa', noun: 'bahasa' },
    publishers: { title: 'Penerbit', noun: 'penerbit' },
    initiators: { title: 'Pemrakarsa', noun: 'pemrakarsa' },
} as const;

const columns: ColumnDef<DataGridFeatures, NamedItem>[] = [
    {
        accessorKey: 'name',
        header: ({ column }) => <DataGridColumnHeader title="Nama" column={column} />,
        cell: ({ row }) => <span className="font-medium">{row.original.name}</span>,
        meta: { skeleton: <Skeleton className="h-4 w-40" />, autoSize: true },
    },
];

export default function Names({ resource, items }: { resource: keyof typeof resources; items: NamedItem[] }) {
    const loading = useInertiaLoading();
    const { title, noun } = resources[resource];

    return (
        <AdminLayout title={title} description={`Daftar ${noun} yang dipakai dokumen.`}>
            <Card>
                <CardHeader>
                    <CardTitle>Daftar {noun}</CardTitle>
                </CardHeader>
                <CardContent className="min-w-0">
                    <RecordsGrid
                        data={items}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={items.length}
                        isLoading={loading}
                        emptyMessage={
                            <GridEmpty
                                title={`Belum ada ${noun}`}
                                description={`${title} dokumen akan tampil di sini.`}
                                action={
                                    <Button
                                        size="sm"
                                        variant="outline"
                                        render={<Link href="/admin/documents" />}
                                        nativeButton={false}
                                    >
                                        Lihat Dokumen
                                    </Button>
                                }
                            />
                        }
                    />
                </CardContent>
            </Card>
        </AdminLayout>
    );
}
