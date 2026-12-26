import { Link, router, useForm } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { CreateSheet } from '@/components/CreateSheet';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';

interface DocumentTypeRow {
    id: number;
    code: string;
    parent_id?: number | null;
    name: string;
    abbreviation: string;
    status?: string | null;
}

interface ParentOption {
    id: number;
    name: string;
}

const statusItems = [
    { label: '--Silahkan Pilih--', value: '' },
    { label: 'Publish', value: 'Publish' },
    { label: 'Tidak Publish', value: 'Tidak Publish' },
];

interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    from?: number | null;
    to?: number | null;
    total: number;
}

export default function DocumentTypesIndex({
    document_types,
    parents,
    parent_options,
    filters,
}: {
    document_types: Paginator<DocumentTypeRow>;
    parents: Record<string, string>;
    parent_options?: ParentOption[];
    filters: { q: string; per_page?: number };
}) {
    const [q, setQ] = useState(filters.q ?? '');
    const [pendingDelete, setPendingDelete] = useState<DocumentTypeRow | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [createOpen, setCreateOpen] = useState(false);
    const loading = useInertiaLoading();
    const rows = document_types?.data ?? [];
    const pageSize = document_types?.per_page || 20;
    const form = useForm({
        code: '',
        parent_id: 0,
        name: '',
        abbreviation: '',
        status: '',
    });
    const resolvedParents =
        parent_options ??
        Object.entries(parents).map(([id, name]) => ({
            id: Number(id),
            name,
        }));
    const parentItems = [
        { label: 'Tidak ada (induk)', value: '0' },
        ...resolvedParents.map((parent) => ({ label: parent.name, value: String(parent.id) })),
    ];

    useEffect(() => {
        if (Object.keys(form.errors).length > 0) setCreateOpen(true);
    }, [form.errors]);

    function submitCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/document-types');
    }

    function visit(next: { q?: string; page?: number; per_page?: number }) {
        router.get(
            '/admin/document-types',
            {
                q: next.q ?? q,
                page: next.page ?? document_types.current_page,
                per_page: next.per_page ?? pageSize,
            },
            { preserveState: true },
        );
    }

    function handleFilter(e: FormEvent) {
        e.preventDefault();
        visit({ q, page: 1 });
    }

    const columns = useMemo<ColumnDef<DataGridFeatures, DocumentTypeRow>[]>(
        () => [
            {
                accessorKey: 'code',
                header: ({ column }) => <DataGridColumnHeader title="Kode" column={column} />,
                cell: ({ row }) => <span className="font-mono text-xs">{row.original.code}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-16" /> },
            },
            {
                id: 'parent',
                accessorFn: (row) => (row.parent_id ? (parents[String(row.parent_id)] ?? row.parent_id) : '-'),
                header: ({ column }) => <DataGridColumnHeader title="Induk" column={column} />,
                meta: { skeleton: <Skeleton className="h-4 w-28" /> },
            },
            {
                accessorKey: 'name',
                header: ({ column }) => <DataGridColumnHeader title="Nama" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.name}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-40" />, autoSize: true },
            },
            {
                accessorKey: 'abbreviation',
                header: ({ column }) => <DataGridColumnHeader title="Singkatan" column={column} />,
                meta: { skeleton: <Skeleton className="h-4 w-20" /> },
            },
            {
                accessorKey: 'status',
                header: ({ column }) => <DataGridColumnHeader title="Status" column={column} />,
                cell: ({ row }) =>
                    row.original.status ? (
                        <Badge variant={row.original.status === 'Publish' ? 'default' : 'outline'}>
                            {row.original.status}
                        </Badge>
                    ) : (
                        '-'
                    ),
                meta: { skeleton: <Skeleton className="h-4 w-16" /> },
            },
            {
                id: 'actions',
                header: 'Aksi',
                enableSorting: false,
                enableCellSelection: false,
                cell: ({ row }) => (
                    <div className="flex justify-end gap-1">
                        <Button
                            variant="ghost"
                            size="sm"
                            render={<Link href={`/admin/document-types/${row.original.id}`} />}
                            nativeButton={false}
                        >
                            Lihat
                        </Button>
                        <Button
                            variant="ghost"
                            size="sm"
                            render={<Link href={`/admin/document-types/${row.original.id}/edit`} />}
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
        [parents],
    );

    return (
        <AdminLayout title="Tipe Dokumen">
            <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
                <form onSubmit={handleFilter} className="w-full lg:max-w-xl">
                    <FieldGroup className="flex-row flex-wrap items-end gap-2">
                        <Field className="min-w-48 flex-1">
                            <FieldLabel htmlFor="document-type-q">Cari</FieldLabel>
                            <Input
                                id="document-type-q"
                                type="search"
                                value={q}
                                onChange={(e) => setQ(e.target.value)}
                                placeholder="Cari nama, kode, atau singkatan..."
                            />
                        </Field>
                        <Button type="submit" size="sm">
                            Filter
                        </Button>
                    </FieldGroup>
                </form>

                <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Data
                </Button>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Daftar Tipe Dokumen</CardTitle>
                </CardHeader>
                <CardContent className="min-w-0">
                    <RecordsGrid
                        data={rows}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={document_types?.total ?? 0}
                        isLoading={loading}
                        manualPagination
                        pageIndex={(document_types?.current_page ?? 1) - 1}
                        pageSize={pageSize}
                        onPaginationChange={(next) => visit({ page: next.pageIndex + 1, per_page: next.pageSize })}
                        emptyMessage={
                            <GridEmpty
                                title="Belum ada tipe dokumen"
                                description="Tambah tipe dokumen untuk mulai mengelola master."
                                action={
                                    <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                        Tambah Data
                                    </Button>
                                }
                            />
                        }
                    />
                </CardContent>
                <CardFooter>
                    <p className="text-xs text-muted-foreground">
                        Ditampilkan {document_types?.from ?? 0} - {document_types?.to ?? 0} dari{' '}
                        {document_types?.total ?? 0} data
                    </p>
                </CardFooter>
            </Card>

            <CreateSheet
                open={createOpen}
                onOpenChange={setCreateOpen}
                title="Tambah Data"
                description="Isi master tipe dokumen baru."
                formId="document-type-create"
                submitLabel="Simpan"
                processing={form.processing}
            >
                <form id="document-type-create" onSubmit={submitCreate}>
                    <FieldGroup>
                        <Field data-invalid={form.errors.code ? true : undefined}>
                            <FieldLabel htmlFor="create-code">Kode</FieldLabel>
                            <Input
                                id="create-code"
                                type="text"
                                required
                                value={form.data.code}
                                onChange={(e) => form.setData('code', e.target.value)}
                                aria-invalid={form.errors.code ? true : undefined}
                            />
                            {form.errors.code ? <FieldError>{form.errors.code}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.parent_id ? true : undefined}>
                            <FieldLabel htmlFor="create-parent_id">Induk</FieldLabel>
                            <Select
                                items={parentItems}
                                value={String(form.data.parent_id ?? 0)}
                                onValueChange={(value) => form.setData('parent_id', Number(value ?? 0))}
                            >
                                <SelectTrigger id="create-parent_id" className="w-full">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectGroup>
                                        {parentItems.map((item) => (
                                            <SelectItem key={item.value} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectGroup>
                                </SelectContent>
                            </Select>
                            {form.errors.parent_id ? <FieldError>{form.errors.parent_id}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.name ? true : undefined}>
                            <FieldLabel htmlFor="create-name">Nama</FieldLabel>
                            <Input
                                id="create-name"
                                type="text"
                                required
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                aria-invalid={form.errors.name ? true : undefined}
                            />
                            {form.errors.name ? <FieldError>{form.errors.name}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.abbreviation ? true : undefined}>
                            <FieldLabel htmlFor="create-abbreviation">Singkatan</FieldLabel>
                            <Input
                                id="create-abbreviation"
                                type="text"
                                required
                                value={form.data.abbreviation}
                                onChange={(e) => form.setData('abbreviation', e.target.value)}
                                aria-invalid={form.errors.abbreviation ? true : undefined}
                            />
                            {form.errors.abbreviation ? <FieldError>{form.errors.abbreviation}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.status ? true : undefined}>
                            <FieldLabel htmlFor="create-status">Status</FieldLabel>
                            <Select
                                items={statusItems}
                                value={form.data.status}
                                onValueChange={(value) => form.setData('status', value ?? '')}
                            >
                                <SelectTrigger id="create-status" className="w-full">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectGroup>
                                        {statusItems.map((item) => (
                                            <SelectItem key={item.value || 'empty'} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectGroup>
                                </SelectContent>
                            </Select>
                            {form.errors.status ? <FieldError>{form.errors.status}</FieldError> : null}
                        </Field>
                    </FieldGroup>
                </form>
            </CreateSheet>

            <ConfirmDelete
                open={pendingDelete !== null}
                title="Hapus tipe dokumen?"
                description={pendingDelete ? `Yakin akan menghapus ${pendingDelete.name}.` : ''}
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete) return;
                    setDeleting(true);
                    router.delete(`/admin/document-types/${pendingDelete.id}`, {
                        onFinish: () => {
                            setDeleting(false);
                            setPendingDelete(null);
                        },
                    });
                }}
            />
        </AdminLayout>
    );
}
