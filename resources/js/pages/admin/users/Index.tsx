import { router, useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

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

export default function UsersIndex({ users = [], roles = [] }: { users: UserRow[]; roles: RoleRow[] }) {
    const form = useForm({
        username: '',
        name: '',
        email: '',
        password: '',
        role_id: 0,
    });

    const roleItems = [
        { label: 'Pilih Role (opsional)', value: '0' },
        ...roles.map((role) => ({ label: role.name, value: String(role.id) })),
    ];

    function submit(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/users', { onSuccess: () => form.reset() });
    }

    return (
        <AdminLayout title="Pengguna & RBAC">
            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <Card className="lg:col-span-2">
                    <CardHeader>
                        <CardTitle>Daftar Pengguna</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Username</TableHead>
                                    <TableHead>Nama</TableHead>
                                    <TableHead>Status</TableHead>
                                    <TableHead className="text-right">Aksi</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {users.map((u) => (
                                    <TableRow key={u.id}>
                                        <TableCell className="font-mono text-xs">{u.username}</TableCell>
                                        <TableCell className="font-medium">{u.name}</TableCell>
                                        <TableCell>
                                            <Badge variant={u.status === 10 ? 'default' : 'destructive'}>
                                                {u.status === 10 ? 'Aktif' : 'Nonaktif'}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="text-right">
                                            <Button
                                                type="button"
                                                variant="outline"
                                                size="sm"
                                                onClick={() => router.post(`/admin/users/${u.id}/toggle-status`)}
                                            >
                                                {u.status === 10 ? 'Nonaktifkan' : 'Aktifkan'}
                                            </Button>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>

                <Card className="h-fit">
                    <CardHeader>
                        <CardTitle>Tambah Pengguna</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <form onSubmit={submit}>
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
                                <Button type="submit" className="w-full" disabled={form.processing}>
                                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                    Buat Pengguna
                                </Button>
                            </FieldGroup>
                        </form>
                    </CardContent>
                </Card>
            </div>
        </AdminLayout>
    );
}
