import { Link, router, useForm } from '@inertiajs/react';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { CreateSheet } from '@/components/CreateSheet';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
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

const perPageItems = [
    { label: '10', value: '10' },
    { label: '20', value: '20' },
    { label: '50', value: '50' },
    { label: '100', value: '100' },
];

function useInertiaLoading() {
    const [loading, setLoading] = useState(false);

    useEffect(() => {
        const stopStart = router.on('start', () => setLoading(true));
        const stopFinish = router.on('finish', () => setLoading(false));
        return () => {
            stopStart();
            stopFinish();
        };
    }, []);

    return loading;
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
    const [page, setPage] = useState(1);
    const [pageSize, setPageSize] = useState(20);
    const loading = useInertiaLoading();
    const lastPage = Math.max(1, Math.ceil(drafts.length / pageSize));
    const currentPage = Math.min(page, lastPage);
    const from = drafts.length === 0 ? 0 : (currentPage - 1) * pageSize + 1;
    const to = Math.min(currentPage * pageSize, drafts.length);
    const rows = drafts.slice((currentPage - 1) * pageSize, currentPage * pageSize);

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

    return (
        <AdminLayout
            title="Pembentukan PUU"
            description="Kelola rancangan peraturan dan usulan dari masyarakat."
            actions={
                <Button type="button" onClick={() => setCreateOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Rancangan
                </Button>
            }
        >
            <div className="flex flex-col gap-6">
                <Card>
                    <CardHeader>
                        <CardTitle>Daftar Rancangan PUU</CardTitle>
                        <CardDescription>
                            Menampilkan {from}–{to} dari {drafts.length} rancangan.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="min-w-0">
                        {loading ? (
                            <p className="sr-only" role="status">
                                Memuat rancangan...
                            </p>
                        ) : null}
                        {loading ? (
                            <div className="flex flex-col gap-2">
                                <Skeleton className="h-8 w-full" />
                                <Skeleton className="h-8 w-full" />
                                <Skeleton className="h-8 w-full" />
                            </div>
                        ) : drafts.length === 0 ? (
                            <Empty>
                                <EmptyHeader>
                                    <EmptyTitle>Belum ada rancangan PUU</EmptyTitle>
                                    <EmptyDescription>Tambah rancangan untuk mulai menyusun PUU.</EmptyDescription>
                                </EmptyHeader>
                                <EmptyContent>
                                    <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                        Tambah Rancangan
                                    </Button>
                                </EmptyContent>
                            </Empty>
                        ) : (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Judul</TableHead>
                                        <TableHead className="text-end">Tahun</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead className="text-end">Aksi</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {rows.map((row) => (
                                        <TableRow key={row.id}>
                                            <TableCell className="font-medium">{row.title}</TableCell>
                                            <TableCell className="text-end tabular-nums">{row.year ?? '-'}</TableCell>
                                            <TableCell>
                                                <Badge variant={row.is_published ? 'default' : 'outline'}>
                                                    {row.is_published ? 'Publik' : 'Draft'}
                                                </Badge>
                                            </TableCell>
                                            <TableCell>
                                                <div className="flex justify-end">
                                                    <Button
                                                        type="button"
                                                        variant="ghost"
                                                        size="sm"
                                                        onClick={() => setPendingDelete(row)}
                                                    >
                                                        Hapus
                                                    </Button>
                                                </div>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        )}
                    </CardContent>
                    {drafts.length > 0 ? (
                        <CardFooter className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                            <p className="text-xs text-muted-foreground">
                                Ditampilkan {from} - {to} dari {drafts.length} data
                            </p>
                            <div className="flex flex-wrap items-center gap-2">
                                <Field className="w-28">
                                    <FieldLabel htmlFor="admin-draft-per-page" className="sr-only">
                                        Baris per halaman
                                    </FieldLabel>
                                    <Select
                                        items={perPageItems}
                                        value={String(pageSize)}
                                        onValueChange={(value) => {
                                            setPageSize(Number(value ?? 20));
                                            setPage(1);
                                        }}
                                    >
                                        <SelectTrigger id="admin-draft-per-page" size="sm" className="w-full">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectGroup>
                                                {perPageItems.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectGroup>
                                        </SelectContent>
                                    </Select>
                                </Field>
                                <Button
                                    type="button"
                                    size="sm"
                                    variant="outline"
                                    disabled={currentPage <= 1}
                                    onClick={() => setPage(currentPage - 1)}
                                >
                                    Sebelumnya
                                </Button>
                                <Button
                                    type="button"
                                    size="sm"
                                    variant="outline"
                                    disabled={currentPage >= lastPage}
                                    onClick={() => setPage(currentPage + 1)}
                                >
                                    Berikutnya
                                </Button>
                            </div>
                        </CardFooter>
                    ) : null}
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Usulan Masyarakat</CardTitle>
                        <CardDescription>Usulan yang masuk dari portal pembentukan PUU.</CardDescription>
                    </CardHeader>
                    <CardContent>
                        {requests.length === 0 ? (
                            <Empty>
                                <EmptyHeader>
                                    <EmptyTitle>Belum ada usulan</EmptyTitle>
                                    <EmptyDescription>Usulan masyarakat akan tampil di sini.</EmptyDescription>
                                </EmptyHeader>
                                <EmptyContent>
                                    <Button
                                        size="sm"
                                        variant="outline"
                                        render={<Link href="/pembentukan-puu" />}
                                        nativeButton={false}
                                    >
                                        Lihat portal
                                    </Button>
                                </EmptyContent>
                            </Empty>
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
                    </CardContent>
                </Card>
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
