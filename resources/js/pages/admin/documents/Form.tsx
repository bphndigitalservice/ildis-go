import { Link, router, useForm } from '@inertiajs/react';
import { type FormEvent, useEffect, useRef, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import {
    DocumentRelationsTab,
    type DocumentRelationItem,
    type RelationTypeOption,
} from '@/components/documents/DocumentRelationsTab';
import {
    DocumentStatusesTab,
    type ChangeTypeOption,
    type DocumentStatusItem,
} from '@/components/documents/DocumentStatusesTab';
import {
    DocumentFormFields,
    emptyDocumentForm,
    emptyLookups,
    emptyRegulationNaming,
    type DocumentLookups,
    type DocumentTypeOption,
    type RegulationNaming,
} from '@/components/DocumentFormFields';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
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

interface FormContext {
    back_href?: string;
    back_label?: string;
    submit_url?: string;
    attachments_base_url?: string;
    relations_base_url?: string;
    create_title?: string;
    default_type_code?: number;
    default_document_type_id?: number;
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
    document_relations = [],
    document_statuses = [],
    relation_type_options = [],
    change_type_options = [],
    document_types = [],
    lookups = emptyLookups,
    regulation_naming = emptyRegulationNaming,
    form_context,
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
    document_relations?: DocumentRelationItem[];
    document_statuses?: DocumentStatusItem[];
    relation_type_options?: RelationTypeOption[];
    change_type_options?: ChangeTypeOption[];
    document_types?: DocumentTypeOption[];
    lookups?: DocumentLookups;
    regulation_naming?: RegulationNaming;
    form_context?: FormContext | null;
}) {
    const isEdit = Boolean(document);
    const backHref = form_context?.back_href || '/admin/documents';
    const backLabel = form_context?.back_label || 'Dokumen Hukum';
    const createSubmitUrl = form_context?.submit_url || '/admin/documents';
    const attachmentsBaseUrl = form_context?.attachments_base_url || '/admin/documents';
    const relationsBaseUrl = form_context?.relations_base_url || attachmentsBaseUrl;
    const createTitle = form_context?.create_title || 'Tambah Dokumen';
    const [pendingAttachment, setPendingAttachment] = useState<Attachment | null>(null);
    const [deletingAttachment, setDeletingAttachment] = useState(false);

    const serverLegalStatus = legal_status_name || regulation?.last_status || '';
    const prevServerLegalStatusRef = useRef(serverLegalStatus);

    const form = useForm(
        emptyDocumentForm({
            document_type_code: document?.document_type_code ?? form_context?.default_type_code ?? 1,
            document_type_id: document?.document_type_id ?? form_context?.default_document_type_id ?? 0,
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
            legal_status: serverLegalStatus,
            is_published: document?.is_published ?? false,
            is_featured: document?.is_featured ?? false,
        }),
    );

    useEffect(() => {
        if (prevServerLegalStatusRef.current !== serverLegalStatus) {
            prevServerLegalStatusRef.current = serverLegalStatus;
            form.setData('legal_status', serverLegalStatus);
        }
    }, [serverLegalStatus, form]);

    const uploadForm = useForm<{ title: string; file: File | null }>({
        title: '',
        file: null,
    });

    function submitDocument(e: FormEvent) {
        e.preventDefault();
        if (isEdit && document) {
            form.put(`${attachmentsBaseUrl}/${document.id}`, { forceFormData: true });
        } else {
            form.post(createSubmitUrl, { forceFormData: true });
        }
    }

    function submitAttachment(e: FormEvent) {
        e.preventDefault();
        if (!document) return;
        uploadForm.post(`${attachmentsBaseUrl}/${document.id}/attachments`, {
            forceFormData: true,
            onSuccess: () => uploadForm.reset(),
        });
    }

    const fieldProps = {
        data: form.data,
        errors: form.errors,
        documentTypes: document_types,
        lookups,
        regulationNaming: regulation_naming,
        autoTitle: !isEdit,
        idPrefix: 'document',
        fileRequired: !isEdit || attachments.length === 0,
        existingFileName: attachments[0]?.title ?? null,
        onChange: (patch: Partial<typeof form.data>) => form.setData({ ...form.data, ...patch }),
    };

    const detailGrid = (
        <div className={isEdit ? 'grid grid-cols-1 gap-6 lg:grid-cols-3' : 'flex flex-col gap-6'}>
            <form
                id="document-form"
                noValidate
                onSubmit={submitDocument}
                className={isEdit ? 'flex flex-col gap-6 lg:col-span-2' : 'flex flex-col gap-6'}
            >
                <Card>
                    <CardHeader>
                        <CardTitle>Data Utama</CardTitle>
                        <CardDescription>Tipe, identitas, dan metadata dokumen.</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <DocumentFormFields {...fieldProps} part="meta" />
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Data Dokumen</CardTitle>
                        <CardDescription>File PDF dokumen hukum wajib diunggah.</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <DocumentFormFields {...fieldProps} part="files" />
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Publikasi</CardTitle>
                        <CardDescription>
                            Draft tidak tampil di portal. Publikasikan hanya jika berkas boleh diunduh publik.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <DocumentFormFields {...fieldProps} part="publish" />
                    </CardContent>
                </Card>
            </form>

            {isEdit && document ? (
                <Card>
                    <CardHeader>
                        <CardTitle>Lampiran</CardTitle>
                        <CardDescription>Tambah berkas tanpa menghapus file wajib.</CardDescription>
                    </CardHeader>
                    <CardContent>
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
                                            onChange={(e) => uploadForm.setData('file', e.target.files?.[0] ?? null)}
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
                    </CardContent>
                </Card>
            ) : null}
        </div>
    );

    return (
        <AdminLayout
            title={isEdit ? `Edit: ${document?.title ?? 'Dokumen'}` : createTitle}
            crumbs={[{ href: backHref, label: backLabel }]}
            actions={
                <>
                    <Button variant="outline" render={<Link href={backHref} />} nativeButton={false}>
                        Kembali
                    </Button>
                    {isEdit && document?.is_published ? (
                        <Button
                            variant="outline"
                            render={
                                <a
                                    href={documentPath(document.document_type_code, document.slug, document.id)}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                />
                            }
                            nativeButton={false}
                        >
                            Lihat di portal
                        </Button>
                    ) : null}
                    <Button type="submit" form="document-form" disabled={form.processing}>
                        {form.processing ? <Spinner data-icon="inline-start" /> : null}
                        {isEdit ? 'Simpan Perubahan' : 'Simpan Dokumen'}
                    </Button>
                </>
            }
        >
            {isEdit && document ? (
                <Tabs defaultValue="detail" className="gap-6">
                    <TabsList variant="line">
                        <TabsTrigger value="detail">Detail Dokumen</TabsTrigger>
                        <TabsTrigger value="relations">
                            Relasi Dokumen
                            {document_relations.length > 0 ? (
                                <Badge variant="secondary" className="h-4 px-1.5 text-[10px]">
                                    {document_relations.length}
                                </Badge>
                            ) : null}
                        </TabsTrigger>
                        <TabsTrigger value="statuses">
                            Relasi Perubahan
                            {document_statuses.length > 0 ? (
                                <Badge variant="secondary" className="h-4 px-1.5 text-[10px]">
                                    {document_statuses.length}
                                </Badge>
                            ) : null}
                        </TabsTrigger>
                    </TabsList>

                    <TabsContent value="detail" keepMounted>
                        {detailGrid}
                    </TabsContent>

                    <TabsContent value="relations">
                        <DocumentRelationsTab
                            documentId={document.id}
                            relationsBaseUrl={relationsBaseUrl}
                            relations={document_relations}
                            relationTypeOptions={relation_type_options}
                        />
                    </TabsContent>

                    <TabsContent value="statuses">
                        <DocumentStatusesTab
                            documentId={document.id}
                            relationsBaseUrl={relationsBaseUrl}
                            statuses={document_statuses}
                            changeTypeOptions={change_type_options}
                        />
                    </TabsContent>
                </Tabs>
            ) : (
                detailGrid
            )}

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
                    router.delete(`${attachmentsBaseUrl}/${document.id}/attachments/${pendingAttachment.id}`, {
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
