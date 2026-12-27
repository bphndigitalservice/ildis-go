import { Link, router, useForm } from '@inertiajs/react';
import { FolderTreeIcon, PencilIcon, PlusIcon, Trash2Icon } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { CreateSheet } from '@/components/CreateSheet';
import { Button } from '@/components/ui/button';
import { Card, CardAction, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { formatDateTime } from '@/lib/datetime';

import {
    DocumentTypeFormFields,
    type DocumentTypeFormValues,
    type DocumentTypeNode,
    DocumentTypeStatusBadge,
    type ParentOption,
} from './shared';

interface DocumentTypeData {
    id: number;
    code: string;
    parent_id?: number | null;
    name: string;
    abbreviation: string;
    status?: string | null;
    created_at?: string | null;
    updated_at?: string | null;
}

export default function DocumentTypeShow({
    document_type,
    parent,
    ancestors = [],
    children = [],
    children_count = 0,
    documents_count = 0,
    created_by_name = '',
    updated_by_name = '',
    parent_options = [],
}: {
    document_type: DocumentTypeData;
    parent?: { id: number; name: string } | null;
    ancestors?: ParentOption[];
    children?: DocumentTypeNode[];
    children_count?: number;
    documents_count?: number;
    created_by_name?: string;
    updated_by_name?: string;
    parent_options?: ParentOption[];
}) {
    const [deleteOpen, setDeleteOpen] = useState(false);
    const [deleting, setDeleting] = useState(false);
    const [subTypeOpen, setSubTypeOpen] = useState(false);

    const form = useForm<DocumentTypeFormValues>({
        code: '',
        parent_id: document_type.id,
        name: '',
        abbreviation: '',
        status: 'Publish',
        return_to: 'parent',
    });

    const deleteBlocked = children_count > 0 || documents_count > 0;

    const crumbs = [
        { href: '/admin/document-types', label: 'Tipe Dokumen' },
        ...ancestors.map((ancestor) => ({
            href: `/admin/document-types/${ancestor.id}`,
            label: ancestor.name,
        })),
    ];

    function openSubTypeSheet() {
        form.clearErrors();
        form.setData({
            code: '',
            parent_id: document_type.id,
            name: '',
            abbreviation: '',
            status: 'Publish',
            return_to: 'parent',
        });
        setSubTypeOpen(true);
    }

    function closeSubTypeSheet() {
        setSubTypeOpen(false);
        form.clearErrors();
        form.reset();
    }

    function submitSubType(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/document-types', {
            preserveScroll: true,
            onSuccess: () => closeSubTypeSheet(),
        });
    }

    return (
        <AdminLayout
            title={document_type.name}
            description={
                parent
                    ? `Sub-tipe di bawah ${parent.name}`
                    : 'Kategori utama taksonomi dokumen JDIH'
            }
            crumbs={crumbs}
            actions={
                <>
                    <Button
                        variant="outline"
                        className="dark:bg-background"
                        render={<Link href="/admin/document-types" />}
                        nativeButton={false}
                    >
                        Kembali
                    </Button>
                    <Button type="button" variant="outline" onClick={openSubTypeSheet}>
                        <PlusIcon data-icon="inline-start" />
                        Tambah Sub-tipe
                    </Button>
                    <Button
                        render={<Link href={`/admin/document-types/${document_type.id}/edit`} />}
                        nativeButton={false}
                    >
                        <PencilIcon data-icon="inline-start" />
                        Ubah
                    </Button>
                    <Button
                        type="button"
                        variant="outline"
                        className="text-destructive hover:text-destructive dark:bg-background"
                        onClick={() => setDeleteOpen(true)}
                    >
                        <Trash2Icon data-icon="inline-start" />
                        Hapus
                    </Button>
                </>
            }
        >
            <div className="flex flex-col gap-6">
                <div className="grid gap-6 lg:grid-cols-3">
                    <Card className="lg:col-span-2">
                        <CardHeader>
                            <CardTitle>Informasi Tipe Dokumen</CardTitle>
                            <CardDescription>Identitas, posisi hierarki, dan penggunaan di katalog.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <dl className="flex flex-col text-xs">
                                <div className="flex justify-between gap-4 border-b py-2.5">
                                    <dt className="text-muted-foreground">Nama</dt>
                                    <dd className="text-right font-medium">{document_type.name}</dd>
                                </div>
                                <div className="flex justify-between gap-4 border-b py-2.5">
                                    <dt className="text-muted-foreground">Kode</dt>
                                    <dd className="text-right font-mono font-medium">{document_type.code}</dd>
                                </div>
                                <div className="flex justify-between gap-4 border-b py-2.5">
                                    <dt className="text-muted-foreground">Singkatan</dt>
                                    <dd className="text-right font-medium">{document_type.abbreviation || '—'}</dd>
                                </div>
                                <div className="flex justify-between gap-4 border-b py-2.5">
                                    <dt className="text-muted-foreground">Induk Kategori</dt>
                                    <dd className="text-right font-medium">
                                        {parent ? (
                                            <Link
                                                href={`/admin/document-types/${parent.id}`}
                                                className="text-primary underline underline-offset-4"
                                            >
                                                {parent.name}
                                            </Link>
                                        ) : (
                                            'Kategori utama'
                                        )}
                                    </dd>
                                </div>
                                <div className="flex justify-between gap-4 border-b py-2.5">
                                    <dt className="text-muted-foreground">Status Publikasi</dt>
                                    <dd className="text-right">
                                        <DocumentTypeStatusBadge status={document_type.status} />
                                    </dd>
                                </div>
                                <div className="flex justify-between gap-4 border-b py-2.5">
                                    <dt className="text-muted-foreground">Jumlah Sub-tipe</dt>
                                    <dd className="text-right font-medium tabular-nums">{children_count}</dd>
                                </div>
                                <div className="flex justify-between gap-4 py-2.5">
                                    <dt className="text-muted-foreground">Dokumen Terkait</dt>
                                    <dd className="text-right font-medium tabular-nums">{documents_count}</dd>
                                </div>
                            </dl>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Riwayat Perubahan</CardTitle>
                            <CardDescription>Catatan pembaruan terakhir oleh pengelola.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <dl className="flex flex-col text-xs">
                                <div className="flex justify-between gap-4 border-b py-2.5">
                                    <dt className="text-muted-foreground">Dibuat oleh</dt>
                                    <dd className="text-right font-medium">{created_by_name || '—'}</dd>
                                </div>
                                <div className="flex justify-between gap-4 border-b py-2.5">
                                    <dt className="text-muted-foreground">Dibuat pada</dt>
                                    <dd className="text-right font-medium">
                                        {formatDateTime(document_type.created_at)}
                                    </dd>
                                </div>
                                <div className="flex justify-between gap-4 border-b py-2.5">
                                    <dt className="text-muted-foreground">Diubah oleh</dt>
                                    <dd className="text-right font-medium">{updated_by_name || '—'}</dd>
                                </div>
                                <div className="flex justify-between gap-4 py-2.5">
                                    <dt className="text-muted-foreground">Diubah pada</dt>
                                    <dd className="text-right font-medium">
                                        {formatDateTime(document_type.updated_at)}
                                    </dd>
                                </div>
                            </dl>
                        </CardContent>
                    </Card>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>Daftar Sub-tipe</CardTitle>
                        <CardDescription>
                            Sub-tipe yang berada langsung di bawah {document_type.name}.
                        </CardDescription>
                        <CardAction>
                            <Button type="button" size="sm" variant="outline" onClick={openSubTypeSheet}>
                                <PlusIcon data-icon="inline-start" />
                                Tambah Sub-tipe
                            </Button>
                        </CardAction>
                    </CardHeader>
                    <CardContent>
                        {children.length === 0 ? (
                            <Empty className="py-8">
                                <EmptyHeader>
                                    <EmptyMedia variant="icon">
                                        <FolderTreeIcon />
                                    </EmptyMedia>
                                    <EmptyTitle>Belum ada sub-tipe</EmptyTitle>
                                    <EmptyDescription>
                                        Tambahkan sub-tipe di bawah {document_type.name} jika kategori ini memiliki
                                        klasifikasi turunan.
                                    </EmptyDescription>
                                </EmptyHeader>
                                <EmptyContent>
                                    <Button type="button" size="sm" onClick={openSubTypeSheet}>
                                        <PlusIcon data-icon="inline-start" />
                                        Tambah Sub-tipe
                                    </Button>
                                </EmptyContent>
                            </Empty>
                        ) : (
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Nama Sub-tipe</TableHead>
                                        <TableHead className="w-28">Kode</TableHead>
                                        <TableHead className="w-28">Singkatan</TableHead>
                                        <TableHead className="w-24 text-right">Sub-tipe</TableHead>
                                        <TableHead className="w-24 text-right">Dokumen</TableHead>
                                        <TableHead className="w-28">Status</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {children.map((child) => (
                                        <TableRow key={child.id}>
                                            <TableCell className="font-medium">
                                                <Link
                                                    href={`/admin/document-types/${child.id}`}
                                                    className="hover:underline"
                                                >
                                                    {child.name}
                                                </Link>
                                            </TableCell>
                                            <TableCell className="font-mono text-xs text-muted-foreground">
                                                {child.code}
                                            </TableCell>
                                            <TableCell>{child.abbreviation || '—'}</TableCell>
                                            <TableCell className="text-right tabular-nums">
                                                {child.children_count > 0 ? child.children_count : '—'}
                                            </TableCell>
                                            <TableCell className="text-right tabular-nums">
                                                {child.documents_count > 0 ? child.documents_count : '—'}
                                            </TableCell>
                                            <TableCell>
                                                <DocumentTypeStatusBadge status={child.status} />
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        )}
                    </CardContent>
                </Card>
            </div>

            <CreateSheet
                open={subTypeOpen}
                onOpenChange={(open) => {
                    if (!open) closeSubTypeSheet();
                }}
                title="Tambah Sub-tipe Dokumen"
                description={`Menambahkan sub-tipe baru di bawah "${document_type.name}".`}
                formId="document-type-subtype-form"
                submitLabel="Simpan Sub-tipe"
                processing={form.processing}
            >
                <form id="document-type-subtype-form" onSubmit={submitSubType}>
                    <DocumentTypeFormFields
                        idPrefix="subtype"
                        data={form.data}
                        errors={form.errors}
                        parents={parent_options}
                        onChange={(patch) => form.setData((prev) => ({ ...prev, ...patch }))}
                    />
                </form>
            </CreateSheet>

            <ConfirmDelete
                open={deleteOpen}
                title={deleteBlocked ? 'Tipe dokumen tidak dapat dihapus' : 'Hapus tipe dokumen?'}
                description={
                    deleteBlocked ? (
                        <span>
                            <strong>{document_type.name}</strong> tidak dapat dihapus karena masih memiliki{' '}
                            {children_count > 0 ? <strong>{children_count} sub-tipe</strong> : null}
                            {children_count > 0 && documents_count > 0 ? ' dan ' : null}
                            {documents_count > 0 ? <strong>{documents_count} dokumen terkait</strong> : null}. Pindahkan
                            atau hapus relasi tersebut terlebih dahulu.
                        </span>
                    ) : (
                        <span>
                            Yakin akan menghapus <strong>{document_type.name}</strong> ({document_type.code})? Tindakan
                            ini tidak dapat dibatalkan.
                        </span>
                    )
                }
                pending={deleting}
                confirmDisabled={deleteBlocked}
                onOpenChange={(open) => {
                    if (!open && !deleting) setDeleteOpen(false);
                }}
                onConfirm={() => {
                    if (deleteBlocked) return;
                    setDeleting(true);
                    router.delete(`/admin/document-types/${document_type.id}`, {
                        onFinish: () => {
                            setDeleting(false);
                            setDeleteOpen(false);
                        },
                    });
                }}
            />
        </AdminLayout>
    );
}
