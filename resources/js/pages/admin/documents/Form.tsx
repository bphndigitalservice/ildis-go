import { Link, router, useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import {
    DocumentFormFields,
    emptyDocumentForm,
    emptyLookups,
    type DocumentLookups,
    type DocumentTypeOption,
} from '@/components/DocumentFormFields';
import { Frame, FrameDescription, FrameHeader, FramePanel, FrameTitle } from '@/components/reui/frame';
import { Button } from '@/components/ui/button';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { documentPath } from '@/lib/document-types';

interface DocumentData {
    id: number;
    document_type_code: number;
    document_type_id?: number | null;
    title: string;
    publication_year?: string | null;
    publication_place?: string | null;
    language_id?: number | null;
    legal_field_id?: number | null;
    source?: string | null;
    teu?: string | null;
    abstract?: string | null;
    is_published: boolean;
    is_featured?: boolean;
    slug?: string | null;
}

interface Attachment {
    id: number;
    title: string;
    file_path?: string | null;
}

function dateValue(value?: string | null): string {
    return value ? value.slice(0, 10) : '';
}

export default function DocumentFormPage({
    document,
    regulation,
    publication,
    court_decision,
    publisher_name = '',
    classification_name = '',
    legal_status_name = '',
    attachments = [],
    document_types = [],
    lookups = emptyLookups,
}: {
    document?: DocumentData | null;
    regulation?: {
        regulation_number?: string | null;
        enacted_date?: string | null;
        promulgated_date?: string | null;
        signatory?: string | null;
        initiative?: string | null;
        government_affair_id?: number | null;
        last_status?: string | null;
    } | null;
    publication?: {
        call_number?: string | null;
        isbn?: string | null;
        physical_description?: string | null;
        acquisition_source?: string | null;
    } | null;
    court_decision?: {
        court_institution?: string | null;
        applicant?: string | null;
        respondent?: string | null;
        case_type?: string | null;
        sub_classification?: string | null;
        verdict_status?: string | null;
    } | null;
    publisher_name?: string;
    classification_name?: string;
    legal_status_name?: string;
    attachments?: Attachment[];
    document_types?: DocumentTypeOption[];
    lookups?: DocumentLookups;
}) {
    const isEdit = Boolean(document);
    const [pendingAttachment, setPendingAttachment] = useState<Attachment | null>(null);
    const [deletingAttachment, setDeletingAttachment] = useState(false);

    const form = useForm(
        emptyDocumentForm({
            document_type_code: document?.document_type_code ?? 1,
            document_type_id: document?.document_type_id ?? 0,
            title: document?.title ?? '',
            publication_year: document?.publication_year ?? '',
            publication_place: document?.publication_place ?? '',
            regulation_number: regulation?.regulation_number ?? '',
            enacted_date: dateValue(regulation?.enacted_date),
            promulgated_date: dateValue(regulation?.promulgated_date),
            signatory: regulation?.signatory ?? '',
            initiative: regulation?.initiative ?? '',
            source: document?.source ?? '',
            language_id: document?.language_id ?? 0,
            legal_field_id: document?.legal_field_id ?? 0,
            government_affair_id: regulation?.government_affair_id ?? 0,
            teu: document?.teu ?? '',
            publisher: publisher_name,
            call_number: publication?.call_number ?? '',
            physical_description: publication?.physical_description ?? '',
            classification: classification_name,
            isbn: publication?.isbn ?? '',
            acquisition_source: publication?.acquisition_source ?? '',
            applicant: court_decision?.applicant ?? '',
            respondent: court_decision?.respondent ?? '',
            court_institution: court_decision?.court_institution ?? '',
            case_classification: court_decision?.case_type ?? '',
            sub_classification: court_decision?.sub_classification ?? '',
            verdict_status: court_decision?.verdict_status ?? '',
            legal_status: legal_status_name || regulation?.last_status || '',
            is_published: document?.is_published ?? false,
            is_featured: document?.is_featured ?? false,
        }),
    );

    const uploadForm = useForm<{ title: string; file: File | null }>({
        title: '',
        file: null,
    });

    function submitDocument(e: FormEvent) {
        e.preventDefault();
        if (isEdit && document) {
            form.put(`/admin/documents/${document.id}`, { forceFormData: true });
        } else {
            form.post('/admin/documents', { forceFormData: true });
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

    const fieldProps = {
        data: form.data,
        errors: form.errors,
        documentTypes: document_types,
        lookups,
        idPrefix: 'document',
        fileRequired: !isEdit || attachments.length === 0,
        isEdit,
        existingFileName: attachments[0]?.title ?? null,
        onChange: (patch: Partial<typeof form.data>) => form.setData({ ...form.data, ...patch }),
    };

    return (
        <AdminLayout
            title={isEdit ? `Edit: ${document?.title ?? 'Dokumen'}` : 'Tambah Dokumen'}
            crumbs={[{ href: '/admin/documents', label: 'Dokumen Hukum' }]}
        >
            <div className="flex flex-col gap-1">
                <h1 className="text-sm font-semibold tracking-tight">
                    {isEdit ? `Edit: ${document?.title ?? 'Dokumen'}` : 'Tambah Dokumen'}
                </h1>
                {isEdit && document?.is_published ? (
                    <a
                        href={documentPath(document.document_type_code, document.slug, document.id)}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="text-sm text-muted-foreground underline-offset-4 hover:underline"
                    >
                        Lihat di portal
                    </a>
                ) : null}
            </div>
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                <Button variant="outline" size="sm" render={<Link href="/admin/documents" />} nativeButton={false}>
                    Kembali
                </Button>
                <Button type="submit" size="sm" form="document-form" disabled={form.processing}>
                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                    {isEdit ? 'Simpan Perubahan' : 'Simpan Dokumen'}
                </Button>
            </div>

            <div className={isEdit ? 'grid grid-cols-1 gap-6 lg:grid-cols-3' : 'flex flex-col gap-6'}>
                <form
                    id="document-form"
                    noValidate
                    onSubmit={submitDocument}
                    className={isEdit ? 'flex flex-col gap-6 lg:col-span-2' : 'flex flex-col gap-6'}
                >
                    <Frame spacing="default">
                        <FramePanel>
                            <FrameHeader>
                                <FrameTitle>Data Utama</FrameTitle>
                                <FrameDescription>Tipe, identitas, dan metadata dokumen.</FrameDescription>
                            </FrameHeader>
                            <DocumentFormFields {...fieldProps} part="meta" />
                        </FramePanel>
                    </Frame>

                    <Frame spacing="default">
                        <FramePanel>
                            <FrameHeader>
                                <FrameTitle>Data Dokumen</FrameTitle>
                                <FrameDescription>File PDF dokumen hukum wajib diunggah.</FrameDescription>
                            </FrameHeader>
                            <DocumentFormFields {...fieldProps} part="files" />
                        </FramePanel>
                    </Frame>

                    <Frame spacing="default">
                        <FramePanel>
                            <FrameHeader>
                                <FrameTitle>Publikasi</FrameTitle>
                                <FrameDescription>
                                    Draft tidak tampil di portal. Publikasikan hanya jika berkas boleh diunduh publik.
                                </FrameDescription>
                            </FrameHeader>
                            <DocumentFormFields {...fieldProps} part="publish" />
                        </FramePanel>
                    </Frame>
                </form>

                {isEdit && document ? (
                    <Frame spacing="default">
                        <FramePanel>
                            <FrameHeader>
                                <FrameTitle>Lampiran</FrameTitle>
                                <FrameDescription>Tambah berkas tanpa menghapus file wajib.</FrameDescription>
                            </FrameHeader>
                            <div className="flex flex-col gap-4">
                                <form noValidate onSubmit={submitAttachment}>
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
                                                accept="application/pdf,.pdf"
                                                onChange={(e) =>
                                                    uploadForm.setData('file', e.target.files?.[0] ?? null)
                                                }
                                            />
                                        </Field>
                                        <Button type="submit" size="sm" disabled={uploadForm.processing}>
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
                                                    onClick={() => setPendingAttachment(att)}
                                                >
                                                    Hapus
                                                </Button>
                                            </li>
                                        ))}
                                    </ul>
                                ) : (
                                    <p className="text-sm text-muted-foreground">
                                        Belum ada lampiran. File dokumen hukum wajib diunggah.
                                    </p>
                                )}
                            </div>
                        </FramePanel>
                    </Frame>
                ) : null}
            </div>

            <ConfirmDelete
                open={pendingAttachment !== null}
                title="Hapus lampiran?"
                description={
                    pendingAttachment
                        ? `Yakin akan menghapus ${pendingAttachment.title}. Berkas ini tidak lagi tersedia untuk diunduh.`
                        : ''
                }
                pending={deletingAttachment}
                onOpenChange={(open) => {
                    if (!open && !deletingAttachment) setPendingAttachment(null);
                }}
                onConfirm={() => {
                    if (!document || !pendingAttachment) return;
                    setDeletingAttachment(true);
                    router.delete(`/admin/documents/${document.id}/attachments/${pendingAttachment.id}`, {
                        onFinish: () => {
                            setDeletingAttachment(false);
                            setPendingAttachment(null);
                        },
                    });
                }}
            />
        </AdminLayout>
    );
}
