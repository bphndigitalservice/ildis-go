import { Link } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { useMemo } from 'react';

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

function nameColumns(): ColumnDef<DataGridFeatures, NamedItem>[] {
    return [
        {
            accessorKey: 'name',
            header: ({ column }) => <DataGridColumnHeader title="Nama" column={column} />,
            cell: ({ row }) => <span className="font-medium">{row.original.name}</span>,
            meta: { skeleton: <Skeleton className="h-4 w-40" />, autoSize: true },
        },
    ];
}

function TaxonomyGrid({
    title,
    rows,
    emptyTitle,
    emptyDescription,
    loading,
}: {
    title: string;
    rows: NamedItem[];
    emptyTitle: string;
    emptyDescription: string;
    loading: boolean;
}) {
    const columns = useMemo(() => nameColumns(), []);

    return (
        <Card>
            <CardHeader>
                <CardTitle>{title}</CardTitle>
            </CardHeader>
            <CardContent className="min-w-0">
                <RecordsGrid
                    data={rows}
                    columns={columns}
                    getRowId={(row) => String(row.id)}
                    recordCount={rows.length}
                    isLoading={loading}
                    emptyMessage={
                        <GridEmpty
                            title={emptyTitle}
                            description={emptyDescription}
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
    );
}

export default function Taxonomy({
    languages,
    publishers,
    initiators,
}: {
    languages: NamedItem[];
    publishers: NamedItem[];
    initiators: NamedItem[];
}) {
    const loading = useInertiaLoading();

    return (
        <AdminLayout title="Taksonomi">
            <div className="flex flex-col gap-6">
                <TaxonomyGrid
                    title="Bahasa"
                    rows={languages}
                    emptyTitle="Belum ada bahasa"
                    emptyDescription="Bahasa dokumen akan tampil di sini."
                    loading={loading}
                />
                <TaxonomyGrid
                    title="Penerbit"
                    rows={publishers}
                    emptyTitle="Belum ada penerbit"
                    emptyDescription="Penerbit dokumen akan tampil di sini."
                    loading={loading}
                />
                <TaxonomyGrid
                    title="Pemrakarsa"
                    rows={initiators}
                    emptyTitle="Belum ada pemrakarsa"
                    emptyDescription="Pemrakarsa dokumen akan tampil di sini."
                    loading={loading}
                />
            </div>
        </AdminLayout>
    );
}
