import { Link, router } from '@inertiajs/react';
import { ExternalLinkIcon, PlusIcon } from 'lucide-react';
import { useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { DocumentCatalogTable } from '@/components/documents/index/DocumentCatalogTable';
import { DocumentFilterBar, DocumentStatusTabs } from '@/components/documents/index/DocumentCatalogToolbar';
import {
    DOCUMENT_PER_PAGE_ITEMS,
    type DocumentFilterPatch,
    type DocumentFilters,
    type DocumentPaginator,
    type DocumentRow,
} from '@/components/documents/index/types';
import { useInertiaLoading } from '@/components/RecordsGrid';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardFooter, CardHeader } from '@/components/ui/card';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';

const DEFAULT_PER_PAGE = 20;

export default function DocumentsIndex({
    documents,
    filters,
    draft_count = 0,
    published_count = 0,
}: {
    documents: DocumentPaginator;
    filters: DocumentFilters;
    draft_count?: number;
    published_count?: number;
}) {
    const [pendingDelete, setPendingDelete] = useState<DocumentRow | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [togglingId, setTogglingId] = useState<number | null>(null);
    const loading = useInertiaLoading();

    const rows = documents?.data ?? [];
    const pageSize = documents?.per_page || DEFAULT_PER_PAGE;
    const hasFilters = Boolean(filters.q || filters.type || filters.status || filters.year || filters.sort);

    function visit(patch: DocumentFilterPatch) {
        const query: Record<string, string | number> = {};
        const nextQ = (patch.q ?? filters.q).trim();
        const nextType = patch.type ?? filters.type;
        const nextStatus = patch.status ?? filters.status;
        const nextYear = (patch.year ?? filters.year).trim();
        const nextSort = patch.sort ?? filters.sort;
        const nextPage = patch.page ?? documents.current_page;
        const nextPerPage = patch.per_page ?? pageSize;

        if (nextQ) query.q = nextQ;
        if (nextType) query.type = nextType;
        if (nextStatus) query.status = nextStatus;
        if (nextYear) query.year = nextYear;
        if (nextSort) query.sort = nextSort;
        if (nextPage > 1) query.page = nextPage;
        if (nextPerPage !== DEFAULT_PER_PAGE) query.per_page = nextPerPage;

        router.get('/admin/documents', query, { preserveState: true, preserveScroll: true });
    }

    function clearFilters() {
        router.get('/admin/documents', {}, { preserveState: true });
    }

    function handleTogglePublish(row: DocumentRow) {
        setTogglingId(row.id);
        router.post(
            `/admin/documents/${row.id}/toggle-publish`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setTogglingId(null),
            },
        );
    }

    return (
        <AdminLayout
            title="Dokumen Hukum"
            description="Kelola katalog peraturan perundang-undangan, monografi, artikel, dan putusan pengadilan."
            actions={
                <div className="flex flex-wrap items-center gap-2">
                    <Button
                        variant="outline"
                        size="sm"
                        render={<a href="/dokumen" target="_blank" rel="noopener noreferrer" />}
                        nativeButton={false}
                    >
                        <ExternalLinkIcon data-icon="inline-start" aria-hidden="true" />
                        Lihat Portal
                    </Button>
                    <Button render={<Link href="/admin/documents/create" />} nativeButton={false}>
                        <PlusIcon data-icon="inline-start" aria-hidden="true" />
                        Tambah Dokumen
                    </Button>
                </div>
            }
        >
            <div className="flex flex-col gap-5">
                <DocumentStatusTabs
                    status={filters.status}
                    draftCount={draft_count}
                    publishedCount={published_count}
                    onChange={(nextStatus) => visit({ status: nextStatus, page: 1 })}
                />

                <Card>
                    <CardHeader className="border-b border-border pb-4">
                        <DocumentFilterBar
                            filters={filters}
                            hasFilters={hasFilters}
                            onVisit={visit}
                            onClear={clearFilters}
                        />
                    </CardHeader>

                    <CardContent className="min-w-0 p-0">
                        {loading ? (
                            <>
                                <p className="sr-only" role="status">
                                    Memuat dokumen...
                                </p>
                                <div className="flex flex-col gap-2.5 p-4">
                                    <Skeleton className="h-10 w-full" />
                                    <Skeleton className="h-10 w-full" />
                                    <Skeleton className="h-10 w-full" />
                                    <Skeleton className="h-10 w-full" />
                                </div>
                            </>
                        ) : rows.length === 0 ? (
                            <div className="p-6">
                                {hasFilters ? (
                                    <Empty>
                                        <EmptyHeader>
                                            <EmptyTitle>Tidak ada dokumen yang cocok</EmptyTitle>
                                            <EmptyDescription>
                                                Ubah kata kunci, tipe, tahun, atau reset filter untuk melihat seluruh
                                                katalog.
                                            </EmptyDescription>
                                        </EmptyHeader>
                                        <EmptyContent>
                                            <Button type="button" size="sm" variant="outline" onClick={clearFilters}>
                                                Reset filter
                                            </Button>
                                        </EmptyContent>
                                    </Empty>
                                ) : (
                                    <Empty>
                                        <EmptyHeader>
                                            <EmptyTitle>Belum ada dokumen</EmptyTitle>
                                            <EmptyDescription>
                                                Tambah dokumen hukum untuk mulai mengatalogkan. Dokumen baru tersimpan
                                                sebagai Draft hingga siap dipublikasikan.
                                            </EmptyDescription>
                                        </EmptyHeader>
                                        <EmptyContent>
                                            <Button
                                                size="sm"
                                                render={<Link href="/admin/documents/create" />}
                                                nativeButton={false}
                                            >
                                                Tambah Dokumen
                                            </Button>
                                        </EmptyContent>
                                    </Empty>
                                )}
                            </div>
                        ) : (
                            <DocumentCatalogTable
                                rows={rows}
                                togglingId={togglingId}
                                onTogglePublish={handleTogglePublish}
                                onDelete={setPendingDelete}
                            />
                        )}
                    </CardContent>

                    <CardFooter className="flex flex-col gap-3 border-t border-border pt-4 sm:flex-row sm:items-center sm:justify-between">
                        <p className="text-xs tabular-nums text-muted-foreground">
                            Menampilkan {documents?.from ?? 0}–{documents?.to ?? 0} dari {documents?.total ?? 0} dokumen
                        </p>
                        <div className="flex flex-wrap items-center gap-2">
                            <div className="flex items-center gap-1.5">
                                <label htmlFor="admin-doc-per-page" className="text-xs text-muted-foreground">
                                    Per halaman
                                </label>
                                <Select
                                    items={DOCUMENT_PER_PAGE_ITEMS}
                                    value={String(pageSize)}
                                    onValueChange={(value) =>
                                        visit({ page: 1, per_page: Number(value ?? DEFAULT_PER_PAGE) })
                                    }
                                >
                                    <SelectTrigger id="admin-doc-per-page" size="sm" className="w-20">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        <SelectGroup>
                                            {DOCUMENT_PER_PAGE_ITEMS.map((item) => (
                                                <SelectItem key={item.value} value={item.value}>
                                                    {item.label}
                                                </SelectItem>
                                            ))}
                                        </SelectGroup>
                                    </SelectContent>
                                </Select>
                            </div>
                            <span className="px-1 text-xs tabular-nums text-muted-foreground">
                                Halaman {documents.current_page} dari {Math.max(1, documents.last_page)}
                            </span>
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
            </div>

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
