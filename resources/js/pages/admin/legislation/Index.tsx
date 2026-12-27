import { Link, router } from '@inertiajs/react';
import { ExternalLinkIcon, PlusIcon } from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { documentPath } from '@/lib/document-types';
import { formatDocumentTypeName } from '@/lib/public-nav';

interface ClusteredType {
    id: number;
    name: string;
    slug: string;
    count: number;
}

interface DocumentRow {
    id: number;
    document_type_code: number;
    document_type_id?: number | null;
    document_type_name?: string | null;
    title: string;
    slug?: string | null;
    publication_year?: string | null;
    acquisition_source?: string | null;
    subjects?: string | null;
    is_published: boolean;
    view_count: number;
    download_count: number;
}

interface Paginator<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    from: number;
    to: number;
    total: number;
}

interface AdminFilters {
    q?: string;
    type_id?: number;
    year?: string;
    status?: string;
    per_page?: number;
}

interface DraftRequest {
    id: number;
    requester_name: string;
    subject?: string | null;
    status: string;
}

const statusItems = [
    { label: 'Semua status', value: '' },
    { label: 'Verified', value: 'published' },
    { label: 'Unverified', value: 'draft' },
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

function idToString(value?: number) {
    return value && value > 0 ? String(value) : '';
}

export default function LegislationIndex({
    documents,
    clustered_types = [],
    active_type = null,
    filters = {},
    draft_count = 0,
    published_count = 0,
    requests = [],
}: {
    documents: Paginator<DocumentRow>;
    clustered_types?: ClusteredType[];
    active_type?: ClusteredType | null;
    filters?: AdminFilters;
    draft_count?: number;
    published_count?: number;
    requests?: DraftRequest[];
}) {
    const [q, setQ] = useState(filters.q ?? '');
    const [typeId, setTypeId] = useState(idToString(filters.type_id));
    const [year, setYear] = useState(filters.year ?? '');
    const [status, setStatus] = useState(filters.status ?? '');
    const [pendingDelete, setPendingDelete] = useState<DocumentRow | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [togglingId, setTogglingId] = useState<number | null>(null);
    const loading = useInertiaLoading();

    useEffect(() => {
        setQ(filters.q ?? '');
        setTypeId(idToString(filters.type_id));
        setYear(filters.year ?? '');
        setStatus(filters.status ?? '');
    }, [filters.q, filters.type_id, filters.year, filters.status]);

    const rows = documents?.data ?? [];
    const pageSize = documents?.per_page || 20;
    const currentPage = documents?.current_page || 1;
    const lastPage = documents?.last_page || 1;
    const hasFilters = Boolean(filters.q || filters.type_id || filters.year || filters.status);

    const typeSelectItems = [
        { label: 'Semua Jenis Dokumen', value: '' },
        ...clustered_types.map((item) => ({
            label: `${formatDocumentTypeName(item.name)} (${item.count})`,
            value: String(item.id),
        })),
    ];

    function visit(next: {
        q?: string;
        type_id?: string;
        year?: string;
        status?: string;
        page?: number;
        per_page?: number;
    }) {
        const query: Record<string, string | number> = {};
        const nextQ = (next.q ?? q).trim();
        const nextTypeId = next.type_id ?? typeId;
        const nextYear = (next.year ?? year).trim();
        const nextStatus = next.status ?? status;
        if (nextQ) query.q = nextQ;
        if (nextTypeId) query.type_id = nextTypeId;
        if (nextYear) query.year = nextYear;
        if (nextStatus) query.status = nextStatus;
        query.page = next.page ?? currentPage;
        query.per_page = next.per_page ?? pageSize;
        router.get('/admin/legislation', query, { preserveState: true });
    }

    function handleFilter(e: FormEvent) {
        e.preventDefault();
        visit({ q, type_id: typeId, year, status, page: 1 });
    }

    function clearFilters() {
        setQ('');
        setTypeId('');
        setYear('');
        setStatus('');
        router.get('/admin/legislation', {}, { preserveState: true });
    }

    function handleTogglePublish(row: DocumentRow) {
        setTogglingId(row.id);
        router.post(
            `/admin/legislation/documents/${row.id}/toggle-publish`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setTogglingId(null),
            },
        );
    }

    const pageHeading = active_type ? formatDocumentTypeName(active_type.name) : 'Dokumen Pembentukan PUU';
    const portalHref = active_type
        ? `/pembentukan-puu?type=${encodeURIComponent(active_type.slug)}`
        : '/pembentukan-puu';
    const createHref = active_type
        ? `/admin/legislation/create?type_id=${active_type.id}`
        : '/admin/legislation/create';
    const editHref = (id: number) =>
        active_type
            ? `/admin/legislation/documents/${id}/edit?type_id=${active_type.id}`
            : `/admin/legislation/documents/${id}/edit`;

    return (
        <AdminLayout
            title={pageHeading}
            description={`${draft_count} Unverified · ${published_count} Verified${hasFilters ? ' · filter aktif' : ''}`}
            actions={
                <div className="flex flex-wrap items-center gap-2">
                    <Button
                        variant="outline"
                        size="sm"
                        render={<a href={portalHref} target="_blank" rel="noopener noreferrer" />}
                        nativeButton={false}
                    >
                        <ExternalLinkIcon data-icon="inline-start" aria-hidden="true" />
                        Lihat Portal
                    </Button>
                    <Button render={<Link href={createHref} />} nativeButton={false}>
                        <PlusIcon data-icon="inline-start" aria-hidden="true" />
                        Tambah Data
                    </Button>
                </div>
            }
        >
            <div className="flex flex-col gap-6">
                <form onSubmit={handleFilter} className="w-full">
                    <FieldGroup className="flex-row flex-wrap items-end gap-2">
                        <Field className="min-w-48 flex-1">
                            <FieldLabel htmlFor="admin-puu-q">Cari</FieldLabel>
                            <Input
                                id="admin-puu-q"
                                type="search"
                                value={q}
                                onChange={(e) => setQ(e.target.value)}
                                placeholder="Cari judul, subjek, TEU, atau sumber..."
                            />
                        </Field>
                        <Field className="w-60">
                            <FieldLabel htmlFor="admin-puu-type">Jenis Dokumen</FieldLabel>
                            <Select
                                items={typeSelectItems}
                                value={typeId}
                                onValueChange={(value) => {
                                    const next = value ?? '';
                                    setTypeId(next);
                                    visit({ type_id: next, page: 1 });
                                }}
                            >
                                <SelectTrigger id="admin-puu-type" size="sm" className="w-full">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectGroup>
                                        {typeSelectItems.map((item) => (
                                            <SelectItem key={item.value || 'all-types'} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectGroup>
                                </SelectContent>
                            </Select>
                        </Field>
                        <Field className="w-28">
                            <FieldLabel htmlFor="admin-puu-year">Tahun</FieldLabel>
                            <Input
                                id="admin-puu-year"
                                inputMode="numeric"
                                value={year}
                                onChange={(e) => setYear(e.target.value)}
                                placeholder="Semua"
                            />
                        </Field>
                        <Field className="w-40">
                            <FieldLabel htmlFor="admin-puu-status">Status Verifikasi</FieldLabel>
                            <Select
                                items={statusItems}
                                value={status}
                                onValueChange={(value) => setStatus(value ?? '')}
                            >
                                <SelectTrigger id="admin-puu-status" size="sm" className="w-full">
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
                        <Button type="submit" size="sm" variant="outline">
                            Filter
                        </Button>
                        {hasFilters ? (
                            <Button type="button" size="sm" variant="outline" onClick={clearFilters}>
                                Hapus filter
                            </Button>
                        ) : null}
                    </FieldGroup>
                </form>

                <Card>
                    <CardHeader>
                        <CardTitle>Data Dokumen Pembentukan PUU</CardTitle>
                        <CardDescription>
                            Ditampilkan {documents?.from ?? 0} - {documents?.to ?? 0} dari {documents?.total ?? 0} data.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="min-w-0">
                        {loading ? (
                            <p className="sr-only" role="status">
                                Memuat dokumen pembentukan PUU...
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
                                            Ubah jenis dokumen, kata kunci, atau hapus filter untuk melihat semua data.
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
                                        <EmptyTitle>Belum ada dokumen pembentukan PUU</EmptyTitle>
                                        <EmptyDescription>
                                            Tambahkan dokumen dengan jenis yang termasuk dalam kelompok Pembentukan PUU.
                                        </EmptyDescription>
                                    </EmptyHeader>
                                    <EmptyContent>
                                        <Button size="sm" render={<Link href={createHref} />} nativeButton={false}>
                                            Tambah Data
                                        </Button>
                                    </EmptyContent>
                                </Empty>
                            )
                        ) : (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead className="w-12 text-center">No</TableHead>
                                        <TableHead className="w-48">Jenis Dokumen</TableHead>
                                        <TableHead>Judul Dokumen</TableHead>
                                        <TableHead className="w-20 text-end">Tahun</TableHead>
                                        <TableHead className="w-36">Sumber Perolehan</TableHead>
                                        <TableHead className="w-44">Subyek</TableHead>
                                        <TableHead className="w-32">Status Verifikasi</TableHead>
                                        <TableHead className="text-end">Aksi</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {rows.map((row, index) => (
                                        <TableRow key={row.id}>
                                            <TableCell className="text-center text-muted-foreground tabular-nums">
                                                {(currentPage - 1) * pageSize + index + 1}
                                            </TableCell>
                                            <TableCell className="whitespace-normal">
                                                {row.document_type_name
                                                    ? formatDocumentTypeName(row.document_type_name)
                                                    : '-'}
                                            </TableCell>
                                            <TableCell className="whitespace-normal">
                                                <Link
                                                    href={editHref(row.id)}
                                                    className="font-medium text-foreground underline-offset-4 hover:underline"
                                                >
                                                    {row.title}
                                                </Link>
                                            </TableCell>
                                            <TableCell className="text-end tabular-nums">
                                                {row.publication_year ?? '-'}
                                            </TableCell>
                                            <TableCell className="whitespace-normal">
                                                {row.acquisition_source || '-'}
                                            </TableCell>
                                            <TableCell className="whitespace-normal">{row.subjects || '-'}</TableCell>
                                            <TableCell>
                                                <Badge variant={row.is_published ? 'default' : 'outline'}>
                                                    {row.is_published ? 'Verified' : 'Unverified'}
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
                                                            Lihat
                                                        </Button>
                                                    ) : null}
                                                    <Button
                                                        variant="ghost"
                                                        size="sm"
                                                        render={<Link href={editHref(row.id)} />}
                                                        nativeButton={false}
                                                    >
                                                        Ubah
                                                    </Button>
                                                    <Button
                                                        type="button"
                                                        variant="ghost"
                                                        size="sm"
                                                        disabled={togglingId === row.id}
                                                        onClick={() => handleTogglePublish(row)}
                                                    >
                                                        {row.is_published ? 'Batalkan' : 'Verifikasi'}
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
                                <FieldLabel htmlFor="admin-puu-per-page" className="sr-only">
                                    Baris per halaman
                                </FieldLabel>
                                <Select
                                    items={perPageItems}
                                    value={String(pageSize)}
                                    onValueChange={(value) => visit({ page: 1, per_page: Number(value ?? 20) })}
                                >
                                    <SelectTrigger id="admin-puu-per-page" size="sm" className="w-full">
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
                                disabled={currentPage <= 1}
                                onClick={() => visit({ page: currentPage - 1 })}
                            >
                                Sebelumnya
                            </Button>
                            <Button
                                type="button"
                                size="sm"
                                variant="outline"
                                disabled={currentPage >= lastPage}
                                onClick={() => visit({ page: currentPage + 1 })}
                            >
                                Berikutnya
                            </Button>
                        </div>
                    </CardFooter>
                </Card>

                {requests.length > 0 ? (
                    <Card>
                        <CardHeader>
                            <CardTitle>Usulan Masyarakat</CardTitle>
                            <CardDescription>Usulan yang masuk dari portal pembentukan PUU.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <ul className="flex flex-col">
                                {requests.map((req) => (
                                    <li
                                        key={req.id}
                                        className="flex items-center justify-between gap-4 border-b py-2 last:border-b-0"
                                    >
                                        <span className="text-sm">
                                            <strong>{req.requester_name}</strong> — {req.subject ?? '-'}
                                        </span>
                                        <Badge variant="outline">{req.status}</Badge>
                                    </li>
                                ))}
                            </ul>
                        </CardContent>
                    </Card>
                ) : null}
            </div>

            <ConfirmDelete
                open={pendingDelete !== null}
                title="Hapus dokumen?"
                description={
                    pendingDelete
                        ? `Yakin akan menghapus ${pendingDelete.title}. Tindakan ini tidak dapat dibatalkan.`
                        : ''
                }
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete) return;
                    setDeleting(true);
                    router.delete(`/admin/legislation/documents/${pendingDelete.id}`, {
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
