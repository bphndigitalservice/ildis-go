import { Link, router, useForm } from '@inertiajs/react';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';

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
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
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

const perPageItems = [
    { label: '10', value: '10' },
    { label: '20', value: '20' },
    { label: '50', value: '50' },
    { label: '100', value: '100' },
];

function useInertiaLoading() {
    const [loading, setLoading] = useState(false);

    useEffect(() => {
        const stopStart = router.on('start', () => setLoading(true));
        const stopFinish = router.on('finish', () => setLoading(false));
        return () => {
            stopStart();
            stopFinish();
        };
    }, []);

    return loading;
}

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

            <Card>
                <CardHeader>
                    <CardTitle>Daftar dokumen</CardTitle>
                    <CardDescription>
                        Menampilkan {documents?.from ?? 0}–{documents?.to ?? 0} dari {documents?.total ?? 0} dokumen.
                    </CardDescription>
                </CardHeader>
                <CardContent className="min-w-0">
                    {loading ? (
                        <p className="sr-only" role="status">
                            Memuat dokumen...
                        </p>
                    ) : null}
                    {loading ? (
                        <div className="flex flex-col gap-2">
                            <Skeleton className="h-8 w-full" />
                            <Skeleton className="h-8 w-full" />
                            <Skeleton className="h-8 w-full" />
                        </div>
                    ) : rows.length === 0 ? (
                        hasFilters ? (
                            <Empty>
                                <EmptyHeader>
                                    <EmptyTitle>Tidak ada dokumen yang cocok</EmptyTitle>
                                    <EmptyDescription>
                                        Ubah kata kunci atau hapus filter untuk melihat katalog.
                                    </EmptyDescription>
                                </EmptyHeader>
                                <EmptyContent>
                                    <Button type="button" size="sm" variant="outline" onClick={clearFilters}>
                                        Hapus filter
                                    </Button>
                                </EmptyContent>
                            </Empty>
                        ) : (
                            <Empty>
                                <EmptyHeader>
                                    <EmptyTitle>Belum ada dokumen</EmptyTitle>
                                    <EmptyDescription>
                                        Tambah dokumen hukum untuk mulai mengatalogkan. Dokumen baru tersimpan sebagai
                                        Draft.
                                    </EmptyDescription>
                                </EmptyHeader>
                                <EmptyContent>
                                    <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                        Tambah Dokumen
                                    </Button>
                                </EmptyContent>
                            </Empty>
                        )
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Judul</TableHead>
                                    <TableHead>Nomor</TableHead>
                                    <TableHead>Tipe</TableHead>
                                    <TableHead>TEU</TableHead>
                                    <TableHead className="text-end">Tahun</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead className="text-end">Aksi</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {rows.map((row) => (
                                    <TableRow key={row.id}>
                                        <TableCell>
                                            <Link
                                                href={`/admin/documents/${row.id}/edit`}
                                                className="font-medium text-foreground underline-offset-4 hover:underline"
                                            >
                                                {row.title}
                                            </Link>
                                        </TableCell>
                                        <TableCell>{row.nomor ?? '-'}</TableCell>
                                        <TableCell>
                                            {documentTypeLabel(row.document_type_code) ??
                                                String(row.document_type_code)}
                                        </TableCell>
                                        <TableCell>{row.teu ?? '-'}</TableCell>
                                        <TableCell className="text-end tabular-nums">
                                            {row.publication_year ?? '-'}
                                        </TableCell>
                                        <TableCell>
                                            <Badge variant={row.is_published ? 'default' : 'outline'}>
                                                {row.is_published ? 'Publik' : 'Draft'}
                                            </Badge>
                                        </TableCell>
                                        <TableCell>
                                            <div className="flex justify-end gap-1">
                                                {row.is_published ? (
                                                    <Button
                                                        variant="ghost"
                                                        size="sm"
                                                        render={
                                                            <a
                                                                href={documentPath(
                                                                    row.document_type_code,
                                                                    row.slug,
                                                                    row.id,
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
                                                    render={<Link href={`/admin/documents/${row.id}/edit`} />}
                                                    nativeButton={false}
                                                >
                                                    Edit
                                                </Button>
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => setPendingDelete(row)}
                                                >
                                                    Hapus
                                                </Button>
                                            </div>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                </CardContent>
                <CardFooter className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <p className="text-xs text-muted-foreground">
                        Ditampilkan {documents?.from ?? 0} - {documents?.to ?? 0} dari {documents?.total ?? 0} data
                    </p>
                    <div className="flex flex-wrap items-center gap-2">
                        <Field className="w-28">
                            <FieldLabel htmlFor="admin-doc-per-page" className="sr-only">
                                Baris per halaman
                            </FieldLabel>
                            <Select
                                items={perPageItems}
                                value={String(pageSize)}
                                onValueChange={(value) => visit({ page: 1, per_page: Number(value ?? 20) })}
                            >
                                <SelectTrigger id="admin-doc-per-page" size="sm" className="w-full">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectGroup>
                                        {perPageItems.map((item) => (
                                            <SelectItem key={item.value} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectGroup>
                                </SelectContent>
                            </Select>
                        </Field>
                        <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            disabled={documents.current_page <= 1}
                            onClick={() => visit({ page: documents.current_page - 1 })}
                        >
                            Sebelumnya
                        </Button>
                        <Button
                            type="button"
                            size="sm"
                            variant="outline"
                            disabled={documents.current_page >= documents.last_page}
                            onClick={() => visit({ page: documents.current_page + 1 })}
                        >
                            Berikutnya
                        </Button>
                    </div>
                </CardFooter>
            </Card>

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
                    <Card size="sm">
                        <CardHeader>
                            <CardTitle>Data Utama</CardTitle>
                            <CardDescription>Tipe, identitas, dan metadata dokumen.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <DocumentFormFields {...createFieldProps} part="meta" />
                        </CardContent>
                    </Card>
                    <Card size="sm">
                        <CardHeader>
                            <CardTitle>Data Dokumen</CardTitle>
                            <CardDescription>File PDF dokumen hukum wajib diunggah. PDF, maks. 16 MB.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <DocumentFormFields {...createFieldProps} part="files" />
                        </CardContent>
                    </Card>
                    <Card size="sm">
                        <CardHeader>
                            <CardTitle>Publikasi</CardTitle>
                            <CardDescription>
                                Draft tidak tampil di portal. Publikasikan hanya jika berkas boleh diunduh publik.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <DocumentFormFields {...createFieldProps} part="publish" />
                        </CardContent>
                    </Card>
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
