import { Link, router, useForm } from '@inertiajs/react';
import {
    ChevronDownIcon,
    ChevronRightIcon,
    ChevronsDownUpIcon,
    ChevronsUpDownIcon,
    CornerDownRightIcon,
    EyeIcon,
    FolderTreeIcon,
    MoreHorizontalIcon,
    PencilIcon,
    PlusIcon,
    RotateCcwIcon,
    SearchIcon,
    Trash2Icon,
    XIcon,
} from 'lucide-react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { CreateSheet } from '@/components/CreateSheet';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { cn } from '@/lib/utils';

import {
    computeExcludedParentIds,
    DocumentTypeFormFields,
    type DocumentTypeFormValues,
    type DocumentTypeNode,
    DocumentTypeStatusBadge,
    type DocumentTypeSummary,
    type ParentOption,
} from './shared';

type SheetMode =
    | { kind: 'closed' }
    | { kind: 'create'; parentId: number; parentName?: string }
    | { kind: 'edit'; node: DocumentTypeNode };

const STATUS_FILTER_OPTIONS = [
    { label: 'Semua status', value: 'all' },
    { label: 'Publik', value: 'Publish' },
    { label: 'Tidak Publik', value: 'Tidak Publish' },
];

export default function DocumentTypesIndex({
    document_types = [],
    summary,
    parent_options = [],
    filters,
}: {
    document_types: DocumentTypeNode[];
    summary?: DocumentTypeSummary;
    parent_options: ParentOption[];
    filters: { q?: string; parent_id?: string; status?: string };
}) {
    const [q, setQ] = useState(filters?.q ?? '');
    const [parentFilter, setParentFilter] = useState(filters?.parent_id || 'all');
    const [statusFilter, setStatusFilter] = useState(filters?.status || 'all');
    const [collapsedIds, setCollapsedIds] = useState<Set<number>>(() => new Set());
    const [sheet, setSheet] = useState<SheetMode>({ kind: 'closed' });
    const [pendingDelete, setPendingDelete] = useState<DocumentTypeNode | null>(null);
    const [deleting, setDeleting] = useState(false);

    useEffect(() => {
        setQ(filters?.q ?? '');
        setParentFilter(filters?.parent_id || 'all');
        setStatusFilter(filters?.status || 'all');
    }, [filters?.q, filters?.parent_id, filters?.status]);

    const form = useForm<DocumentTypeFormValues>({
        code: '',
        parent_id: 0,
        name: '',
        abbreviation: '',
        status: 'Publish',
        return_to: 'index',
    });

    const nodesById = useMemo(() => {
        const map = new Map<number, DocumentTypeNode>();
        for (const node of document_types) {
            map.set(node.id, node);
        }
        return map;
    }, [document_types]);

    const rootNodes = useMemo(
        () => document_types.filter((node) => !node.parent_id),
        [document_types],
    );

    const parentFilterOptions = useMemo(
        () => [
            { label: 'Semua kategori', value: 'all' },
            { label: 'Hanya kategori utama', value: 'root' },
            ...rootNodes.map((root) => ({ label: root.name, value: String(root.id) })),
        ],
        [rootNodes],
    );

    const hasActiveFilter = q.trim() !== '' || parentFilter !== 'all' || statusFilter !== 'all';

    const { visibleRows, directMatchIds } = useMemo(() => {
        const query = q.trim().toLowerCase();

        const rootOf = (node: DocumentTypeNode): number => {
            let curr: DocumentTypeNode | undefined = node;
            const seen = new Set<number>();
            while (curr && curr.parent_id && !seen.has(curr.id)) {
                seen.add(curr.id);
                const parent = nodesById.get(curr.parent_id);
                if (!parent) break;
                curr = parent;
            }
            return curr?.id ?? node.id;
        };

        const matchesFilter = (node: DocumentTypeNode): boolean => {
            if (statusFilter !== 'all' && (node.status ?? '') !== statusFilter) {
                return false;
            }
            if (parentFilter === 'root' && node.parent_id) {
                return false;
            }
            if (parentFilter !== 'all' && parentFilter !== 'root') {
                const targetRootId = Number(parentFilter);
                if (rootOf(node) !== targetRootId) {
                    return false;
                }
            }
            if (query !== '') {
                const haystack = [
                    node.name,
                    node.code,
                    node.abbreviation,
                    node.parent_name,
                    ...(node.path ?? []),
                ]
                    .join(' ')
                    .toLowerCase();
                if (!haystack.includes(query)) {
                    return false;
                }
            }
            return true;
        };

        if (!hasActiveFilter) {
            const rows: DocumentTypeNode[] = [];
            for (const node of document_types) {
                let hidden = false;
                let currParentId = node.parent_id ?? null;
                const seen = new Set<number>();
                while (currParentId && !seen.has(currParentId)) {
                    seen.add(currParentId);
                    if (collapsedIds.has(currParentId)) {
                        hidden = true;
                        break;
                    }
                    currParentId = nodesById.get(currParentId)?.parent_id ?? null;
                }
                if (!hidden) {
                    rows.push(node);
                }
            }
            return { visibleRows: rows, directMatchIds: new Set<number>() };
        }

        const matched = new Set<number>();
        const included = new Set<number>();
        for (const node of document_types) {
            if (matchesFilter(node)) {
                matched.add(node.id);
                included.add(node.id);
                let currParentId = node.parent_id ?? null;
                const seen = new Set<number>();
                while (currParentId && !seen.has(currParentId)) {
                    seen.add(currParentId);
                    included.add(currParentId);
                    currParentId = nodesById.get(currParentId)?.parent_id ?? null;
                }
            }
        }

        return {
            visibleRows: document_types.filter((node) => included.has(node.id)),
            directMatchIds: matched,
        };
    }, [document_types, nodesById, q, parentFilter, statusFilter, hasActiveFilter, collapsedIds]);

    const expandableIds = useMemo(
        () => document_types.filter((node) => node.children_count > 0).map((node) => node.id),
        [document_types],
    );
    const allCollapsed = expandableIds.length > 0 && expandableIds.every((id) => collapsedIds.has(id));

    const sheetParentOptions = useMemo(() => {
        if (sheet.kind !== 'edit') {
            return parent_options;
        }
        const excluded = computeExcludedParentIds(document_types, sheet.node.id);
        return parent_options.filter((option) => !excluded.has(option.id));
    }, [sheet, document_types, parent_options]);

    function toggleBranch(id: number) {
        setCollapsedIds((prev) => {
            const next = new Set(prev);
            if (next.has(id)) {
                next.delete(id);
            } else {
                next.add(id);
            }
            return next;
        });
    }

    function toggleAllBranches() {
        if (allCollapsed) {
            setCollapsedIds(new Set());
            return;
        }
        setCollapsedIds(new Set(expandableIds));
    }

    function openCreateSheet(parent?: DocumentTypeNode) {
        form.clearErrors();
        form.setData({
            code: '',
            parent_id: parent?.id ?? 0,
            name: '',
            abbreviation: '',
            status: 'Publish',
            return_to: 'index',
        });
        setSheet({
            kind: 'create',
            parentId: parent?.id ?? 0,
            parentName: parent?.name,
        });
    }

    function openEditSheet(node: DocumentTypeNode) {
        form.clearErrors();
        form.setData({
            code: node.code,
            parent_id: node.parent_id ?? 0,
            name: node.name,
            abbreviation: node.abbreviation,
            status: node.status || 'Publish',
            return_to: 'index',
        });
        setSheet({ kind: 'edit', node });
    }

    function closeSheet() {
        setSheet({ kind: 'closed' });
        form.clearErrors();
        form.reset();
    }

    function submitSheet(e: FormEvent) {
        e.preventDefault();
        if (sheet.kind === 'edit') {
            form.put(`/admin/document-types/${sheet.node.id}`, {
                preserveScroll: true,
                onSuccess: () => closeSheet(),
            });
            return;
        }
        form.post('/admin/document-types', {
            preserveScroll: true,
            onSuccess: () => closeSheet(),
        });
    }

    function resetFilters() {
        setQ('');
        setParentFilter('all');
        setStatusFilter('all');
        if (filters?.q || filters?.parent_id || filters?.status) {
            router.get('/admin/document-types', {}, { preserveState: true, replace: true });
        }
    }

    const stats = summary ?? {
        total: document_types.length,
        root_count: rootNodes.length,
        sub_count: document_types.length - rootNodes.length,
        published: document_types.filter((d) => d.status === 'Publish').length,
        unpublished: document_types.filter((d) => d.status !== 'Publish').length,
    };

    const deleteBlocked =
        pendingDelete !== null && (pendingDelete.children_count > 0 || pendingDelete.documents_count > 0);

    return (
        <AdminLayout
            title="Tipe Dokumen"
            description="Kelola struktur hierarki tipe dokumen JDIH beserta sub-tipe dan status publikasinya."
            actions={
                <Button type="button" onClick={() => openCreateSheet()}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Tipe Dokumen
                </Button>
            }
        >
            <div className="flex flex-col gap-4">
                <div className="flex flex-wrap items-center gap-x-6 gap-y-2 border-b pb-3 text-xs text-muted-foreground">
                    <span>
                        <strong className="font-semibold text-foreground tabular-nums">{stats.total}</strong> total tipe
                    </span>
                    <span>
                        <strong className="font-semibold text-foreground tabular-nums">{stats.root_count}</strong>{' '}
                        kategori utama
                    </span>
                    <span>
                        <strong className="font-semibold text-foreground tabular-nums">{stats.sub_count}</strong>{' '}
                        sub-tipe
                    </span>
                    <span>
                        <strong className="font-semibold text-foreground tabular-nums">{stats.published}</strong> publik
                    </span>
                    {stats.unpublished > 0 ? (
                        <span>
                            <strong className="font-semibold text-foreground tabular-nums">{stats.unpublished}</strong>{' '}
                            tidak publik
                        </span>
                    ) : null}
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <div className="relative min-w-60 flex-1 sm:max-w-sm">
                        <SearchIcon className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
                        <Input
                            id="document-type-q"
                            type="search"
                            aria-label="Cari tipe dokumen"
                            value={q}
                            onChange={(e) => setQ(e.target.value)}
                            placeholder="Cari nama, kode, singkatan, atau induk..."
                            className="pr-8 pl-8"
                        />
                        {q ? (
                            <Button
                                type="button"
                                variant="ghost"
                                size="icon-xs"
                                aria-label="Hapus kata kunci pencarian"
                                onClick={() => setQ('')}
                                className="absolute top-1/2 right-1 -translate-y-1/2"
                            >
                                <XIcon className="size-3.5" />
                            </Button>
                        ) : null}
                    </div>

                    <Select
                        items={parentFilterOptions}
                        value={parentFilter}
                        onValueChange={(value) => setParentFilter(value ?? 'all')}
                    >
                        <SelectTrigger aria-label="Filter kategori induk" className="w-full sm:w-52">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectGroup>
                                {parentFilterOptions.map((item) => (
                                    <SelectItem key={item.value} value={item.value}>
                                        {item.label}
                                    </SelectItem>
                                ))}
                            </SelectGroup>
                        </SelectContent>
                    </Select>

                    <Select
                        items={STATUS_FILTER_OPTIONS}
                        value={statusFilter}
                        onValueChange={(value) => setStatusFilter(value ?? 'all')}
                    >
                        <SelectTrigger aria-label="Filter status publikasi" className="w-full sm:w-40">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectGroup>
                                {STATUS_FILTER_OPTIONS.map((item) => (
                                    <SelectItem key={item.value} value={item.value}>
                                        {item.label}
                                    </SelectItem>
                                ))}
                            </SelectGroup>
                        </SelectContent>
                    </Select>

                    {hasActiveFilter ? (
                        <Button type="button" variant="ghost" size="sm" onClick={resetFilters}>
                            <RotateCcwIcon data-icon="inline-start" />
                            Reset
                        </Button>
                    ) : null}

                    {expandableIds.length > 0 && !hasActiveFilter ? (
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            onClick={toggleAllBranches}
                            className="ms-auto"
                        >
                            {allCollapsed ? (
                                <>
                                    <ChevronsUpDownIcon data-icon="inline-start" />
                                    Buka Semua
                                </>
                            ) : (
                                <>
                                    <ChevronsDownUpIcon data-icon="inline-start" />
                                    Tutup Semua
                                </>
                            )}
                        </Button>
                    ) : null}
                </div>

                <div className="overflow-hidden border bg-card">
                    {visibleRows.length === 0 ? (
                        <Empty className="py-12">
                            <EmptyHeader>
                                <EmptyMedia variant="icon">
                                    <FolderTreeIcon />
                                </EmptyMedia>
                                <EmptyTitle>
                                    {hasActiveFilter
                                        ? 'Tidak ada tipe dokumen yang cocok'
                                        : 'Belum ada tipe dokumen'}
                                </EmptyTitle>
                                <EmptyDescription>
                                    {hasActiveFilter
                                        ? 'Ubah kata kunci pencarian atau reset filter untuk melihat seluruh hierarki.'
                                        : 'Tambahkan kategori utama dan sub-tipe untuk mulai menyusun taksonomi dokumen JDIH.'}
                                </EmptyDescription>
                            </EmptyHeader>
                            <EmptyContent>
                                {hasActiveFilter ? (
                                    <Button type="button" variant="outline" size="sm" onClick={resetFilters}>
                                        <RotateCcwIcon data-icon="inline-start" />
                                        Reset Filter
                                    </Button>
                                ) : (
                                    <Button type="button" size="sm" onClick={() => openCreateSheet()}>
                                        <PlusIcon data-icon="inline-start" />
                                        Tambah Tipe Dokumen
                                    </Button>
                                )}
                            </EmptyContent>
                        </Empty>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow className="bg-muted/40 hover:bg-muted/40">
                                    <TableHead className="min-w-72 pl-3">Tipe Dokumen</TableHead>
                                    <TableHead className="w-28">Kode</TableHead>
                                    <TableHead className="w-28">Singkatan</TableHead>
                                    <TableHead className="w-24 text-right">Sub-tipe</TableHead>
                                    <TableHead className="w-24 text-right">Dokumen</TableHead>
                                    <TableHead className="w-28">Status</TableHead>
                                    <TableHead className="w-40 pr-3 text-right">Aksi</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {visibleRows.map((node) => {
                                    const hasChildren = node.children_count > 0;
                                    const isExpanded = hasActiveFilter || !collapsedIds.has(node.id);
                                    const isAncestorContextOnly = hasActiveFilter && !directMatchIds.has(node.id);
                                    const isRoot = node.depth === 0;

                                    return (
                                        <TableRow
                                            key={node.id}
                                            className={cn(
                                                isRoot && 'bg-muted/15',
                                                isAncestorContextOnly && 'opacity-60',
                                            )}
                                        >
                                            <TableCell className="pl-3 whitespace-normal">
                                                <div
                                                    className="flex items-center gap-1.5"
                                                    style={{ paddingLeft: `${node.depth * 22}px` }}
                                                >
                                                    {hasChildren ? (
                                                        <Button
                                                            type="button"
                                                            variant="ghost"
                                                            size="icon-xs"
                                                            disabled={hasActiveFilter}
                                                            aria-expanded={isExpanded}
                                                            aria-label={
                                                                isExpanded
                                                                    ? `Tutup sub-tipe ${node.name}`
                                                                    : `Buka sub-tipe ${node.name}`
                                                            }
                                                            onClick={() => toggleBranch(node.id)}
                                                            className="shrink-0 text-muted-foreground"
                                                        >
                                                            {isExpanded ? (
                                                                <ChevronDownIcon className="size-3.5" />
                                                            ) : (
                                                                <ChevronRightIcon className="size-3.5" />
                                                            )}
                                                        </Button>
                                                    ) : node.depth > 0 ? (
                                                        <span className="inline-flex size-6 shrink-0 items-center justify-center text-muted-foreground/60">
                                                            <CornerDownRightIcon className="size-3.5" />
                                                        </span>
                                                    ) : (
                                                        <span className="inline-block size-6 shrink-0" aria-hidden="true" />
                                                    )}

                                                    <div className="min-w-0">
                                                        <div className="flex flex-wrap items-center gap-1.5">
                                                            <Link
                                                                href={`/admin/document-types/${node.id}`}
                                                                className={cn(
                                                                    'hover:underline',
                                                                    isRoot ? 'font-semibold text-foreground' : 'font-medium',
                                                                )}
                                                            >
                                                                {node.name}
                                                            </Link>
                                                            {isRoot ? (
                                                                <Badge
                                                                    variant="secondary"
                                                                    className="px-1.5 py-0 text-[10px] font-normal"
                                                                >
                                                                    Utama
                                                                </Badge>
                                                            ) : null}
                                                        </div>
                                                    </div>
                                                </div>
                                            </TableCell>

                                            <TableCell>
                                                <span className="font-mono text-xs text-muted-foreground">
                                                    {node.code}
                                                </span>
                                            </TableCell>

                                            <TableCell>{node.abbreviation || '—'}</TableCell>

                                            <TableCell className="text-right tabular-nums">
                                                {node.children_count > 0 ? (
                                                    <span className="font-medium">{node.children_count}</span>
                                                ) : (
                                                    <span className="text-muted-foreground">—</span>
                                                )}
                                            </TableCell>

                                            <TableCell className="text-right tabular-nums">
                                                {node.documents_count > 0 ? (
                                                    <span className="font-medium">{node.documents_count}</span>
                                                ) : (
                                                    <span className="text-muted-foreground">—</span>
                                                )}
                                            </TableCell>

                                            <TableCell>
                                                <DocumentTypeStatusBadge status={node.status} />
                                            </TableCell>

                                            <TableCell className="pr-3 text-right">
                                                <div className="inline-flex items-center justify-end gap-1">
                                                    <Button
                                                        type="button"
                                                        variant="ghost"
                                                        size="xs"
                                                        aria-label={`Tambah sub-tipe di bawah ${node.name}`}
                                                        onClick={() => openCreateSheet(node)}
                                                    >
                                                        <PlusIcon className="size-3" />
                                                        Sub-tipe
                                                    </Button>

                                                    <DropdownMenu>
                                                        <DropdownMenuTrigger
                                                            render={
                                                                <Button
                                                                    type="button"
                                                                    variant="ghost"
                                                                    size="icon-xs"
                                                                    aria-label={`Menu aksi untuk ${node.name}`}
                                                                />
                                                            }
                                                        >
                                                            <MoreHorizontalIcon className="size-4" />
                                                        </DropdownMenuTrigger>
                                                        <DropdownMenuContent align="end" className="w-44">
                                                            <DropdownMenuItem
                                                                render={
                                                                    <Link href={`/admin/document-types/${node.id}`} />
                                                                }
                                                            >
                                                                <EyeIcon />
                                                                Lihat Detail
                                                            </DropdownMenuItem>
                                                            <DropdownMenuItem onClick={() => openCreateSheet(node)}>
                                                                <PlusIcon />
                                                                Tambah Sub-tipe
                                                            </DropdownMenuItem>
                                                            <DropdownMenuItem onClick={() => openEditSheet(node)}>
                                                                <PencilIcon />
                                                                Ubah
                                                            </DropdownMenuItem>
                                                            <DropdownMenuSeparator />
                                                            <DropdownMenuItem
                                                                variant="destructive"
                                                                onClick={() => setPendingDelete(node)}
                                                            >
                                                                <Trash2Icon />
                                                                Hapus
                                                            </DropdownMenuItem>
                                                        </DropdownMenuContent>
                                                    </DropdownMenu>
                                                </div>
                                            </TableCell>
                                        </TableRow>
                                    );
                                })}
                            </TableBody>
                        </Table>
                    )}
                </div>

                {hasActiveFilter && visibleRows.length > 0 ? (
                    <p className="text-xs text-muted-foreground">
                        Menampilkan <strong className="text-foreground tabular-nums">{directMatchIds.size}</strong> tipe
                        dokumen yang cocok beserta kategori induknya.
                    </p>
                ) : null}
            </div>

            <CreateSheet
                open={sheet.kind !== 'closed'}
                onOpenChange={(open) => {
                    if (!open) closeSheet();
                }}
                title={
                    sheet.kind === 'edit'
                        ? `Ubah ${sheet.node.name}`
                        : sheet.kind === 'create' && sheet.parentName
                          ? 'Tambah Sub-tipe Dokumen'
                          : 'Tambah Tipe Dokumen'
                }
                description={
                    sheet.kind === 'edit'
                        ? 'Perbarui nama, kode, singkatan, induk, atau status publikasi tipe dokumen.'
                        : sheet.kind === 'create' && sheet.parentName
                          ? `Menambahkan sub-tipe baru di bawah "${sheet.parentName}".`
                          : 'Tambahkan kategori utama atau sub-tipe baru ke dalam taksonomi dokumen JDIH.'
                }
                formId="document-type-sheet-form"
                submitLabel={sheet.kind === 'edit' ? 'Simpan Perubahan' : 'Simpan Tipe Dokumen'}
                processing={form.processing}
            >
                <form id="document-type-sheet-form" onSubmit={submitSheet}>
                    <DocumentTypeFormFields
                        idPrefix="sheet"
                        data={form.data}
                        errors={form.errors}
                        parents={sheetParentOptions}
                        onChange={(patch) => form.setData((prev) => ({ ...prev, ...patch }))}
                    />
                </form>
            </CreateSheet>

            <ConfirmDelete
                open={pendingDelete !== null}
                title={deleteBlocked ? 'Tipe dokumen tidak dapat dihapus' : 'Hapus tipe dokumen?'}
                description={
                    pendingDelete ? (
                        deleteBlocked ? (
                            <span className="flex flex-col gap-2">
                                <span>
                                    <strong>{pendingDelete.name}</strong> tidak dapat dihapus karena masih memiliki{' '}
                                    {pendingDelete.children_count > 0 ? (
                                        <strong>{pendingDelete.children_count} sub-tipe</strong>
                                    ) : null}
                                    {pendingDelete.children_count > 0 && pendingDelete.documents_count > 0
                                        ? ' dan '
                                        : null}
                                    {pendingDelete.documents_count > 0 ? (
                                        <strong>{pendingDelete.documents_count} dokumen terkait</strong>
                                    ) : null}
                                    . Pindahkan atau hapus relasi tersebut terlebih dahulu.
                                </span>
                                <Link
                                    href={`/admin/document-types/${pendingDelete.id}`}
                                    className="text-primary underline underline-offset-4"
                                    onClick={() => setPendingDelete(null)}
                                >
                                    Lihat detail &amp; daftar sub-tipe →
                                </Link>
                            </span>
                        ) : (
                            <span>
                                Yakin akan menghapus <strong>{pendingDelete.name}</strong> ({pendingDelete.code})?
                                Tindakan ini tidak dapat dibatalkan.
                            </span>
                        )
                    ) : (
                        ''
                    )
                }
                pending={deleting}
                confirmDisabled={deleteBlocked}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete || deleteBlocked) return;
                    setDeleting(true);
                    router.delete(`/admin/document-types/${pendingDelete.id}`, {
                        preserveScroll: true,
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
