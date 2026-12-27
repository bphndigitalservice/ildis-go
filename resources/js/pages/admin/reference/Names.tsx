import { router, useForm } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useCallback, useMemo, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { CreateSheet } from '@/components/CreateSheet';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';

interface NamedItem {
    id: number;
    name: string;
    status?: string | null;
}

const resources = {
    languages: { title: 'Bahasa', noun: 'bahasa', listTitle: 'Daftar Bahasa' },
    publishers: { title: 'Penerbit', noun: 'penerbit', listTitle: 'Daftar Penerbit' },
    initiators: { title: 'Pemrakarsa', noun: 'pemrakarsa', listTitle: 'Daftar Pemrakarsa' },
    'legal-fields': { title: 'Bidang', noun: 'bidang hukum', listTitle: 'Bidang Hukum' },
} as const;

const statusItems = [
    { label: '--Silahkan Pilih--', value: '' },
    { label: 'Publish', value: 'Publish' },
    { label: 'Tidak Publish', value: 'Tidak Publish' },
];

function normalizeStatus(status?: string | null): string {
    const normalized = (status ?? '').trim().toLowerCase();
    if (normalized === 'publish') return 'Publish';
    if (normalized === 'tidak publish') return 'Tidak Publish';
    return '';
}

export default function Names({ resource, items }: { resource: keyof typeof resources; items: NamedItem[] }) {
    const { title, noun, listTitle } = resources[resource];
    const basePath = `/admin/reference/${resource}`;
    const form = useForm({ name: '', status: 'Publish' });
    const [pendingDelete, setPendingDelete] = useState<NamedItem | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [sheetOpen, setSheetOpen] = useState(false);
    const [editing, setEditing] = useState<NamedItem | null>(null);
    const loading = useInertiaLoading();

    const { setData, clearErrors } = form;

    const openCreate = useCallback(() => {
        setEditing(null);
        setData({ name: '', status: 'Publish' });
        clearErrors();
        setSheetOpen(true);
    }, [setData, clearErrors]);

    const openEdit = useCallback(
        (item: NamedItem) => {
            setEditing(item);
            setData({ name: item.name, status: normalizeStatus(item.status) });
            clearErrors();
            setSheetOpen(true);
        },
        [setData, clearErrors],
    );

    function submit(e: FormEvent) {
        e.preventDefault();
        const options = {
            onSuccess: () => {
                form.reset();
                setSheetOpen(false);
                setEditing(null);
            },
        };
        if (editing) {
            form.put(`${basePath}/${editing.id}`, options);
            return;
        }
        form.post(basePath, options);
    }

    const columns = useMemo<ColumnDef<DataGridFeatures, NamedItem>[]>(
        () => [
            {
                accessorKey: 'name',
                header: ({ column }) => <DataGridColumnHeader title="Nama" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.name}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-40" />, autoSize: true },
            },
            {
                accessorKey: 'status',
                header: ({ column }) => <DataGridColumnHeader title="Status" column={column} />,
                size: 150,
                cell: ({ row }) =>
                    row.original.status ? (
                        <Badge variant={row.original.status === 'Publish' ? 'default' : 'outline'}>
                            {row.original.status}
                        </Badge>
                    ) : (
                        '-'
                    ),
                meta: { skeleton: <Skeleton className="h-4 w-20" /> },
            },
            {
                id: 'actions',
                header: 'Aksi',
                size: 140,
                enableSorting: false,
                enableCellSelection: false,
                cell: ({ row }) => (
                    <div className="flex justify-end gap-1">
                        <Button type="button" variant="ghost" size="sm" onClick={() => openEdit(row.original)}>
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
        [openEdit],
    );

    return (
        <AdminLayout
            title={title}
            description={`Kelola daftar ${noun} yang dipakai dokumen.`}
            actions={
                <Button type="button" onClick={openCreate}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Data
                </Button>
            }
        >
            <Card>
                <CardHeader>
                    <CardTitle>{listTitle}</CardTitle>
                </CardHeader>
                <CardContent className="min-w-0">
                    <RecordsGrid
                        data={items}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={items.length}
                        isLoading={loading}
                        emptyMessage={
                            <GridEmpty
                                title={`Belum ada ${noun}`}
                                description={`Tambah ${noun} untuk mulai mengelola master.`}
                                action={
                                    <Button type="button" size="sm" onClick={openCreate}>
                                        Tambah Data
                                    </Button>
                                }
                            />
                        }
                    />
                </CardContent>
            </Card>

            <CreateSheet
                open={sheetOpen}
                onOpenChange={(open) => {
                    setSheetOpen(open);
                    if (!open) {
                        setEditing(null);
                        clearErrors();
                    }
                }}
                title={editing ? 'Ubah Data' : 'Tambah Data'}
                description={editing ? `Ubah master ${noun}.` : `Isi master ${noun} baru.`}
                formId="reference-form"
                submitLabel={editing ? 'Ubah' : 'Simpan'}
                processing={form.processing}
            >
                <form id="reference-form" onSubmit={submit}>
                    <FieldGroup>
                        <Field data-invalid={form.errors.name ? true : undefined}>
                            <FieldLabel htmlFor="reference_name">Nama</FieldLabel>
                            <Input
                                id="reference_name"
                                type="text"
                                required
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                aria-invalid={form.errors.name ? true : undefined}
                            />
                            {form.errors.name ? <FieldError>{form.errors.name}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.status ? true : undefined}>
                            <FieldLabel htmlFor="reference_status">Status</FieldLabel>
                            <Select
                                items={statusItems}
                                value={form.data.status}
                                onValueChange={(value) => form.setData('status', value ?? '')}
                            >
                                <SelectTrigger id="reference_status" className="w-full">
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
                title={`Hapus ${noun}?`}
                description={pendingDelete ? `Yakin akan menghapus ${pendingDelete.name}.` : ''}
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete) return;
                    setDeleting(true);
                    router.delete(`${basePath}/${pendingDelete.id}`, {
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
