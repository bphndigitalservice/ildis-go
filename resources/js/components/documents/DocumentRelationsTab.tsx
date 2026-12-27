import { router, useForm } from '@inertiajs/react';
import { PencilSimpleIcon, PlusIcon, TrashIcon } from '@phosphor-icons/react';
import { type FormEvent, useMemo, useState } from 'react';

import { ConfirmDelete } from '@/components/ConfirmDelete';
import { PublishedDocumentCombobox } from '@/components/documents/PublishedDocumentCombobox';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Textarea } from '@/components/ui/textarea';
import { formatDateTime } from '@/lib/datetime';

export interface DocumentRelationItem {
    id: number;
    source_document_id: number;
    target_document_id?: number | null;
    relation_type: string;
    relation_label: string;
    direction: string;
    related_document_title: string;
    context_detail: string;
    is_legacy: boolean;
    created_at?: string | null;
}

export interface RelationTypeOption {
    value: string;
    label: string;
    description: string;
    color: string;
}

const COLOR_CLASSES: Record<string, string> = {
    success: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300',
    info: 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-300',
    warning: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300',
    primary: 'border-indigo-500/30 bg-indigo-500/10 text-indigo-700 dark:text-indigo-300',
    danger: 'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300',
    gray: 'border-border bg-muted text-muted-foreground',
};

export function DocumentRelationsTab({
    documentId,
    relationsBaseUrl,
    relations,
    relationTypeOptions,
}: {
    documentId: number;
    relationsBaseUrl: string;
    relations: DocumentRelationItem[];
    relationTypeOptions: RelationTypeOption[];
}) {
    const [filterType, setFilterType] = useState<string>('all');
    const [selectedIds, setSelectedIds] = useState<number[]>([]);
    const [modalOpen, setModalOpen] = useState(false);
    const [editing, setEditing] = useState<DocumentRelationItem | null>(null);
    const [editingTitle, setEditingTitle] = useState('');
    const [pendingDelete, setPendingDelete] = useState<DocumentRelationItem | null>(null);
    const [bulkDeleteOpen, setBulkDeleteOpen] = useState(false);
    const [deleting, setDeleting] = useState(false);

    const form = useForm({
        relation_type: relationTypeOptions[0]?.value ?? 'MENGINGAT',
        target_document_id: 0,
        context_detail: '',
    });

    const relationItems = useMemo(
        () => relationTypeOptions.map((opt) => ({ value: opt.value, label: opt.label })),
        [relationTypeOptions],
    );
    const filterItems = useMemo(() => [{ value: 'all', label: 'Semua Jenis' }, ...relationItems], [relationItems]);

    const colorByType = useMemo(() => {
        const map = new Map<string, string>();
        for (const opt of relationTypeOptions) {
            map.set(opt.value, opt.color);
        }
        return map;
    }, [relationTypeOptions]);

    const filteredRelations = useMemo(() => {
        if (filterType === 'all') return relations;
        return relations.filter((item) => item.relation_type === filterType);
    }, [relations, filterType]);

    const visibleIds = useMemo(() => filteredRelations.map((r) => r.id), [filteredRelations]);
    const validSelectedIds = useMemo(
        () => selectedIds.filter((id) => visibleIds.includes(id)),
        [selectedIds, visibleIds],
    );
    const allSelected = visibleIds.length > 0 && validSelectedIds.length === visibleIds.length;

    const selectedOption = relationTypeOptions.find((opt) => opt.value === form.data.relation_type);

    function openCreateModal() {
        setEditing(null);
        setEditingTitle('');
        form.clearErrors();
        form.setData({
            relation_type: relationTypeOptions[0]?.value ?? 'MENGINGAT',
            target_document_id: 0,
            context_detail: '',
        });
        setModalOpen(true);
    }

    function openEditModal(item: DocumentRelationItem) {
        if (item.direction === 'incoming' || item.is_legacy) return;
        setEditing(item);
        setEditingTitle(item.related_document_title);
        form.clearErrors();
        form.setData({
            relation_type: item.relation_type,
            target_document_id: item.target_document_id ?? 0,
            context_detail: item.context_detail ?? '',
        });
        setModalOpen(true);
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        if (editing) {
            form.put(`${relationsBaseUrl}/${documentId}/relations/${editing.id}`, {
                preserveScroll: true,
                onSuccess: () => setModalOpen(false),
            });
        } else {
            form.post(`${relationsBaseUrl}/${documentId}/relations`, {
                preserveScroll: true,
                onSuccess: () => setModalOpen(false),
            });
        }
    }

    function toggleAll(checked: boolean) {
        setSelectedIds(checked ? visibleIds : []);
    }

    function toggleOne(id: number, checked: boolean) {
        setSelectedIds((prev) => (checked ? [...new Set([...prev, id])] : prev.filter((item) => item !== id)));
    }

    return (
        <Card>
            <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <div>
                    <CardTitle>Relasi Dokumen</CardTitle>
                    <CardDescription>
                        Hubungan hukum antar dokumen (dasar hukum, pendelegasian, evaluasi, uji materi, dan landasan).
                    </CardDescription>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                    <Select value={filterType} items={filterItems} onValueChange={(val) => setFilterType(val ?? 'all')}>
                        <SelectTrigger className="w-44" aria-label="Filter jenis relasi">
                            <SelectValue placeholder="Semua Jenis" />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectItem value="all">Semua Jenis</SelectItem>
                            {relationTypeOptions.map((opt) => (
                                <SelectItem key={opt.value} value={opt.value}>
                                    {opt.label}
                                </SelectItem>
                            ))}
                        </SelectContent>
                    </Select>
                    <Button type="button" size="sm" onClick={openCreateModal}>
                        <PlusIcon data-icon="inline-start" />
                        Tambah Relasi
                    </Button>
                </div>
            </CardHeader>

            <CardContent className="flex flex-col gap-4">
                {validSelectedIds.length > 0 ? (
                    <div className="flex items-center justify-between gap-4 border border-border bg-muted/40 px-3 py-2 text-xs">
                        <span>{validSelectedIds.length} relasi dipilih</span>
                        <Button type="button" variant="destructive" size="sm" onClick={() => setBulkDeleteOpen(true)}>
                            <TrashIcon data-icon="inline-start" />
                            Hapus Terpilih
                        </Button>
                    </div>
                ) : null}

                {filteredRelations.length === 0 ? (
                    <p className="py-8 text-center text-sm text-muted-foreground">
                        {relations.length === 0
                            ? 'Belum ada relasi dokumen.'
                            : 'Tidak ada relasi yang cocok dengan filter.'}
                    </p>
                ) : (
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead className="w-8">
                                    <Checkbox
                                        aria-label="Pilih semua relasi"
                                        checked={allSelected}
                                        onCheckedChange={(checked) => toggleAll(Boolean(checked))}
                                    />
                                </TableHead>
                                <TableHead>Arah</TableHead>
                                <TableHead>Jenis Relasi</TableHead>
                                <TableHead>Dokumen Terkait</TableHead>
                                <TableHead>Detail</TableHead>
                                <TableHead>Dibuat</TableHead>
                                <TableHead className="text-right">Aksi</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {filteredRelations.map((item) => {
                                const color = colorByType.get(item.relation_type);
                                const isIncoming = item.direction === 'incoming';
                                const editDisabled = isIncoming || item.is_legacy;
                                const editTooltip = isIncoming
                                    ? 'Relasi masuk hanya dapat diedit dari dokumen sumber.'
                                    : item.is_legacy
                                      ? 'Relasi lama tidak dapat diedit.'
                                      : 'Edit relasi';

                                return (
                                    <TableRow key={item.id}>
                                        <TableCell>
                                            <Checkbox
                                                aria-label={`Pilih relasi ${item.related_document_title}`}
                                                checked={validSelectedIds.includes(item.id)}
                                                onCheckedChange={(checked) => toggleOne(item.id, Boolean(checked))}
                                            />
                                        </TableCell>
                                        <TableCell>
                                            <Badge variant={isIncoming ? 'secondary' : 'outline'}>
                                                {isIncoming ? 'Masuk' : 'Keluar'}
                                            </Badge>
                                        </TableCell>
                                        <TableCell>
                                            {item.is_legacy ? (
                                                <Badge variant="secondary">{item.relation_label}</Badge>
                                            ) : (
                                                <Badge
                                                    variant="outline"
                                                    className={COLOR_CLASSES[color ?? 'gray'] ?? COLOR_CLASSES.gray}
                                                >
                                                    {item.relation_label}
                                                </Badge>
                                            )}
                                        </TableCell>
                                        <TableCell className="max-w-xs whitespace-normal">
                                            <span
                                                className="line-clamp-2 font-medium"
                                                title={item.related_document_title || undefined}
                                            >
                                                {item.related_document_title || '-'}
                                            </span>
                                        </TableCell>
                                        <TableCell className="max-w-xs whitespace-normal text-muted-foreground">
                                            <span className="line-clamp-2" title={item.context_detail || undefined}>
                                                {item.context_detail || '-'}
                                            </span>
                                        </TableCell>
                                        <TableCell className="text-muted-foreground">
                                            {formatDateTime(item.created_at)}
                                        </TableCell>
                                        <TableCell className="text-right">
                                            <div className="flex items-center justify-end gap-1">
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="icon-sm"
                                                    disabled={editDisabled}
                                                    title={editTooltip}
                                                    aria-label={`${editTooltip}: ${item.related_document_title || item.id}`}
                                                    onClick={() => openEditModal(item)}
                                                >
                                                    <PencilSimpleIcon />
                                                </Button>
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="icon-sm"
                                                    title="Hapus relasi"
                                                    aria-label={`Hapus relasi ${item.related_document_title || item.id}`}
                                                    onClick={() => setPendingDelete(item)}
                                                >
                                                    <TrashIcon className="text-destructive" />
                                                </Button>
                                            </div>
                                        </TableCell>
                                    </TableRow>
                                );
                            })}
                        </TableBody>
                    </Table>
                )}
            </CardContent>

            <Dialog
                open={modalOpen}
                onOpenChange={(open) => {
                    if (!open && form.processing) return;
                    setModalOpen(open);
                }}
            >
                <DialogContent className="sm:max-w-2xl" showCloseButton={!form.processing}>
                    <DialogHeader>
                        <DialogTitle>{editing ? 'Edit Relasi Dokumen' : 'Tambah Relasi Dokumen'}</DialogTitle>
                        <DialogDescription>
                            Pilih jenis relasi dan dokumen terbit yang menjadi tujuan relasi.
                        </DialogDescription>
                    </DialogHeader>

                    <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-4">
                        <FieldGroup>
                            <Field data-invalid={Boolean(form.errors.relation_type) || undefined}>
                                <FieldLabel htmlFor="relation_type">Jenis Relasi (wajib)</FieldLabel>
                                <Select
                                    value={form.data.relation_type}
                                    items={relationItems}
                                    onValueChange={(val) => {
                                        if (val) form.setData('relation_type', val);
                                    }}
                                >
                                    <SelectTrigger
                                        id="relation_type"
                                        className="w-full"
                                        aria-invalid={Boolean(form.errors.relation_type) || undefined}
                                    >
                                        <SelectValue placeholder="Pilih jenis relasi" />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {relationTypeOptions.map((opt) => (
                                            <SelectItem key={opt.value} value={opt.value}>
                                                {opt.label}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                                {selectedOption?.description ? (
                                    <FieldDescription>{selectedOption.description}</FieldDescription>
                                ) : null}
                                <FieldError>{form.errors.relation_type}</FieldError>
                            </Field>

                            <Field data-invalid={Boolean(form.errors.target_document_id) || undefined}>
                                <FieldLabel htmlFor="relation_target_document">Dokumen Tujuan (wajib)</FieldLabel>
                                <PublishedDocumentCombobox
                                    id="relation_target_document"
                                    documentId={documentId}
                                    relationsBaseUrl={relationsBaseUrl}
                                    value={form.data.target_document_id}
                                    initialLabel={editingTitle}
                                    invalid={Boolean(form.errors.target_document_id)}
                                    onSelect={(targetId, title) => {
                                        setEditingTitle(title);
                                        form.setData('target_document_id', targetId);
                                    }}
                                />
                                <FieldError>{form.errors.target_document_id}</FieldError>
                            </Field>

                            <Field data-invalid={Boolean(form.errors.context_detail) || undefined}>
                                <FieldLabel htmlFor="relation_context_detail">Detail / Pasal / Catatan</FieldLabel>
                                <Textarea
                                    id="relation_context_detail"
                                    rows={3}
                                    placeholder="Contoh: Pasal 5 ayat (2) atau keterangan konteks relasi..."
                                    value={form.data.context_detail}
                                    onChange={(e) => form.setData('context_detail', e.target.value)}
                                />
                                <FieldError>{form.errors.context_detail}</FieldError>
                            </Field>
                        </FieldGroup>

                        <DialogFooter>
                            <Button
                                type="button"
                                variant="outline"
                                disabled={form.processing}
                                onClick={() => setModalOpen(false)}
                            >
                                Batal
                            </Button>
                            <Button type="submit" disabled={form.processing}>
                                {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                {editing ? 'Simpan Perubahan' : 'Simpan Relasi'}
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>

            <ConfirmDelete
                open={pendingDelete !== null}
                title="Hapus relasi dokumen?"
                description={
                    pendingDelete
                        ? `Yakin akan menghapus relasi "${pendingDelete.relation_label}" dengan ${pendingDelete.related_document_title || 'dokumen ini'}?`
                        : ''
                }
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete) return;
                    setDeleting(true);
                    router.delete(`${relationsBaseUrl}/${documentId}/relations/${pendingDelete.id}`, {
                        preserveScroll: true,
                        onFinish: () => {
                            setDeleting(false);
                            setPendingDelete(null);
                        },
                    });
                }}
            />

            <ConfirmDelete
                open={bulkDeleteOpen}
                title="Hapus relasi terpilih?"
                description={`Yakin akan menghapus ${validSelectedIds.length} relasi dokumen yang dipilih?`}
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setBulkDeleteOpen(false);
                }}
                onConfirm={() => {
                    setDeleting(true);
                    router.post(
                        `${relationsBaseUrl}/${documentId}/relations/bulk-delete`,
                        { ids: validSelectedIds },
                        {
                            preserveScroll: true,
                            onSuccess: () => setSelectedIds([]),
                            onFinish: () => {
                                setDeleting(false);
                                setBulkDeleteOpen(false);
                            },
                        },
                    );
                }}
            />
        </Card>
    );
}
