import { router, useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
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

export default function LegislationIndex({
    drafts = [],
    requests = [],
}: {
    drafts: Draft[];
    requests: DraftRequest[];
}) {
    const form = useForm({
        title: '',
        year: '',
        summary: '',
        is_published: true,
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/legislation', { onSuccess: () => form.reset() });
    }

    return (
        <AdminLayout title="Pembentukan PUU">
            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <div className="flex flex-col gap-6 lg:col-span-2">
                    <Card>
                        <CardHeader>
                            <CardTitle>Daftar Rancangan PUU</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Judul</TableHead>
                                        <TableHead>Tahun</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead className="text-right">Aksi</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {drafts.map((d) => (
                                        <TableRow key={d.id}>
                                            <TableCell className="max-w-md whitespace-normal font-medium">
                                                {d.title}
                                            </TableCell>
                                            <TableCell>{d.year ?? '-'}</TableCell>
                                            <TableCell>
                                                <Badge variant={d.is_published ? 'default' : 'secondary'}>
                                                    {d.is_published ? 'Publik' : 'Draft'}
                                                </Badge>
                                            </TableCell>
                                            <TableCell className="text-right">
                                                <Button
                                                    type="button"
                                                    variant="destructive"
                                                    size="sm"
                                                    onClick={() => router.delete(`/admin/legislation/${d.id}`)}
                                                >
                                                    Hapus
                                                </Button>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                    {drafts.length === 0 ? (
                                        <TableRow>
                                            <TableCell colSpan={4} className="py-6 text-center text-muted-foreground">
                                                Belum ada rancangan PUU.
                                            </TableCell>
                                        </TableRow>
                                    ) : null}
                                </TableBody>
                            </Table>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Usulan Masyarakat ({requests.length})</CardTitle>
                        </CardHeader>
                        <CardContent>
                            {requests.length === 0 ? (
                                <p className="text-sm text-muted-foreground">Belum ada usulan masyarakat.</p>
                            ) : (
                                <ul className="flex flex-col">
                                    {requests.map((req) => (
                                        <li
                                            key={req.id}
                                            className="flex items-center justify-between gap-4 border-b py-2 last:border-b-0"
                                        >
                                            <span>
                                                <strong>{req.requester_name}</strong> — {req.subject ?? '-'}
                                            </span>
                                            <Badge variant="outline">{req.status}</Badge>
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </CardContent>
                    </Card>
                </div>

                <Card className="h-fit">
                    <CardHeader>
                        <CardTitle>Tambah Rancangan</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <form onSubmit={submit}>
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
                                <Button type="submit" className="w-full" disabled={form.processing}>
                                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                    Simpan
                                </Button>
                            </FieldGroup>
                        </form>
                    </CardContent>
                </Card>
            </div>
        </AdminLayout>
    );
}
