import { router, useForm } from '@inertiajs/react';
import { AdminLayout } from '../../../components/AdminLayout';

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

    function submit(e: React.FormEvent) {
        e.preventDefault();
        form.post('/admin/users', { onSuccess: () => form.reset() });
    }

    return (
        <AdminLayout title="Pengguna & RBAC">
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <div className="lg:col-span-2 bg-white rounded-lg border border-slate-200 p-6">
                    <h2 className="text-base font-semibold text-slate-900 mb-4">Daftar Pengguna</h2>
                    <table className="w-full text-sm text-left">
                        <thead className="border-b border-slate-200 text-slate-600">
                            <tr>
                                <th className="py-2">Username</th>
                                <th className="py-2">Nama</th>
                                <th className="py-2">Status</th>
                                <th className="py-2 text-right">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {users.map((u) => (
                                <tr key={u.id}>
                                    <td className="py-2.5 font-mono text-xs">{u.username}</td>
                                    <td className="py-2.5 font-medium text-slate-900">{u.name}</td>
                                    <td className="py-2.5">
                                        {u.status === 10 ? (
                                            <span className="text-emerald-700 text-xs font-medium">Aktif</span>
                                        ) : (
                                            <span className="text-rose-700 text-xs font-medium">Nonaktif</span>
                                        )}
                                    </td>
                                    <td className="py-2.5 text-right">
                                        <button
                                            type="button"
                                            onClick={() => router.post(`/admin/users/${u.id}/toggle-status`)}
                                            className="text-xs text-blue-600 hover:underline cursor-pointer"
                                        >
                                            {u.status === 10 ? 'Nonaktifkan' : 'Aktifkan'}
                                        </button>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>

                <form onSubmit={submit} className="bg-white rounded-lg border border-slate-200 p-6 space-y-3 h-fit">
                    <h2 className="text-base font-semibold text-slate-900">Tambah Pengguna</h2>
                    <input
                        type="text"
                        required
                        placeholder="Username"
                        value={form.data.username}
                        onChange={(e) => form.setData('username', e.target.value)}
                        className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
                    />
                    {form.errors.username && <p className="text-xs text-rose-600">{form.errors.username}</p>}
                    <input
                        type="text"
                        required
                        placeholder="Nama Lengkap"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
                    />
                    {form.errors.name && <p className="text-xs text-rose-600">{form.errors.name}</p>}
                    <input
                        type="email"
                        placeholder="Email (opsional)"
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                        className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
                    />
                    {form.errors.email && <p className="text-xs text-rose-600">{form.errors.email}</p>}
                    <input
                        type="password"
                        required
                        minLength={8}
                        placeholder="Password (min. 8 karakter)"
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                        className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
                    />
                    {form.errors.password && <p className="text-xs text-rose-600">{form.errors.password}</p>}
                    <select
                        value={form.data.role_id}
                        onChange={(e) => form.setData('role_id', Number(e.target.value))}
                        className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm"
                    >
                        <option value={0}>Pilih Role (opsional)</option>
                        {roles.map((r) => (
                            <option key={r.id} value={r.id}>
                                {r.name}
                            </option>
                        ))}
                    </select>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="w-full px-4 py-2 rounded-md bg-slate-900 text-white text-sm font-medium cursor-pointer"
                    >
                        Buat Pengguna
                    </button>
                </form>
            </div>
        </AdminLayout>
    );
}
