import { Link, router } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { PlusIcon } from 'lucide-react';
import { useMemo, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { LazyImage } from '@/components/LazyImage';
import { type NewsCoverPayload } from '@/components/NewsCover';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { formatDate } from '@/lib/datetime';

interface NewsRow {
    id: number;
    title: string;
    published_date: string;
    is_published: boolean;
    cover?: NewsCoverPayload | null;
}

export default function NewsIndex({ news }: { news: NewsRow[] }) {
    const [pendingDelete, setPendingDelete] = useState<NewsRow | null>(null);
    const [deleting, setDeleting] = useState(false);
    const loading = useInertiaLoading();

    const columns = useMemo<ColumnDef<DataGridFeatures, NewsRow>[]>(
        () => [
            {
                id: 'cover',
                header: 'Sampul',
                enableSorting: false,
                enableCellSelection: false,
                cell: ({ row }) =>
                    row.original.cover?.has_cover && row.original.cover.thumb_url ? (
                        <LazyImage
                            src={row.original.cover.thumb_url}
                            alt=""
                            blurhash={row.original.cover.blurhash}
                            className="size-12 object-cover"
                        />
                    ) : (
                        <span className="text-muted-foreground">-</span>
                    ),
                meta: { skeleton: <Skeleton className="size-12" /> },
            },
            {
                accessorKey: 'published_date',
                header: ({ column }) => <DataGridColumnHeader title="Tanggal" column={column} />,
                cell: ({ row }) => formatDate(row.original.published_date),
                meta: { skeleton: <Skeleton className="h-4 w-28" /> },
            },
            {
                accessorKey: 'title',
                header: ({ column }) => <DataGridColumnHeader title="Judul" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.title}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-48" />, autoSize: true },
            },
            {
                id: 'status',
                accessorFn: (row) => (row.is_published ? 'Publik' : 'Draft'),
                header: ({ column }) => <DataGridColumnHeader title="Status" column={column} />,
                cell: ({ row }) => (
                    <Badge variant={row.original.is_published ? 'default' : 'outline'}>
                        {row.original.is_published ? 'Publik' : 'Draft'}
                    </Badge>
                ),
                meta: { skeleton: <Skeleton className="h-4 w-16" /> },
            },
            {
                id: 'actions',
                header: 'Aksi',
                size: 190,
                enableSorting: false,
                enableCellSelection: false,
                cell: ({ row }) => (
                    <div className="flex justify-end gap-1">
                        <Button
                            variant="ghost"
                            size="sm"
                            render={<Link href={`/admin/cms/news/${row.original.id}`} />}
                            nativeButton={false}
                        >
                            Lihat
                        </Button>
                        <Button
                            variant="ghost"
                            size="sm"
                            render={<Link href={`/admin/cms/news/${row.original.id}/edit`} />}
                            nativeButton={false}
                        >
                            Ubah
                        </Button>
                        <Button type="button" variant="ghost" size="sm" onClick={() => setPendingDelete(row.original)}>
                            Hapus
                        </Button>
                    </div>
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
        <AdminLayout
            title="Berita"
            description="Kelola berita yang tampil di portal publik."
            actions={
                <Button render={<Link href="/admin/cms/news/create" />} nativeButton={false}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Berita
                </Button>
            }
        >
            <Card>
                <CardHeader>
                    <CardTitle>Daftar Berita</CardTitle>
                </CardHeader>
                <CardContent className="min-w-0">
                    <RecordsGrid
                        data={news}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={news.length}
                        isLoading={loading}
                        emptyMessage={
                            <GridEmpty
                                title="Belum ada berita"
                                description="Tambah berita untuk mulai mengisi portal."
                                action={
                                    <Button
                                        size="sm"
                                        render={<Link href="/admin/cms/news/create" />}
                                        nativeButton={false}
                                    >
                                        Tambah Berita
                                    </Button>
                                }
                            />
                        }
                    />
                </CardContent>
            </Card>

            <ConfirmDelete
                open={pendingDelete !== null}
                title="Hapus berita?"
                description={pendingDelete ? `Yakin akan menghapus ${pendingDelete.title}.` : ''}
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete) return;
                    setDeleting(true);
                    router.delete(`/admin/cms/news/${pendingDelete.id}`, {
                        onSuccess: () => {
                            setPendingDelete(null);
                        },
                        onFinish: () => {
                            setDeleting(false);
                        },
                    });
                }}
            />
        </AdminLayout>
    );
}
