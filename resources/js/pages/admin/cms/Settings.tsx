import { Link, router, useForm } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { CreateSheet } from '@/components/CreateSheet';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { Badge } from '@/components/reui/badge';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Frame, FrameHeader, FramePanel, FrameTitle } from '@/components/reui/frame';
import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Skeleton } from '@/components/ui/skeleton';

interface SettingRow {
    id: number;
    key: string;
    value?: string | null;
}

interface FeedbackRow {
    id: number;
    sender_name: string;
    comment: string;
    status: string;
}

export default function SettingsIndex({ settings, feedback }: { settings: SettingRow[]; feedback: FeedbackRow[] }) {
    const form = useForm({ key: '', value: '' });
    const [createOpen, setCreateOpen] = useState(false);
    const loading = useInertiaLoading();

    useEffect(() => {
        if (Object.keys(form.errors).length > 0) setCreateOpen(true);
    }, [form.errors]);

    function submitSetting(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/cms/settings', {
            onSuccess: () => {
                form.reset();
                setCreateOpen(false);
            },
        });
    }

    const settingColumns = useMemo<ColumnDef<DataGridFeatures, SettingRow>[]>(
        () => [
            {
                accessorKey: 'key',
                header: ({ column }) => <DataGridColumnHeader title="Key" column={column} />,
                cell: ({ row }) => <span className="font-mono text-xs">{row.original.key}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-28" /> },
            },
            {
                accessorKey: 'value',
                header: ({ column }) => <DataGridColumnHeader title="Value" column={column} />,
                cell: ({ row }) => row.original.value ?? '-',
                meta: { skeleton: <Skeleton className="h-4 w-40" />, autoSize: true },
            },
        ],
        [],
    );

    const feedbackColumns = useMemo<ColumnDef<DataGridFeatures, FeedbackRow>[]>(
        () => [
            {
                accessorKey: 'sender_name',
                header: ({ column }) => <DataGridColumnHeader title="Pengirim" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.sender_name}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-28" /> },
            },
            {
                accessorKey: 'comment',
                header: ({ column }) => <DataGridColumnHeader title="Komentar" column={column} />,
                meta: { skeleton: <Skeleton className="h-4 w-48" />, autoSize: true },
            },
            {
                accessorKey: 'status',
                header: ({ column }) => <DataGridColumnHeader title="Status" column={column} />,
                cell: ({ row }) => (
                    <Badge variant={row.original.status === 'approved' ? 'success-light' : 'outline'}>
                        {row.original.status === 'approved' ? 'Disetujui' : row.original.status}
                    </Badge>
                ),
                meta: { skeleton: <Skeleton className="h-4 w-16" /> },
            },
            {
                id: 'actions',
                header: 'Aksi',
                enableSorting: false,
                enableCellSelection: false,
                cell: ({ row }) =>
                    row.original.status !== 'approved' ? (
                        <div className="flex justify-end">
                            <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                onClick={() => router.post(`/admin/cms/feedback/${row.original.id}/approve`)}
                            >
                                Setujui
                            </Button>
                        </div>
                    ) : (
                        '-'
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
        <AdminLayout title="Metadata situs">
            <div className="flex justify-end">
                <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Simpan Metadata
                </Button>
            </div>

            <div className="flex flex-col gap-6">
                <Frame spacing="default">
                    <FramePanel className="min-w-0">
                        <FrameHeader>
                            <FrameTitle>Pengaturan Situs</FrameTitle>
                        </FrameHeader>
                        <RecordsGrid
                            data={settings}
                            columns={settingColumns}
                            getRowId={(row) => String(row.id)}
                            recordCount={settings.length}
                            isLoading={loading}
                            emptyMessage={
                                <GridEmpty
                                    title="Belum ada metadata"
                                    description="Simpan key dan value untuk mengatur situs."
                                    action={
                                        <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                            Simpan Metadata
                                        </Button>
                                    }
                                />
                            }
                        />
                    </FramePanel>
                </Frame>

                <Frame spacing="default">
                    <FramePanel className="min-w-0">
                        <FrameHeader>
                            <FrameTitle>Moderasi Masukan</FrameTitle>
                        </FrameHeader>
                        <RecordsGrid
                            data={feedback}
                            columns={feedbackColumns}
                            getRowId={(row) => String(row.id)}
                            recordCount={feedback.length}
                            isLoading={loading}
                            emptyMessage={
                                <GridEmpty
                                    title="Belum ada masukan"
                                    description="Masukan masyarakat akan tampil di sini."
                                    action={
                                        <Button
                                            size="sm"
                                            variant="outline"
                                            render={<Link href="/masukan-masyarakat" />}
                                            nativeButton={false}
                                        >
                                            Lihat formulir
                                        </Button>
                                    }
                                />
                            }
                        />
                    </FramePanel>
                </Frame>
            </div>

            <CreateSheet
                open={createOpen}
                onOpenChange={setCreateOpen}
                title="Simpan Metadata"
                description="Tambah atau perbarui pengaturan situs."
                formId="setting-create"
                submitLabel="Simpan"
                processing={form.processing}
            >
                <form id="setting-create" onSubmit={submitSetting}>
                    <FieldGroup>
                        <Field data-invalid={form.errors.key ? true : undefined}>
                            <FieldLabel htmlFor="setting_key">Key</FieldLabel>
                            <Input
                                id="setting_key"
                                type="text"
                                required
                                value={form.data.key}
                                onChange={(e) => form.setData('key', e.target.value)}
                                aria-invalid={form.errors.key ? true : undefined}
                            />
                            {form.errors.key ? <FieldError>{form.errors.key}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.value ? true : undefined}>
                            <FieldLabel htmlFor="setting_value">Value</FieldLabel>
                            <Input
                                id="setting_value"
                                type="text"
                                value={form.data.value}
                                onChange={(e) => form.setData('value', e.target.value)}
                                aria-invalid={form.errors.value ? true : undefined}
                            />
                            {form.errors.value ? <FieldError>{form.errors.value}</FieldError> : null}
                        </Field>
                    </FieldGroup>
                </form>
            </CreateSheet>
        </AdminLayout>
    );
}
