import { router, useForm } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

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
import { Skeleton } from '@/components/ui/skeleton';

interface LegalFieldRow {
    id: number;
    name: string;
    status?: string | null;
}

export default function LegalFields({ legal_fields }: { legal_fields: LegalFieldRow[] }) {
    const form = useForm({ name: '' });
    const [pendingDelete, setPendingDelete] = useState<LegalFieldRow | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [createOpen, setCreateOpen] = useState(false);
    const loading = useInertiaLoading();

    useEffect(() => {
        if (Object.keys(form.errors).length > 0) setCreateOpen(true);
    }, [form.errors]);

    function submitCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/reference/legal-fields', {
            onSuccess: () => {
                form.reset();
                setCreateOpen(false);
            },
        });
    }

    const columns = useMemo<ColumnDef<DataGridFeatures, LegalFieldRow>[]>(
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
                    <div className="flex justify-end">
                        <Button type="button" variant="ghost" size="sm" onClick={() => setPendingDelete(row.original)}>
                            Hapus
                        </Button>
                    </div>
                ),
                meta: {
                    headerClassName: 'text-end [&>div]:justify-end',
                    cellClassName: 'text-end',
                    skeleton: <Skeleton className="h-4 w-16" />,
                },
            },
        ],
        [],
    );

    return (
        <AdminLayout
            title="Bidang"
            description="Kelola daftar bidang hukum untuk pengelompokan dokumen."
            actions={
                <Button type="button" onClick={() => setCreateOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Data
                </Button>
            }
        >
            <Card>
                <CardHeader>
                    <CardTitle>Bidang Hukum</CardTitle>
                </CardHeader>
                <CardContent className="min-w-0">
                    <RecordsGrid
                        data={legal_fields}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={legal_fields.length}
                        isLoading={loading}
                        emptyMessage={
                            <GridEmpty
                                title="Belum ada bidang hukum"
                                description="Tambah bidang hukum untuk mulai mengelola master."
                                action={
                                    <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                        Tambah Data
                                    </Button>
                                }
                            />
                        }
                    />
                </CardContent>
            </Card>

            <CreateSheet
                open={createOpen}
                onOpenChange={setCreateOpen}
                title="Tambah Data"
                description="Isi master bidang hukum baru."
                formId="legal-field-create"
                submitLabel="Simpan"
                processing={form.processing}
            >
                <form id="legal-field-create" onSubmit={submitCreate}>
                    <FieldGroup>
                        <Field data-invalid={form.errors.name ? true : undefined}>
                            <FieldLabel htmlFor="legal_field_name">Nama</FieldLabel>
                            <Input
                                id="legal_field_name"
                                type="text"
                                required
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                aria-invalid={form.errors.name ? true : undefined}
                            />
                            {form.errors.name ? <FieldError>{form.errors.name}</FieldError> : null}
                        </Field>
                    </FieldGroup>
                </form>
            </CreateSheet>

            <ConfirmDelete
                open={pendingDelete !== null}
                title="Hapus bidang hukum?"
                description={pendingDelete ? `Yakin akan menghapus ${pendingDelete.name}.` : ''}
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete) return;
                    setDeleting(true);
                    router.delete(`/admin/reference/legal-fields/${pendingDelete.id}`, {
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
