import { router, useForm } from '@inertiajs/react';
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
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';

interface UserRow {
    id: number;
    username: string;
    name: string;
    email?: string | null;
    status: number;
}

interface RoleRow {
    id: number;
    name: string;
}

export default function UsersIndex({ users, roles }: { users: UserRow[]; roles: RoleRow[] }) {
    const form = useForm({
        username: '',
        name: '',
        email: '',
        password: '',
        role_id: 0,
    });
    const loading = useInertiaLoading();
    const [createOpen, setCreateOpen] = useState(false);

    useEffect(() => {
        if (Object.keys(form.errors).length > 0) setCreateOpen(true);
    }, [form.errors]);

    const roleItems = [
        { label: 'Pilih Role (opsional)', value: '0' },
        ...roles.map((role) => ({ label: role.name, value: String(role.id) })),
    ];

    function submit(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/users', {
            onSuccess: () => {
                form.reset();
                setCreateOpen(false);
            },
        });
    }

    const columns = useMemo<ColumnDef<DataGridFeatures, UserRow>[]>(
        () => [
            {
                accessorKey: 'username',
                header: ({ column }) => <DataGridColumnHeader title="Username" column={column} />,
                cell: ({ row }) => <span className="font-mono text-xs">{row.original.username}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-24" /> },
            },
            {
                accessorKey: 'name',
                header: ({ column }) => <DataGridColumnHeader title="Nama" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.name}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-32" />, autoSize: true },
            },
            {
                id: 'status',
                accessorFn: (row) => (row.status === 10 ? 'Aktif' : 'Nonaktif'),
                header: ({ column }) => <DataGridColumnHeader title="Status" column={column} />,
                cell: ({ row }) => (
                    <Badge variant={row.original.status === 10 ? 'success-light' : 'destructive-light'}>
                        {row.original.status === 10 ? 'Aktif' : 'Nonaktif'}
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
                        <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            onClick={() => router.post(`/admin/users/${row.original.id}/toggle-status`)}
                        >
                            {row.original.status === 10 ? 'Nonaktifkan' : 'Aktifkan'}
                        </Button>
                    </div>
                ),
                meta: {
                    headerClassName: 'text-end [&>div]:justify-end',
                    cellClassName: 'text-end',
                    skeleton: <Skeleton className="h-4 w-20" />,
                },
            },
        ],
        [],
    );

    return (
        <AdminLayout title="Pengguna & RBAC">
            <div className="flex justify-end">
                <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Pengguna
                </Button>
            </div>

            <Frame spacing="default">
                <FramePanel className="min-w-0">
                    <FrameHeader>
                        <FrameTitle>Daftar Pengguna</FrameTitle>
                    </FrameHeader>
                    <RecordsGrid
                        data={users}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={users.length}
                        isLoading={loading}
                        emptyMessage={
                            <GridEmpty
                                title="Belum ada pengguna"
                                description="Tambah pengguna untuk mulai mengatur akses."
                                action={
                                    <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                        Tambah Pengguna
                                    </Button>
                                }
                            />
                        }
                    />
                </FramePanel>
            </Frame>

            <CreateSheet
                open={createOpen}
                onOpenChange={setCreateOpen}
                title="Tambah Pengguna"
                description="Buat akun admin baru."
                formId="user-create"
                submitLabel="Buat Pengguna"
                processing={form.processing}
            >
                <form id="user-create" onSubmit={submit}>
                    <FieldGroup>
                        <Field data-invalid={form.errors.username ? true : undefined}>
                            <FieldLabel htmlFor="username">Username</FieldLabel>
                            <Input
                                id="username"
                                type="text"
                                required
                                placeholder="Username"
                                value={form.data.username}
                                onChange={(e) => form.setData('username', e.target.value)}
                                aria-invalid={form.errors.username ? true : undefined}
                            />
                            {form.errors.username ? <FieldError>{form.errors.username}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.name ? true : undefined}>
                            <FieldLabel htmlFor="name">Nama Lengkap</FieldLabel>
                            <Input
                                id="name"
                                type="text"
                                required
                                placeholder="Nama Lengkap"
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                aria-invalid={form.errors.name ? true : undefined}
                            />
                            {form.errors.name ? <FieldError>{form.errors.name}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.email ? true : undefined}>
                            <FieldLabel htmlFor="email">Email</FieldLabel>
                            <Input
                                id="email"
                                type="email"
                                placeholder="Email (opsional)"
                                value={form.data.email}
                                onChange={(e) => form.setData('email', e.target.value)}
                                aria-invalid={form.errors.email ? true : undefined}
                            />
                            {form.errors.email ? <FieldError>{form.errors.email}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.password ? true : undefined}>
                            <FieldLabel htmlFor="password">Password</FieldLabel>
                            <Input
                                id="password"
                                type="password"
                                required
                                minLength={8}
                                placeholder="Password (min. 8 karakter)"
                                value={form.data.password}
                                onChange={(e) => form.setData('password', e.target.value)}
                                aria-invalid={form.errors.password ? true : undefined}
                            />
                            {form.errors.password ? <FieldError>{form.errors.password}</FieldError> : null}
                        </Field>
                        <Field>
                            <FieldLabel htmlFor="role_id">Role</FieldLabel>
                            <Select
                                items={roleItems}
                                value={String(form.data.role_id)}
                                onValueChange={(value) => form.setData('role_id', Number(value ?? 0))}
                            >
                                <SelectTrigger id="role_id" className="w-full">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectGroup>
                                        {roleItems.map((item) => (
                                            <SelectItem key={item.value} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectGroup>
                                </SelectContent>
                            </Select>
                        </Field>
                    </FieldGroup>
                </form>
            </CreateSheet>
        </AdminLayout>
    );
}
