import { Link, useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';

import { DocumentTypeFormFields, type DocumentTypeFormValues, type ParentOption } from './shared';

interface DocumentTypeData {
    id: number;
    code: string;
    parent_id?: number | null;
    name: string;
    abbreviation: string;
    status?: string | null;
}

export default function DocumentTypeFormPage({
    document_type,
    parents = [],
}: {
    document_type?: DocumentTypeData | null;
    parents: ParentOption[];
}) {
    const isEdit = Boolean(document_type);
    const form = useForm<DocumentTypeFormValues>({
        code: document_type?.code ?? '',
        parent_id: document_type?.parent_id ?? 0,
        name: document_type?.name ?? '',
        abbreviation: document_type?.abbreviation ?? '',
        status: document_type?.status || 'Publish',
        return_to: '',
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        if (isEdit && document_type) {
            form.put(`/admin/document-types/${document_type.id}`);
            return;
        }
        form.post('/admin/document-types');
    }

    return (
        <AdminLayout
            title={isEdit ? 'Ubah Tipe Dokumen' : 'Tambah Tipe Dokumen'}
            description={
                isEdit
                    ? `Perbarui informasi dan posisi hierarki untuk ${document_type?.name ?? 'tipe dokumen'}.`
                    : 'Tambahkan kategori utama atau sub-tipe baru ke dalam taksonomi dokumen JDIH.'
            }
            crumbs={
                isEdit && document_type
                    ? [
                          { href: '/admin/document-types', label: 'Tipe Dokumen' },
                          { href: `/admin/document-types/${document_type.id}`, label: document_type.name },
                      ]
                    : [{ href: '/admin/document-types', label: 'Tipe Dokumen' }]
            }
        >
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>{isEdit ? 'Detail Tipe Dokumen' : 'Tipe Dokumen Baru'}</CardTitle>
                    <CardDescription>
                        Tentukan induk kategori, kode unik, nama, singkatan, dan status publikasi.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <form onSubmit={submit} className="flex flex-col gap-6">
                        <DocumentTypeFormFields
                            idPrefix="form"
                            data={form.data}
                            errors={form.errors}
                            parents={parents}
                            onChange={(patch) => form.setData((prev) => ({ ...prev, ...patch }))}
                        />

                        <div className="flex gap-2">
                            <Button type="submit" disabled={form.processing}>
                                {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                {isEdit ? 'Simpan Perubahan' : 'Simpan Tipe Dokumen'}
                            </Button>
                            <Button
                                variant="outline"
                                render={
                                    <Link
                                        href={
                                            isEdit && document_type
                                                ? `/admin/document-types/${document_type.id}`
                                                : '/admin/document-types'
                                        }
                                    />
                                }
                                nativeButton={false}
                            >
                                Batal
                            </Button>
                        </div>
                    </form>
                </CardContent>
            </Card>
        </AdminLayout>
    );
}
