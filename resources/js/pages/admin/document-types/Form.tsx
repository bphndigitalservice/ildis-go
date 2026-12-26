import { Link, useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';

interface DocumentTypeData {
    id: number;
    code: string;
    parent_id?: number | null;
    name: string;
    abbreviation: string;
    status?: string | null;
}

interface ParentOption {
    id: number;
    name: string;
}

const statusItems = [
    { label: '--Silahkan Pilih--', value: '' },
    { label: 'Publish', value: 'Publish' },
    { label: 'Tidak Publish', value: 'Tidak Publish' },
];

export default function DocumentTypeFormPage({
    document_type,
    parents = [],
}: {
    document_type?: DocumentTypeData | null;
    parents: ParentOption[];
}) {
    const isEdit = Boolean(document_type);
    const form = useForm({
        code: document_type?.code ?? '',
        parent_id: document_type?.parent_id ?? 0,
        name: document_type?.name ?? '',
        abbreviation: document_type?.abbreviation ?? '',
        status: document_type?.status ?? '',
    });

    const parentItems = [
        { label: 'Tidak ada (induk)', value: '0' },
        ...parents.map((parent) => ({ label: parent.name, value: String(parent.id) })),
    ];

    function submit(e: FormEvent) {
        e.preventDefault();
        if (isEdit && document_type) {
            form.put(`/admin/document-types/${document_type.id}`);
            return;
        }
        form.post('/admin/document-types');
    }

    return (
        <AdminLayout title={isEdit ? 'Ubah Data Tipe Dokumen' : 'Tambah Data Tipe Dokumen'}>
            <div>
                <Button variant="link" render={<Link href="/admin/document-types" />} nativeButton={false}>
                    Kembali ke Daftar Tipe Dokumen
                </Button>
            </div>

            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>{isEdit ? 'Form Ubah Data Tipe Dokumen' : 'Form Tambah Data Tipe Dokumen'}</CardTitle>
                </CardHeader>
                <CardContent>
                    <form onSubmit={submit}>
                        <FieldGroup>
                            <Field data-invalid={form.errors.code ? true : undefined}>
                                <FieldLabel htmlFor="code">Kode</FieldLabel>
                                <Input
                                    id="code"
                                    type="text"
                                    required
                                    value={form.data.code}
                                    onChange={(e) => form.setData('code', e.target.value)}
                                    aria-invalid={form.errors.code ? true : undefined}
                                />
                                {form.errors.code ? <FieldError>{form.errors.code}</FieldError> : null}
                            </Field>

                            <Field data-invalid={form.errors.parent_id ? true : undefined}>
                                <FieldLabel htmlFor="parent_id">Induk</FieldLabel>
                                <Select
                                    items={parentItems}
                                    value={String(form.data.parent_id ?? 0)}
                                    onValueChange={(value) => form.setData('parent_id', Number(value ?? 0))}
                                >
                                    <SelectTrigger id="parent_id" className="w-full">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        <SelectGroup>
                                            {parentItems.map((item) => (
                                                <SelectItem key={item.value} value={item.value}>
                                                    {item.label}
                                                </SelectItem>
                                            ))}
                                        </SelectGroup>
                                    </SelectContent>
                                </Select>
                                {form.errors.parent_id ? <FieldError>{form.errors.parent_id}</FieldError> : null}
                            </Field>

                            <Field data-invalid={form.errors.name ? true : undefined}>
                                <FieldLabel htmlFor="name">Nama</FieldLabel>
                                <Input
                                    id="name"
                                    type="text"
                                    required
                                    value={form.data.name}
                                    onChange={(e) => form.setData('name', e.target.value)}
                                    aria-invalid={form.errors.name ? true : undefined}
                                />
                                {form.errors.name ? <FieldError>{form.errors.name}</FieldError> : null}
                            </Field>

                            <Field data-invalid={form.errors.abbreviation ? true : undefined}>
                                <FieldLabel htmlFor="abbreviation">Singkatan</FieldLabel>
                                <Input
                                    id="abbreviation"
                                    type="text"
                                    required
                                    value={form.data.abbreviation}
                                    onChange={(e) => form.setData('abbreviation', e.target.value)}
                                    aria-invalid={form.errors.abbreviation ? true : undefined}
                                />
                                {form.errors.abbreviation ? <FieldError>{form.errors.abbreviation}</FieldError> : null}
                            </Field>

                            <Field data-invalid={form.errors.status ? true : undefined}>
                                <FieldLabel htmlFor="status">Status</FieldLabel>
                                <Select
                                    items={statusItems}
                                    value={form.data.status}
                                    onValueChange={(value) => form.setData('status', value ?? '')}
                                >
                                    <SelectTrigger id="status" className="w-full">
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

                            <div className="flex gap-2">
                                <Button type="submit" disabled={form.processing}>
                                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                    {isEdit ? 'Ubah' : 'Simpan'}
                                </Button>
                                <Button
                                    variant="outline"
                                    render={<Link href="/admin/document-types" />}
                                    nativeButton={false}
                                >
                                    Batal
                                </Button>
                            </div>
                        </FieldGroup>
                    </form>
                </CardContent>
            </Card>
        </AdminLayout>
    );
}
