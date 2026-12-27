import { Link, router, useForm } from '@inertiajs/react';
import {
    AlertCircleIcon,
    DownloadIcon,
    ExternalLinkIcon,
    FileTextIcon,
    InfoIcon,
    PlusIcon,
    Trash2Icon,
} from 'lucide-react';
import { type FormEvent, useCallback, useEffect, useRef, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { DocumentFileDrop } from '@/components/DocumentFileDrop';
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
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { DOCUMENT_TYPES, documentPath } from '@/lib/document-types';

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

const fieldErrorLabels: Record<string, string> = {
    document_type_code: 'Tipe Dokumen',
    document_type_id: 'Jenis / Bentuk Dokumen',
    regulation_number: 'Nomor',
    publication_year: 'Tahun',
    title: 'Judul',
    enacted_date: 'Tanggal Penetapan / Putusan',
    publication_place: 'Tempat Penetapan / Terbit',
    publisher: 'Penerbit',
    acquisition_source: 'Sumber Perolehan',
    source: 'Sumber',
    language_id: 'Bahasa',
    legal_status: 'Status Peraturan',
    file: 'Berkas Dokumen Hukum',
    abstract_file: 'Berkas Abstrak',
    cover_file: 'Gambar Sampul',
};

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

    const [activeTab, setActiveTab] = useState<'detail' | 'relations' | 'statuses'>('detail');
    const [pendingAttachment, setPendingAttachment] = useState<Attachment | null>(null);
    const [deletingAttachment, setDeletingAttachment] = useState(false);
    const [uploadDropKey, setUploadDropKey] = useState(0);
    const submittingRef = useRef(false);
    const errorSummaryRef = useRef<HTMLDivElement | null>(null);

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

    // Sync server legal_status updates (e.g. from Relasi Perubahan) only if not locally edited.
    useEffect(() => {
        if (prevServerLegalStatusRef.current !== serverLegalStatus) {
            const wasUntouched = form.data.legal_status === prevServerLegalStatusRef.current;
            prevServerLegalStatusRef.current = serverLegalStatus;
            if (wasUntouched) {
                form.setData('legal_status', serverLegalStatus);
            }
        }
    }, [serverLegalStatus, form]);

    // Guard unsaved edits on browser close/reload and Inertia navigation.
    useEffect(() => {
        const handleBeforeUnload = (e: BeforeUnloadEvent) => {
            if (form.isDirty && !submittingRef.current) {
                e.preventDefault();
                e.returnValue = '';
            }
        };
        window.addEventListener('beforeunload', handleBeforeUnload);
        const removeRouterGuard = router.on('before', (event) => {
            if (submittingRef.current || !form.isDirty) return;
            if (event.detail.visit.method !== 'get') return;
            if (!window.confirm('Ada perubahan dokumen yang belum disimpan. Yakin ingin meninggalkan halaman ini?')) {
                event.preventDefault();
            }
        });
        return () => {
            window.removeEventListener('beforeunload', handleBeforeUnload);
            removeRouterGuard();
        };
    }, [form.isDirty]);

    const uploadForm = useForm<{ title: string; file: File | null }>({
        title: '',
        file: null,
    });

    const submitWithMode = useCallback(
        (afterSave: 'edit' | 'new') => {
            submittingRef.current = true;
            if (isEdit && document) {
                form.put(`${attachmentsBaseUrl}/${document.id}`, {
                    forceFormData: true,
                    onError: () => {
                        setActiveTab('detail');
                        window.setTimeout(() => errorSummaryRef.current?.focus(), 50);
                    },
                    onFinish: () => {
                        submittingRef.current = false;
                    },
                });
                return;
            }
            form.transform((data) => ({ ...data, after_save: afterSave }));
            form.post(createSubmitUrl, {
                forceFormData: true,
                onError: () => {
                    window.setTimeout(() => errorSummaryRef.current?.focus(), 50);
                },
                onFinish: () => {
                    form.transform((data) => data);
                    submittingRef.current = false;
                },
            });
        },
        [isEdit, document, attachmentsBaseUrl, createSubmitUrl, form],
    );

    function submitDocument(e: FormEvent) {
        e.preventDefault();
        submitWithMode('edit');
    }

    // Cmd/Ctrl+S shortcut when working on Detail Dokumen.
    useEffect(() => {
        const onKeyDown = (e: KeyboardEvent) => {
            if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
                if (activeTab !== 'detail' || form.processing) return;
                if (window.document.querySelector('[role="dialog"], [role="alertdialog"]')) return;
                e.preventDefault();
                submitWithMode('edit');
            }
        };
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [activeTab, form.processing, submitWithMode]);

    function submitAttachment(e: FormEvent) {
        e.preventDefault();
        if (!document) return;
        submittingRef.current = true;
        uploadForm.post(`${attachmentsBaseUrl}/${document.id}/attachments`, {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                uploadForm.reset();
                setUploadDropKey((k) => k + 1);
            },
            onFinish: () => {
                submittingRef.current = false;
            },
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

    const errorEntries = Object.entries(form.errors).filter(([, msg]) => Boolean(msg));
    const typeLabel =
        DOCUMENT_TYPES.find((t) => t.code === (document?.document_type_code ?? form.data.document_type_code))?.label ??
        'Dokumen';

    const filesCard = (
        <Card>
            <CardHeader>
                <CardTitle>Berkas Dokumen</CardTitle>
                <CardDescription>
                    {isEdit && attachments.length > 0
                        ? 'Kelola berkas utama, abstrak, sampul, dan lampiran tambahan.'
                        : 'Berkas PDF dokumen hukum wajib diunggah (Maks. 16 MB).'}
                </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-6">
                {isEdit && document ? (
                    <div className="flex flex-col gap-3 rounded-md border bg-muted/20 p-4">
                        <div className="flex items-center justify-between gap-2">
                            <span className="text-xs font-medium text-foreground">
                                Berkas Terlampir ({attachments.length})
                            </span>
                            {attachments.length <= 1 ? (
                                <span className="text-xs text-muted-foreground">
                                    Minimal satu berkas utama wajib tersedia.
                                </span>
                            ) : null}
                        </div>

                        {attachments.length > 0 ? (
                            <ul className="flex flex-col divide-y divide-border rounded-md border bg-background">
                                {attachments.map((att, index) => {
                                    const isPrimary = index === 0;
                                    const cannotDelete = attachments.length <= 1;
                                    return (
                                        <li
                                            key={att.id}
                                            className="flex flex-wrap items-center justify-between gap-2 px-3 py-2 text-xs"
                                        >
                                            <div className="flex min-w-0 flex-1 items-center gap-2">
                                                <FileTextIcon className="size-4 shrink-0 text-muted-foreground" />
                                                <span className="truncate font-medium" title={att.title}>
                                                    {att.title}
                                                </span>
                                                {isPrimary ? (
                                                    <Badge variant="secondary" className="shrink-0 text-[11px]">
                                                        Berkas Utama
                                                    </Badge>
                                                ) : null}
                                            </div>
                                            <div className="flex items-center gap-1">
                                                {att.file_path ? (
                                                    <Button
                                                        type="button"
                                                        variant="ghost"
                                                        size="sm"
                                                        render={
                                                            <a
                                                                href={`/common/dokumen/${encodeURIComponent(att.file_path)}`}
                                                                target="_blank"
                                                                rel="noopener noreferrer"
                                                            />
                                                        }
                                                        nativeButton={false}
                                                    >
                                                        <DownloadIcon data-icon="inline-start" aria-hidden />
                                                        Lihat
                                                        <span className="sr-only">(membuka tab baru)</span>
                                                    </Button>
                                                ) : null}
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="icon-sm"
                                                    disabled={cannotDelete}
                                                    title={
                                                        cannotDelete
                                                            ? 'Minimal satu berkas utama wajib ada.'
                                                            : `Hapus ${att.title}`
                                                    }
                                                    aria-label={`Hapus lampiran ${att.title}`}
                                                    onClick={() => setPendingAttachment(att)}
                                                >
                                                    <Trash2Icon className="text-destructive" />
                                                </Button>
                                            </div>
                                        </li>
                                    );
                                })}
                            </ul>
                        ) : (
                            <p className="text-xs text-muted-foreground">
                                Belum ada lampiran. Unggah berkas dokumen hukum di bawah.
                            </p>
                        )}
                    </div>
                ) : null}

                <DocumentFormFields {...fieldProps} part="files" />
            </CardContent>
        </Card>
    );

    const detailGrid = (
        <div className="flex flex-col gap-6">
            {errorEntries.length > 0 ? (
                <Alert ref={errorSummaryRef} variant="destructive" tabIndex={-1} role="alert">
                    <AlertCircleIcon />
                    <AlertTitle>Periksa {errorEntries.length} isian yang belum valid</AlertTitle>
                    <AlertDescription>
                        <ul className="mt-1 flex list-disc flex-col gap-0.5 pl-4">
                            {errorEntries.map(([key, message]) => (
                                <li key={key}>
                                    <button
                                        type="button"
                                        className="underline underline-offset-2 hover:opacity-80"
                                        onClick={() => {
                                            const el = window.document.getElementById(`document-${key}`);
                                            el?.scrollIntoView({ behavior: 'smooth', block: 'center' });
                                            el?.focus();
                                        }}
                                    >
                                        {fieldErrorLabels[key] ?? key}
                                    </button>
                                    : {message}
                                </li>
                            ))}
                        </ul>
                    </AlertDescription>
                </Alert>
            ) : null}

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                <form
                    id="document-form"
                    noValidate
                    onSubmit={submitDocument}
                    className="flex flex-col gap-6 lg:col-span-2"
                >
                    <Card>
                        <CardHeader>
                            <CardTitle>Data Utama</CardTitle>
                            <CardDescription>Identitas hukum, penetapan, dan metadata katalog JDIH.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <DocumentFormFields {...fieldProps} part="meta" />
                        </CardContent>
                    </Card>

                    {!isEdit ? filesCard : null}
                </form>

                <div className="flex flex-col gap-6">
                    <Card>
                        <CardHeader>
                            <CardTitle>Publikasi</CardTitle>
                            <CardDescription>
                                Kontrol visibilitas dokumen dan berkas pada portal publik JDIH.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <DocumentFormFields {...fieldProps} part="publish" />
                        </CardContent>
                    </Card>

                    {!isEdit ? (
                        <Alert>
                            <InfoIcon />
                            <AlertTitle>Tahap selanjutnya setelah disimpan</AlertTitle>
                            <AlertDescription>
                                Simpan dokumen terlebih dahulu untuk menambahkan lampiran tambahan, Relasi Dokumen, dan
                                Relasi Perubahan.
                            </AlertDescription>
                        </Alert>
                    ) : (
                        <Card>
                            <CardHeader>
                                <CardTitle>Tambah Lampiran Tambahan</CardTitle>
                                <CardDescription>
                                    Tambahkan salinan, terjemahan, atau lampiran PDF lain tanpa mengganti berkas utama.
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <form noValidate onSubmit={submitAttachment}>
                                    <FieldGroup>
                                        <Field data-invalid={uploadForm.errors.title ? true : undefined}>
                                            <FieldLabel htmlFor="attachment_title">Judul Lampiran</FieldLabel>
                                            <Input
                                                id="attachment_title"
                                                type="text"
                                                placeholder="Misal: Lampiran I - Peta Wilayah"
                                                value={uploadForm.data.title}
                                                onChange={(e) => uploadForm.setData('title', e.target.value)}
                                                aria-invalid={uploadForm.errors.title ? true : undefined}
                                            />
                                            {uploadForm.errors.title ? (
                                                <FieldError>{uploadForm.errors.title}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={uploadForm.errors.file ? true : undefined}>
                                            <FieldLabel htmlFor="attachment_file">Berkas PDF (Maks. 16 MB)</FieldLabel>
                                            <DocumentFileDrop
                                                key={uploadDropKey}
                                                id="attachment_file"
                                                accept="application/pdf,.pdf"
                                                maxSize={16 * 1024 * 1024}
                                                invalid={Boolean(uploadForm.errors.file)}
                                                label="Lampiran Tambahan"
                                                hint="PDF maksimal 16 MB."
                                                pickLabel="Pilih berkas PDF"
                                                onFile={(file) => uploadForm.setData('file', file)}
                                            />
                                            {uploadForm.errors.file ? (
                                                <FieldError>{uploadForm.errors.file}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Button type="submit" size="sm" disabled={uploadForm.processing}>
                                            {uploadForm.processing ? (
                                                <Spinner data-icon="inline-start" />
                                            ) : (
                                                <PlusIcon data-icon="inline-start" aria-hidden />
                                            )}
                                            Unggah Lampiran
                                        </Button>
                                    </FieldGroup>
                                </form>
                            </CardContent>
                        </Card>
                    )}
                </div>
            </div>

            {isEdit ? filesCard : null}

            <div className="sticky bottom-3 z-20 flex flex-wrap items-center justify-between gap-3 rounded-md border bg-background/95 px-4 py-3 shadow-sm backdrop-blur">
                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                    {form.isDirty ? (
                        <Badge variant="outline" className="border-amber-500/40 bg-amber-500/10 text-amber-700">
                            Ada perubahan belum disimpan
                        </Badge>
                    ) : (
                        <span>Tekan Cmd/Ctrl + S untuk menyimpan cepat.</span>
                    )}
                </div>
                <div className="flex flex-wrap items-center gap-2">
                    <Button variant="outline" size="sm" render={<Link href={backHref} />} nativeButton={false}>
                        Kembali
                    </Button>
                    {!isEdit ? (
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={form.processing}
                            onClick={() => submitWithMode('new')}
                        >
                            Simpan &amp; Tambah Baru
                        </Button>
                    ) : null}
                    <Button type="submit" form="document-form" size="sm" disabled={form.processing}>
                        {form.processing ? <Spinner data-icon="inline-start" /> : null}
                        {isEdit ? 'Simpan Perubahan' : 'Simpan Dokumen'}
                    </Button>
                </div>
            </div>
        </div>
    );

    return (
        <AdminLayout
            title={isEdit ? `Edit ${typeLabel} #${document?.id}` : createTitle}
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
                            <ExternalLinkIcon data-icon="inline-start" aria-hidden />
                            Lihat di portal
                            <span className="sr-only">(membuka tab baru)</span>
                        </Button>
                    ) : null}
                    {!isEdit || activeTab === 'detail' ? (
                        <Button type="submit" form="document-form" disabled={form.processing}>
                            {form.processing ? <Spinner data-icon="inline-start" /> : null}
                            {isEdit ? 'Simpan Perubahan' : 'Simpan Dokumen'}
                        </Button>
                    ) : null}
                </>
            }
        >
            {isEdit && document ? (
                <div className="flex flex-col gap-5">
                    <div className="flex flex-wrap items-start justify-between gap-3 rounded-md border bg-muted/20 px-4 py-3">
                        <p className="min-w-0 flex-1 text-sm font-medium leading-snug text-foreground">
                            {document.title}
                        </p>
                        <div className="flex shrink-0 flex-wrap items-center gap-1.5">
                            <Badge variant={document.is_published ? 'default' : 'secondary'}>
                                {document.is_published ? 'Terbit' : 'Draft'}
                            </Badge>
                            {serverLegalStatus ? (
                                <Badge
                                    variant={
                                        serverLegalStatus.toLowerCase().includes('tidak') ? 'destructive' : 'outline'
                                    }
                                >
                                    {serverLegalStatus}
                                </Badge>
                            ) : null}
                        </div>
                    </div>

                    <Tabs
                        value={activeTab}
                        onValueChange={(val) => setActiveTab((val as 'detail' | 'relations' | 'statuses') ?? 'detail')}
                        className="gap-6"
                    >
                        <TabsList variant="line">
                            <TabsTrigger value="detail">
                                Detail Dokumen
                                {errorEntries.length > 0 ? (
                                    <Badge variant="destructive" className="h-5 px-1.5 text-xs">
                                        {errorEntries.length}
                                    </Badge>
                                ) : null}
                            </TabsTrigger>
                            <TabsTrigger value="relations">
                                Relasi Dokumen
                                {document_relations.length > 0 ? (
                                    <Badge variant="secondary" className="h-5 px-1.5 text-xs">
                                        {document_relations.length}
                                    </Badge>
                                ) : null}
                            </TabsTrigger>
                            <TabsTrigger value="statuses">
                                Relasi Perubahan
                                {document_statuses.length > 0 ? (
                                    <Badge variant="secondary" className="h-5 px-1.5 text-xs">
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
                </div>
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
                        preserveScroll: true,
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
