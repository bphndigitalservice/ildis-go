import { Link, router, useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Textarea } from '@/components/ui/textarea';

interface DocumentData {
    id: number;
    document_type_code: number;
    title: string;
    publication_year?: string | null;
    teu?: string | null;
    abstract?: string | null;
    is_published: boolean;
}

interface Attachment {
    id: number;
    title: string;
    file_path?: string | null;
}

interface VerificationNote {
    id: number;
    note: string;
    created_at?: string | null;
}

const documentTypeItems = [
    { label: 'Peraturan Perundang-undangan', value: '1' },
    { label: 'Monografi Hukum', value: '2' },
    { label: 'Artikel Hukum', value: '3' },
    { label: 'Putusan Pengadilan', value: '4' },
];

export default function DocumentFormPage({
    document,
    regulation,
    attachments = [],
    verification_notes = [],
}: {
    document?: DocumentData | null;
    regulation?: { regulation_number?: string | null } | null;
    attachments?: Attachment[];
    verification_notes?: VerificationNote[];
}) {
    const isEdit = Boolean(document);

    const form = useForm({
        document_type_code: document?.document_type_code ?? 1,
        title: document?.title ?? '',
        publication_year: document?.publication_year ?? '',
        regulation_number: regulation?.regulation_number ?? '',
        teu: document?.teu ?? '',
        abstract: document?.abstract ?? '',
        is_published: document?.is_published ?? false,
    });

    const uploadForm = useForm<{ title: string; file: File | null }>({
        title: '',
        file: null,
    });

    const publishForm = useForm({
        note: '',
    });

    function submitDocument(e: FormEvent) {
        e.preventDefault();
        if (isEdit && document) {
            form.put(`/admin/documents/${document.id}`);
        } else {
            form.post('/admin/documents');
        }
    }

    function submitAttachment(e: FormEvent) {
        e.preventDefault();
        if (!document) return;
        uploadForm.post(`/admin/documents/${document.id}/attachments`, {
            forceFormData: true,
            onSuccess: () => uploadForm.reset(),
        });
    }

    function submitPublish(e: FormEvent) {
        e.preventDefault();
        if (!document) return;
        publishForm.post(`/admin/documents/${document.id}/publish`, {
            onSuccess: () => publishForm.reset(),
        });
    }

    return (
        <AdminLayout title={isEdit ? `Edit Dokumen #${document?.id}` : 'Tambah Dokumen Baru'}>
            <div>
                <Button variant="link" render={<Link href="/admin/documents" />} nativeButton={false}>
                    Kembali ke Daftar Dokumen
                </Button>
            </div>

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <Card className="lg:col-span-2">
                    <CardHeader>
                        <CardTitle>{isEdit ? 'Ubah Dokumen' : 'Dokumen Baru'}</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <form onSubmit={submitDocument}>
                            <FieldGroup>
                                <Field>
                                    <FieldLabel htmlFor="document_type_code">Tipe Dokumen</FieldLabel>
                                    <Select
                                        items={documentTypeItems}
                                        value={String(form.data.document_type_code)}
                                        onValueChange={(value) =>
                                            form.setData('document_type_code', Number(value ?? 1))
                                        }
                                    >
                                        <SelectTrigger id="document_type_code" className="w-full">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectGroup>
                                                {documentTypeItems.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectGroup>
                                        </SelectContent>
                                    </Select>
                                </Field>

                                <Field>
                                    <FieldLabel htmlFor="title">Judul</FieldLabel>
                                    <Input
                                        id="title"
                                        type="text"
                                        value={form.data.title}
                                        onChange={(e) => form.setData('title', e.target.value)}
                                        required
                                    />
                                </Field>

                                <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
                                    <Field>
                                        <FieldLabel htmlFor="publication_year">Tahun</FieldLabel>
                                        <Input
                                            id="publication_year"
                                            type="text"
                                            value={form.data.publication_year}
                                            onChange={(e) => form.setData('publication_year', e.target.value)}
                                        />
                                    </Field>
                                    <Field>
                                        <FieldLabel htmlFor="regulation_number">Nomor Peraturan</FieldLabel>
                                        <Input
                                            id="regulation_number"
                                            type="text"
                                            value={form.data.regulation_number}
                                            onChange={(e) => form.setData('regulation_number', e.target.value)}
                                        />
                                    </Field>
                                </div>

                                <Field>
                                    <FieldLabel htmlFor="teu">TEU Badan / Pengarang</FieldLabel>
                                    <Input
                                        id="teu"
                                        type="text"
                                        value={form.data.teu}
                                        onChange={(e) => form.setData('teu', e.target.value)}
                                    />
                                </Field>

                                <Field>
                                    <FieldLabel htmlFor="abstract">Abstrak</FieldLabel>
                                    <Textarea
                                        id="abstract"
                                        rows={4}
                                        value={form.data.abstract}
                                        onChange={(e) => form.setData('abstract', e.target.value)}
                                    />
                                </Field>

                                <Field orientation="horizontal">
                                    <Checkbox
                                        id="is_published"
                                        checked={form.data.is_published}
                                        onCheckedChange={(checked) => form.setData('is_published', checked === true)}
                                    />
                                    <FieldLabel htmlFor="is_published" className="font-normal">
                                        Publikasikan dokumen
                                    </FieldLabel>
                                </Field>

                                <Button type="submit" disabled={form.processing}>
                                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                    {isEdit ? 'Simpan Perubahan' : 'Simpan Dokumen'}
                                </Button>
                            </FieldGroup>
                        </form>
                    </CardContent>
                </Card>

                {isEdit && document ? (
                    <div className="flex flex-col gap-6">
                        <Card>
                            <CardHeader>
                                <CardTitle>Verifikasi & Publikasi</CardTitle>
                            </CardHeader>
                            <CardContent className="flex flex-col gap-4">
                                <form onSubmit={submitPublish}>
                                    <FieldGroup>
                                        <Field>
                                            <FieldLabel htmlFor="publish_note">Catatan verifikasi</FieldLabel>
                                            <Textarea
                                                id="publish_note"
                                                rows={3}
                                                required
                                                placeholder="Catatan verifikasi..."
                                                value={publishForm.data.note}
                                                onChange={(e) => publishForm.setData('note', e.target.value)}
                                            />
                                        </Field>
                                        <Button type="submit" className="w-full" disabled={publishForm.processing}>
                                            {publishForm.processing ? <Spinner data-icon="inline-start" /> : null}
                                            Verifikasi & Publikasikan
                                        </Button>
                                    </FieldGroup>
                                </form>
                                {verification_notes.length > 0 ? (
                                    <ul className="flex flex-col gap-2">
                                        {verification_notes.map((n) => (
                                            <li
                                                key={n.id}
                                                className="rounded-lg bg-muted p-2 text-xs text-muted-foreground"
                                            >
                                                {n.note}
                                            </li>
                                        ))}
                                    </ul>
                                ) : null}
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardTitle>Lampiran Dokumen</CardTitle>
                            </CardHeader>
                            <CardContent className="flex flex-col gap-4">
                                <form onSubmit={submitAttachment}>
                                    <FieldGroup>
                                        <Field>
                                            <FieldLabel htmlFor="attachment_title">Judul lampiran</FieldLabel>
                                            <Input
                                                id="attachment_title"
                                                type="text"
                                                placeholder="Judul lampiran"
                                                value={uploadForm.data.title}
                                                onChange={(e) => uploadForm.setData('title', e.target.value)}
                                            />
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor="attachment_file">Berkas</FieldLabel>
                                            <Input
                                                id="attachment_file"
                                                type="file"
                                                onChange={(e) =>
                                                    uploadForm.setData('file', e.target.files?.[0] ?? null)
                                                }
                                            />
                                        </Field>
                                        <Button type="submit" className="w-full" disabled={uploadForm.processing}>
                                            {uploadForm.processing ? <Spinner data-icon="inline-start" /> : null}
                                            Unggah Lampiran
                                        </Button>
                                    </FieldGroup>
                                </form>

                                {attachments.length > 0 ? (
                                    <ul className="flex flex-col gap-2 text-sm">
                                        {attachments.map((att) => (
                                            <li key={att.id} className="flex items-center justify-between gap-2">
                                                <span className="truncate">{att.title}</span>
                                                <Button
                                                    type="button"
                                                    variant="destructive"
                                                    size="sm"
                                                    onClick={() =>
                                                        router.delete(
                                                            `/admin/documents/${document.id}/attachments/${att.id}`,
                                                        )
                                                    }
                                                >
                                                    Hapus
                                                </Button>
                                            </li>
                                        ))}
                                    </ul>
                                ) : null}
                            </CardContent>
                        </Card>
                    </div>
                ) : null}
            </div>
        </AdminLayout>
    );
}
