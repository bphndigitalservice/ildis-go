import { Link, router, useForm } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { CreateSheet } from '@/components/CreateSheet';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { Badge } from '@/components/reui/badge';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Frame, FrameHeader, FramePanel, FrameTitle } from '@/components/reui/frame';
import { Button } from '@/components/ui/button';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';

interface Draft {
    id: number;
    title: string;
    year?: string | null;
    is_published: boolean;
}

interface DraftRequest {
    id: number;
    requester_name: string;
    subject?: string | null;
    status: string;
}

export default function LegislationIndex({ drafts, requests }: { drafts: Draft[]; requests: DraftRequest[] }) {
    const form = useForm({
        title: '',
        year: '',
        summary: '',
        is_published: true,
    });
    const [pendingDelete, setPendingDelete] = useState<Draft | null>(null);
    const [deleting, setDeleting] = useState(false);
    const [createOpen, setCreateOpen] = useState(false);
    const loading = useInertiaLoading();

    useEffect(() => {
        if (Object.keys(form.errors).length > 0) setCreateOpen(true);
    }, [form.errors]);

    function submit(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/legislation', {
            onSuccess: () => {
                form.reset();
                setCreateOpen(false);
            },
        });
    }

    const columns = useMemo<ColumnDef<DataGridFeatures, Draft>[]>(
        () => [
            {
                accessorKey: 'title',
                header: ({ column }) => <DataGridColumnHeader title="Judul" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.title}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-48" />, autoSize: true },
            },
            {
                accessorKey: 'year',
                header: ({ column }) => <DataGridColumnHeader title="Tahun" column={column} />,
                cell: ({ row }) => row.original.year ?? '-',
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
        <AdminLayout title="Pembentukan PUU">
            <div className="flex justify-end">
                <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Rancangan
                </Button>
            </div>

            <div className="flex flex-col gap-6">
                <Frame spacing="default">
                    <FramePanel className="min-w-0">
                        <FrameHeader>
                            <FrameTitle>Daftar Rancangan PUU</FrameTitle>
                        </FrameHeader>
                        <RecordsGrid
                            data={drafts}
                            columns={columns}
                            getRowId={(row) => String(row.id)}
                            recordCount={drafts.length}
                            isLoading={loading}
                            emptyMessage={
                                <GridEmpty
                                    title="Belum ada rancangan PUU"
                                    description="Tambah rancangan untuk mulai menyusun PUU."
                                    action={
                                        <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                            Tambah Rancangan
                                        </Button>
                                    }
                                />
                            }
                        />
                    </FramePanel>
                </Frame>

                <Frame spacing="default">
                    <FramePanel>
                        <FrameHeader>
                            <FrameTitle>Usulan Masyarakat</FrameTitle>
                        </FrameHeader>
                        {requests.length === 0 ? (
                            <GridEmpty
                                title="Belum ada usulan"
                                description="Usulan masyarakat akan tampil di sini."
                                action={
                                    <Button
                                        size="sm"
                                        variant="outline"
                                        render={<Link href="/pembentukan-puu" />}
                                        nativeButton={false}
                                    >
                                        Lihat portal
                                    </Button>
                                }
                            />
                        ) : (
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
                        )}
                    </FramePanel>
                </Frame>
            </div>

            <CreateSheet
                open={createOpen}
                onOpenChange={setCreateOpen}
                title="Tambah Rancangan"
                description="Simpan rancangan PUU baru."
                formId="draft-create"
                submitLabel="Simpan"
                processing={form.processing}
            >
                <form id="draft-create" onSubmit={submit}>
                    <FieldGroup>
                        <Field>
                            <FieldLabel htmlFor="draft_title">Judul rancangan</FieldLabel>
                            <Input
                                id="draft_title"
                                type="text"
                                required
                                placeholder="Judul rancangan"
                                value={form.data.title}
                                onChange={(e) => form.setData('title', e.target.value)}
                            />
                        </Field>
                        <Field>
                            <FieldLabel htmlFor="draft_year">Tahun</FieldLabel>
                            <Input
                                id="draft_year"
                                type="text"
                                placeholder="Tahun (misal 2026)"
                                value={form.data.year}
                                onChange={(e) => form.setData('year', e.target.value)}
                            />
                        </Field>
                        <Field>
                            <FieldLabel htmlFor="draft_summary">Ringkasan</FieldLabel>
                            <Textarea
                                id="draft_summary"
                                rows={3}
                                placeholder="Ringkasan"
                                value={form.data.summary}
                                onChange={(e) => form.setData('summary', e.target.value)}
                            />
                        </Field>
                    </FieldGroup>
                </form>
            </CreateSheet>

            <ConfirmDelete
                open={pendingDelete !== null}
                title="Hapus rancangan?"
                description={pendingDelete ? `Yakin akan menghapus ${pendingDelete.title}.` : ''}
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(null);
                }}
                onConfirm={() => {
                    if (!pendingDelete) return;
                    setDeleting(true);
                    router.delete(`/admin/legislation/${pendingDelete.id}`, {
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
