import { Link, router, useForm } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { CreateSheet } from '@/components/CreateSheet';
import {
    DocumentFormFields,
    emptyDocumentForm,
    emptyLookups,
    type DocumentLookups,
    type DocumentTypeOption,
} from '@/components/DocumentFormFields';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { Badge } from '@/components/reui/badge';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Frame, FrameDescription, FrameFooter, FrameHeader, FramePanel, FrameTitle } from '@/components/reui/frame';
import { Button } from '@/components/ui/button';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { DOCUMENT_TYPES, documentPath, documentTypeLabel } from '@/lib/document-types';

interface DocumentRow {
    id: number;
    document_type_code: number;
    title: string;
    slug?: string | null;
    teu?: string | null;
    publication_year?: string | null;
    is_published: boolean;
    nomor?: string | null;
}

interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    from?: number | null;
    to?: number | null;
    total: number;
}

const typeItems = [
    { label: 'Semua Tipe', value: '' },
    ...DOCUMENT_TYPES.map((type) => ({ label: type.label, value: String(type.code) })),
];

const statusItems = [
    { label: 'Semua status', value: '' },
    { label: 'Draft', value: 'draft' },
    { label: 'Publik', value: 'published' },
];

export default function DocumentsIndex({
    documents,
    document_types = [],
    lookups = emptyLookups,
    filters,
    draft_count = 0,
    published_count = 0,
}: {
    documents: Paginator<DocumentRow>;
    document_types?: DocumentTypeOption[];
    lookups?: DocumentLookups;
    filters: { q: string; type: string; status?: string; per_page?: number };
    draft_count?: number;
    published_count?: number;
}) {
    const [q, setQ] = useState(filters.q ?? '');
    const [type, setType] = useState(filters.type ?? '');
    const [status, setStatus] = useState(filters.status ?? '');
    const [pendingDelete, setPendingDelete] = useState<DocumentRow | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [createOpen, setCreateOpen] = useState(false);
    const loading = useInertiaLoading();
    const rows = documents?.data ?? [];
    const pageSize = documents?.per_page || 20;
    const hasFilters = Boolean(filters.q || filters.type || filters.status);
    const form = useForm(emptyDocumentForm());
    const createFieldProps = {
        data: form.data,
        errors: form.errors,
        documentTypes: document_types,
        lookups,
        idPrefix: 'create',
        fileRequired: true,
        onChange: (patch: Partial<typeof form.data>) => form.setData({ ...form.data, ...patch }),
    };

    useEffect(() => {
        if (Object.keys(form.errors).length > 0) setCreateOpen(true);
    }, [form.errors]);

    function visit(next: { q?: string; type?: string; status?: string; page?: number; per_page?: number }) {
        const query: Record<string, string | number> = {};
        const nextQ = next.q ?? q;
        const nextType = next.type ?? type;
        const nextStatus = next.status ?? status;
        if (nextQ) query.q = nextQ;
        if (nextType) query.type = nextType;
        if (nextStatus) query.status = nextStatus;
        query.page = next.page ?? documents.current_page;
        query.per_page = next.per_page ?? pageSize;
        router.get('/admin/documents', query, { preserveState: true });
    }

    function handleFilter(e: FormEvent) {
        e.preventDefault();
        visit({ q, type, status, page: 1 });
    }

    function clearFilters() {
        setQ('');
        setType('');
        setStatus('');
        router.get('/admin/documents', {}, { preserveState: true });
    }

    function submitCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/documents', { forceFormData: true });
    }

    const columns = useMemo<ColumnDef<DataGridFeatures, DocumentRow>[]>(
        () => [
            {
                accessorKey: 'title',
                header: ({ column }) => <DataGridColumnHeader title="Judul" column={column} />,
                cell: ({ row }) => (
                    <Link
                        href={`/admin/documents/${row.original.id}/edit`}
                        className="font-medium text-foreground underline-offset-4 hover:underline"
                    >
                        {row.original.title}
                    </Link>
                ),
                meta: { skeleton: <Skeleton className="h-4 w-48" />, autoSize: true },
            },
            {
                accessorKey: 'nomor',
                header: ({ column }) => <DataGridColumnHeader title="Nomor" column={column} />,
                cell: ({ row }) => row.original.nomor ?? '-',
                meta: { skeleton: <Skeleton className="h-4 w-24" /> },
            },
            {
                id: 'type',
                accessorFn: (row) => documentTypeLabel(row.document_type_code) ?? String(row.document_type_code),
                header: ({ column }) => <DataGridColumnHeader title="Tipe" column={column} />,
                meta: { skeleton: <Skeleton className="h-4 w-20" /> },
            },
            {
                accessorKey: 'teu',
                header: ({ column }) => <DataGridColumnHeader title="TEU" column={column} />,
                cell: ({ row }) => row.original.teu ?? '-',
                meta: { skeleton: <Skeleton className="h-4 w-24" /> },
            },
            {
                accessorKey: 'publication_year',
                header: ({ column }) => <DataGridColumnHeader title="Tahun" column={column} />,
                cell: ({ row }) => row.original.publication_year ?? '-',
                meta: {
                    headerClassName: 'text-end [&>div]:justify-end',
                    cellClassName: 'text-end tabular-nums',
                    skeleton: <Skeleton className="h-4 w-12" />,
                },
            },
            {
                id: 'status',
                accessorFn: (row) => (row.is_published ? 'Publik' : 'Draft'),
                header: ({ column }) => <DataGridColumnHeader title="Status" column={column} />,
                cell: ({ row }) => (
                    <Badge variant={row.original.is_published ? 'success-light' : 'outline'}>
                        {row.original.is_published ? 'Publik' : 'Draft'}
                    </Badge>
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
                        {row.original.is_published ? (
                            <Button
                                variant="ghost"
                                size="sm"
                                render={
                                    <a
                                        href={documentPath(
                                            row.original.document_type_code,
                                            row.original.slug,
                                            row.original.id,
                                        )}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                    />
                                }
                                nativeButton={false}
                            >
                                Lihat di portal
                            </Button>
                        ) : null}
                        <Button
                            variant="ghost"
                            size="sm"
                            render={<Link href={`/admin/documents/${row.original.id}/edit`} />}
                            nativeButton={false}
                        >
                            Edit
                        </Button>
                        <Button type="button" variant="ghost" size="sm" onClick={() => setPendingDelete(row.original)}>
                            Hapus
                        </Button>
                    </div>
                ),
                meta: {
                    headerClassName: 'text-end [&>div]:justify-end',
                    cellClassName: 'text-end',
                    skeleton: <Skeleton className="h-4 w-20" />,
                },
            },
        ],
        [],
    );

    return (
        <AdminLayout title="Dokumen Hukum">
            <div className="flex flex-col gap-1">
                <h1 className="text-sm font-semibold tracking-tight">Dokumen Hukum</h1>
                <p className="text-xs text-muted-foreground">
                    {draft_count} Draft · {published_count} Publik
                    {hasFilters ? ' · filter aktif' : ''}
                </p>
            </div>

            <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
                <form onSubmit={handleFilter} className="w-full lg:max-w-3xl">
                    <FieldGroup className="flex-row flex-wrap items-end gap-2">
                        <Field className="min-w-48 flex-1">
                            <FieldLabel htmlFor="admin-doc-q">Cari</FieldLabel>
                            <Input
                                id="admin-doc-q"
                                type="search"
                                value={q}
                                onChange={(e) => setQ(e.target.value)}
                                placeholder="Cari judul, nomor, atau TEU..."
                            />
                        </Field>
                        <Field className="w-44">
                            <FieldLabel htmlFor="admin-doc-type">Tipe</FieldLabel>
                            <Select items={typeItems} value={type} onValueChange={(value) => setType(value ?? '')}>
                                <SelectTrigger id="admin-doc-type" size="sm" className="w-full">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectGroup>
                                        {typeItems.map((item) => (
                                            <SelectItem key={item.value || 'all'} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectGroup>
                                </SelectContent>
                            </Select>
                        </Field>
                        <Field className="w-40">
                            <FieldLabel htmlFor="admin-doc-status">Status</FieldLabel>
                            <Select
                                items={statusItems}
                                value={status}
                                onValueChange={(value) => setStatus(value ?? '')}
                            >
                                <SelectTrigger id="admin-doc-status" size="sm" className="w-full">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectGroup>
                                        {statusItems.map((item) => (
                                            <SelectItem key={item.value || 'all-status'} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectGroup>
                                </SelectContent>
                            </Select>
                        </Field>
                        <Button type="submit" size="sm">
                            Filter
                        </Button>
                        {hasFilters ? (
                            <Button type="button" size="sm" variant="outline" onClick={clearFilters}>
                                Hapus filter
                            </Button>
                        ) : null}
                    </FieldGroup>
                </form>

                <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Dokumen
                </Button>
            </div>

            <Frame spacing="default">
                <FramePanel className="min-w-0">
                    <FrameHeader>
                        <FrameTitle>Daftar dokumen</FrameTitle>
                        <FrameDescription>
                            Menampilkan {documents?.from ?? 0}–{documents?.to ?? 0} dari {documents?.total ?? 0}{' '}
                            dokumen.
                        </FrameDescription>
                    </FrameHeader>
                    {loading ? (
                        <p className="sr-only" role="status">
                            Memuat dokumen...
                        </p>
                    ) : null}
                    <RecordsGrid
                        data={rows}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={documents?.total ?? 0}
                        isLoading={loading}
                        manualPagination
                        pageIndex={(documents?.current_page ?? 1) - 1}
                        pageSize={pageSize}
                        onPaginationChange={(next) => visit({ page: next.pageIndex + 1, per_page: next.pageSize })}
                        cellSelection={false}
                        emptyMessage={
                            hasFilters ? (
                                <GridEmpty
                                    title="Tidak ada dokumen yang cocok"
                                    description="Ubah kata kunci atau hapus filter untuk melihat katalog."
                                    action={
                                        <Button type="button" size="sm" variant="outline" onClick={clearFilters}>
                                            Hapus filter
                                        </Button>
                                    }
                                />
                            ) : (
                                <GridEmpty
                                    title="Belum ada dokumen"
                                    description="Tambah dokumen hukum untuk mulai mengatalogkan. Dokumen baru tersimpan sebagai Draft."
                                    action={
                                        <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                            Tambah Dokumen
                                        </Button>
                                    }
                                />
                            )
                        }
                    />
                    <FrameFooter>
                        <p className="text-xs text-muted-foreground">
                            Ditampilkan {documents?.from ?? 0} - {documents?.to ?? 0} dari {documents?.total ?? 0} data
                        </p>
                    </FrameFooter>
                </FramePanel>
            </Frame>

            <CreateSheet
                open={createOpen}
                onOpenChange={setCreateOpen}
                title="Tambah Dokumen"
                description="Isi metadata, unggah PDF, lalu simpan sebagai Draft atau publikasikan."
                formId="document-create"
                submitLabel="Simpan Dokumen"
                processing={form.processing}
                size="lg"
            >
                <form id="document-create" noValidate onSubmit={submitCreate} className="flex flex-col gap-4">
                    <Frame spacing="sm">
                        <FramePanel>
                            <FrameHeader>
                                <FrameTitle>Data Utama</FrameTitle>
                                <FrameDescription>Tipe, identitas, dan metadata dokumen.</FrameDescription>
                            </FrameHeader>
                            <DocumentFormFields {...createFieldProps} part="meta" />
                        </FramePanel>
                    </Frame>
                    <Frame spacing="sm">
                        <FramePanel>
                            <FrameHeader>
                                <FrameTitle>Data Dokumen</FrameTitle>
                                <FrameDescription>
                                    File PDF dokumen hukum wajib diunggah. PDF, maks. 16 MB.
                                </FrameDescription>
                            </FrameHeader>
                            <DocumentFormFields {...createFieldProps} part="files" />
                        </FramePanel>
                    </Frame>
                    <Frame spacing="sm">
                        <FramePanel>
                            <FrameHeader>
                                <FrameTitle>Publikasi</FrameTitle>
                                <FrameDescription>
                                    Draft tidak tampil di portal. Publikasikan hanya jika berkas boleh diunduh publik.
                                </FrameDescription>
                            </FrameHeader>
                            <DocumentFormFields {...createFieldProps} part="publish" />
                        </FramePanel>
                    </Frame>
                </form>
            </CreateSheet>

            <ConfirmDelete
                open={pendingDelete !== null}
                title="Hapus dokumen?"
                description={
                    pendingDelete
                        ? `Yakin akan menghapus ${pendingDelete.title} (${pendingDelete.is_published ? 'Publik' : 'Draft'}). Halaman publik dan berkas terkait ikut hilang. Tindakan ini tidak dapat dibatalkan.`
                        : ''
                }
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete) return;
                    setDeleting(true);
                    router.delete(`/admin/documents/${pendingDelete.id}`, {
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
