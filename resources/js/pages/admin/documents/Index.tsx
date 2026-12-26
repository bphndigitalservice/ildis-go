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
import { Frame, FrameDescription, FrameHeader, FramePanel, FrameTitle } from '@/components/reui/frame';
import { Button } from '@/components/ui/button';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { DOCUMENT_TYPES, documentTypeLabel } from '@/lib/document-types';

interface DocumentRow {
    id: number;
    document_type_code: number;
    title: string;
    slug?: string | null;
    publication_year?: string | null;
    is_published: boolean;
}

const typeItems = [
    { label: 'Semua Tipe', value: '' },
    ...DOCUMENT_TYPES.map((type) => ({ label: type.label, value: String(type.code) })),
];

export default function DocumentsIndex({
    documents,
    document_types = [],
    lookups = emptyLookups,
    filters,
}: {
    documents: DocumentRow[];
    document_types?: DocumentTypeOption[];
    lookups?: DocumentLookups;
    filters: { q: string; type: string };
}) {
    const [q, setQ] = useState(filters.q ?? '');
    const [type, setType] = useState(filters.type ?? '');
    const [pendingDelete, setPendingDelete] = useState<DocumentRow | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [createOpen, setCreateOpen] = useState(false);
    const loading = useInertiaLoading();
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

    function handleFilter(e: FormEvent) {
        e.preventDefault();
        router.get('/admin/documents', { q, type }, { preserveState: true });
    }

    function submitCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/documents', { forceFormData: true });
    }

    const columns = useMemo<ColumnDef<DataGridFeatures, DocumentRow>[]>(
        () => [
            {
                accessorKey: 'id',
                header: ({ column }) => <DataGridColumnHeader title="ID" column={column} />,
                cell: ({ row }) => <span className="text-muted-foreground tabular-nums">{row.original.id}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-10" /> },
            },
            {
                id: 'type',
                accessorFn: (row) => documentTypeLabel(row.document_type_code) ?? String(row.document_type_code),
                header: ({ column }) => <DataGridColumnHeader title="Tipe" column={column} />,
                meta: { skeleton: <Skeleton className="h-4 w-20" /> },
            },
            {
                accessorKey: 'title',
                header: ({ column }) => <DataGridColumnHeader title="Judul" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.title}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-48" />, autoSize: true },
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
            <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
                <form onSubmit={handleFilter} className="w-full lg:max-w-2xl">
                    <FieldGroup className="flex-row flex-wrap items-end gap-2">
                        <Field className="min-w-48 flex-1">
                            <FieldLabel htmlFor="admin-doc-q">Cari</FieldLabel>
                            <Input
                                id="admin-doc-q"
                                type="search"
                                value={q}
                                onChange={(e) => setQ(e.target.value)}
                                placeholder="Cari judul atau TEU..."
                            />
                        </Field>
                        <Field className="w-44">
                            <FieldLabel htmlFor="admin-doc-type">Tipe</FieldLabel>
                            <Select items={typeItems} value={type} onValueChange={(value) => setType(value ?? '')}>
                                <SelectTrigger id="admin-doc-type" className="w-full">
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
                        <Button type="submit" size="sm">
                            Filter
                        </Button>
                    </FieldGroup>
                </form>

                <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Dokumen
                </Button>
            </div>

            <Frame spacing="default">
                <FramePanel className="min-w-0">
                    <RecordsGrid
                        data={documents}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={documents.length}
                        isLoading={loading}
                        emptyMessage={
                            <GridEmpty
                                title="Belum ada dokumen"
                                description="Tambah dokumen hukum untuk mulai menerbitkan."
                                action={
                                    <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                        Tambah Dokumen
                                    </Button>
                                }
                            />
                        }
                    />
                </FramePanel>
            </Frame>

            <CreateSheet
                open={createOpen}
                onOpenChange={setCreateOpen}
                title="Tambah Dokumen"
                description="Pilih tipe, lalu jenis dokumen."
                formId="document-create"
                submitLabel="Simpan Dokumen"
                processing={form.processing}
                size="lg"
            >
                <form id="document-create" onSubmit={submitCreate} className="flex flex-col gap-4">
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
                                <FrameDescription>File PDF dokumen hukum wajib diunggah.</FrameDescription>
                            </FrameHeader>
                            <DocumentFormFields {...createFieldProps} part="files" />
                        </FramePanel>
                    </Frame>
                    <Frame spacing="sm">
                        <FramePanel>
                            <FrameHeader>
                                <FrameTitle>Publikasi</FrameTitle>
                                <FrameDescription>Atur tampilan dokumen di beranda dan katalog.</FrameDescription>
                            </FrameHeader>
                            <DocumentFormFields {...createFieldProps} part="publish" />
                        </FramePanel>
                    </Frame>
                </form>
            </CreateSheet>

            <ConfirmDelete
                open={pendingDelete !== null}
                title="Hapus dokumen?"
                description={pendingDelete ? `Yakin akan menghapus ${pendingDelete.title}.` : ''}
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
