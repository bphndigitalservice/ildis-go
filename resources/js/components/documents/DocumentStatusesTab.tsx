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
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Textarea } from '@/components/ui/textarea';

export interface DocumentStatusItem {
    id: number;
    document_id: number;
    target_document_id?: number | null;
    regulation_status: string;
    target_title: string;
    note: string;
    created_at?: string | null;
}

export interface ChangeTypeOption {
    value: string;
    label: string;
    color: string;
}

const CHANGE_COLOR_CLASSES: Record<string, string> = {
    danger: 'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300',
    warning: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300',
    success: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300',
    info: 'border-sky-500/30 bg-sky-500/10 text-sky-700 dark:text-sky-300',
    primary: 'border-indigo-500/30 bg-indigo-500/10 text-indigo-700 dark:text-indigo-300',
    gray: 'border-border bg-muted text-muted-foreground',
    secondary: 'border-orange-500/30 bg-orange-500/10 text-orange-700 dark:text-orange-300',
    dark: 'border-zinc-500/40 bg-zinc-500/15 text-zinc-800 dark:text-zinc-200',
};

export function DocumentStatusesTab({
    documentId,
    relationsBaseUrl,
    statuses,
    changeTypeOptions,
}: {
    documentId: number;
    relationsBaseUrl: string;
    statuses: DocumentStatusItem[];
    changeTypeOptions: ChangeTypeOption[];
}) {
    const [selectedIds, setSelectedIds] = useState<number[]>([]);
    const [modalOpen, setModalOpen] = useState(false);
    const [editing, setEditing] = useState<DocumentStatusItem | null>(null);
    const [editingTitle, setEditingTitle] = useState('');
    const [pendingDelete, setPendingDelete] = useState<DocumentStatusItem | null>(null);
    const [bulkDeleteOpen, setBulkDeleteOpen] = useState(false);
    const [deleting, setDeleting] = useState(false);

    const form = useForm({
        regulation_status: changeTypeOptions[0]?.value ?? 'Mencabut',
        target_document_id: 0,
        note: '',
    });

    const changeTypeItems = useMemo(
        () => changeTypeOptions.map((opt) => ({ value: opt.value, label: opt.label })),
        [changeTypeOptions],
    );

    const colorByStatus = useMemo(() => {
        const map = new Map<string, string>();
        for (const opt of changeTypeOptions) {
            map.set(opt.value.toLowerCase(), opt.color);
            map.set(opt.label.toLowerCase(), opt.color);
        }
        return map;
    }, [changeTypeOptions]);

    function resolveCanonicalStatus(raw: string): string {
        const trimmed = raw.trim();
        if (!trimmed) return changeTypeOptions[0]?.value ?? 'Mencabut';
        const lower = trimmed.toLowerCase();
        const direct = changeTypeOptions.find(
            (opt) => opt.value.toLowerCase() === lower || opt.label.toLowerCase() === lower,
        );
        if (direct) return direct.value;

        const aliasMap: Record<string, string> = {
            dicabut: 'Dicabut Dengan',
            ditetapkan: 'Ditetapkan Dengan',
            diubah: 'Diubah Dengan',
        };
        const aliased = aliasMap[lower];
        if (aliased) {
            const matched = changeTypeOptions.find((opt) => opt.value.toLowerCase() === aliased.toLowerCase());
            if (matched) return matched.value;
        }
        return trimmed;
    }

    const visibleIds = useMemo(() => statuses.map((s) => s.id), [statuses]);
    const validSelectedIds = useMemo(
        () => selectedIds.filter((id) => visibleIds.includes(id)),
        [selectedIds, visibleIds],
    );
    const allSelected = visibleIds.length > 0 && validSelectedIds.length === visibleIds.length;

    function openCreateModal() {
        setEditing(null);
        setEditingTitle('');
        form.clearErrors();
        form.setData({
            regulation_status: changeTypeOptions[0]?.value ?? 'Mencabut',
            target_document_id: 0,
            note: '',
        });
        setModalOpen(true);
    }

    function openEditModal(item: DocumentStatusItem) {
        setEditing(item);
        setEditingTitle(item.target_title);
        form.clearErrors();
        form.setData({
            regulation_status: resolveCanonicalStatus(item.regulation_status),
            target_document_id: item.target_document_id ?? 0,
            note: item.note ?? '',
        });
        setModalOpen(true);
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        if (editing) {
            form.put(`${relationsBaseUrl}/${documentId}/statuses/${editing.id}`, {
                preserveScroll: true,
                onSuccess: () => setModalOpen(false),
            });
        } else {
            form.post(`${relationsBaseUrl}/${documentId}/statuses`, {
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
                    <CardTitle>Relasi Perubahan</CardTitle>
                    <CardDescription>
                        Riwayat status peraturan (mencabut, dicabut dengan, mengubah, diubah dengan, menetapkan).
                    </CardDescription>
                </div>
                <Button type="button" size="sm" onClick={openCreateModal}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Relasi Perubahan
                </Button>
            </CardHeader>

            <CardContent className="flex flex-col gap-4">
                {validSelectedIds.length > 0 ? (
                    <div className="flex items-center justify-between gap-4 border border-border bg-muted/40 px-3 py-2 text-xs">
                        <span>{validSelectedIds.length} relasi perubahan dipilih</span>
                        <Button type="button" variant="destructive" size="sm" onClick={() => setBulkDeleteOpen(true)}>
                            <TrashIcon data-icon="inline-start" />
                            Hapus Terpilih
                        </Button>
                    </div>
                ) : null}

                {statuses.length === 0 ? (
                    <p className="py-8 text-center text-sm text-muted-foreground">Belum ada relasi perubahan.</p>
                ) : (
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead className="w-8">
                                    <Checkbox
                                        aria-label="Pilih semua relasi perubahan"
                                        checked={allSelected}
                                        onCheckedChange={(checked) => toggleAll(Boolean(checked))}
                                    />
                                </TableHead>
                                <TableHead>Jenis Perubahan</TableHead>
                                <TableHead>Dokumen Terkait</TableHead>
                                <TableHead>Catatan</TableHead>
                                <TableHead className="text-right">Aksi</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {statuses.map((item) => {
                                const canonicalStatus = resolveCanonicalStatus(item.regulation_status);
                                const color = colorByStatus.get(canonicalStatus.toLowerCase());
                                return (
                                    <TableRow key={item.id}>
                                        <TableCell>
                                            <Checkbox
                                                aria-label={`Pilih relasi perubahan ${item.target_title}`}
                                                checked={validSelectedIds.includes(item.id)}
                                                onCheckedChange={(checked) => toggleOne(item.id, Boolean(checked))}
                                            />
                                        </TableCell>
                                        <TableCell>
                                            <Badge
                                                variant="outline"
                                                className={
                                                    CHANGE_COLOR_CLASSES[color ?? 'gray'] ?? CHANGE_COLOR_CLASSES.gray
                                                }
                                            >
                                                {item.regulation_status || '-'}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="max-w-md whitespace-normal">
                                            <span
                                                className="line-clamp-2 font-medium"
                                                title={item.target_title || undefined}
                                            >
                                                {item.target_title || '-'}
                                            </span>
                                        </TableCell>
                                        <TableCell className="max-w-xs whitespace-normal text-muted-foreground">
                                            <span className="line-clamp-2" title={item.note || undefined}>
                                                {item.note || '-'}
                                            </span>
                                        </TableCell>
                                        <TableCell className="text-right">
                                            <div className="flex items-center justify-end gap-1">
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="icon-sm"
                                                    title="Edit relasi perubahan"
                                                    aria-label={`Edit relasi perubahan ${item.target_title || item.id}`}
                                                    onClick={() => openEditModal(item)}
                                                >
                                                    <PencilSimpleIcon />
                                                </Button>
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="icon-sm"
                                                    title="Hapus relasi perubahan"
                                                    aria-label={`Hapus relasi perubahan ${item.target_title || item.id}`}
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
                        <DialogTitle>{editing ? 'Edit Relasi Perubahan' : 'Tambah Relasi Perubahan'}</DialogTitle>
                        <DialogDescription>
                            Pilih jenis perubahan dan dokumen terbit terkait. Relasi kebalikan disinkronkan otomatis.
                        </DialogDescription>
                    </DialogHeader>

                    <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-4">
                        <FieldGroup>
                            <Field data-invalid={Boolean(form.errors.regulation_status) || undefined}>
                                <FieldLabel htmlFor="regulation_status">Jenis Perubahan (wajib)</FieldLabel>
                                <Select
                                    value={form.data.regulation_status}
                                    items={changeTypeItems}
                                    onValueChange={(val) => {
                                        if (val) form.setData('regulation_status', val);
                                    }}
                                >
                                    <SelectTrigger
                                        id="regulation_status"
                                        className="w-full"
                                        aria-invalid={Boolean(form.errors.regulation_status) || undefined}
                                    >
                                        <SelectValue placeholder="Pilih jenis perubahan" />
                                    </SelectTrigger>
                                    <SelectContent>
                                        {changeTypeOptions.map((opt) => (
                                            <SelectItem key={opt.value} value={opt.value}>
                                                {opt.label}
                                            </SelectItem>
                                        ))}
                                    </SelectContent>
                                </Select>
                                <FieldError>{form.errors.regulation_status}</FieldError>
                            </Field>

                            <Field data-invalid={Boolean(form.errors.target_document_id) || undefined}>
                                <FieldLabel htmlFor="status_target_document">Dokumen Tujuan (wajib)</FieldLabel>
                                <PublishedDocumentCombobox
                                    id="status_target_document"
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

                            <Field data-invalid={Boolean(form.errors.note) || undefined}>
                                <FieldLabel htmlFor="status_note">Catatan</FieldLabel>
                                <Textarea
                                    id="status_note"
                                    rows={3}
                                    placeholder="Pasal atau keterangan perubahan..."
                                    value={form.data.note}
                                    onChange={(e) => form.setData('note', e.target.value)}
                                />
                                <FieldError>{form.errors.note}</FieldError>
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
                                {editing ? 'Simpan Perubahan' : 'Simpan Relasi Perubahan'}
                            </Button>
                        </DialogFooter>
                    </form>
                </DialogContent>
            </Dialog>

            <ConfirmDelete
                open={pendingDelete !== null}
                title="Hapus relasi perubahan?"
                description={
                    pendingDelete
                        ? `Yakin akan menghapus relasi "${pendingDelete.regulation_status}" dengan ${pendingDelete.target_title || 'dokumen ini'}?`
                        : ''
                }
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete) return;
                    setDeleting(true);
                    router.delete(`${relationsBaseUrl}/${documentId}/statuses/${pendingDelete.id}`, {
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
                title="Hapus relasi perubahan terpilih?"
                description={`Yakin akan menghapus ${validSelectedIds.length} relasi perubahan yang dipilih?`}
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setBulkDeleteOpen(false);
                }}
                onConfirm={() => {
                    setDeleting(true);
                    router.post(
                        `${relationsBaseUrl}/${documentId}/statuses/bulk-delete`,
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
