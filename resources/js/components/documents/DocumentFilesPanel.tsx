import { router, useForm } from '@inertiajs/react';
import { DownloadIcon, FileTextIcon, PlusIcon, Trash2Icon } from 'lucide-react';
import { type FormEvent, type RefObject, useState } from 'react';

import { ConfirmDelete } from '@/components/ConfirmDelete';
import { DocumentFileDrop } from '@/components/DocumentFileDrop';
import { DocumentFilesFields } from '@/components/documents/form/FilesAndPublishFields';
import { type DocumentFormData, type DocumentFormErrors } from '@/components/documents/form/types';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

export interface DocumentAttachmentItem {
    id: number;
    title: string;
    file_path?: string | null;
}

export function DocumentFilesCard({
    isEdit,
    documentId,
    attachments,
    attachmentsBaseUrl,
    data,
    errors,
    idPrefix,
    onChange,
}: {
    isEdit: boolean;
    documentId?: number;
    attachments: DocumentAttachmentItem[];
    attachmentsBaseUrl: string;
    data: DocumentFormData;
    errors: DocumentFormErrors;
    idPrefix: string;
    onChange: (patch: Partial<DocumentFormData>) => void;
}) {
    const [pendingAttachment, setPendingAttachment] = useState<DocumentAttachmentItem | null>(null);
    const [deletingAttachment, setDeletingAttachment] = useState(false);

    return (
        <>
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
                    {isEdit && documentId ? (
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

                    <DocumentFilesFields
                        data={data}
                        errors={errors}
                        idPrefix={idPrefix}
                        fileRequired={!isEdit || attachments.length === 0}
                        existingFileName={attachments[0]?.title ?? null}
                        onChange={onChange}
                    />
                </CardContent>
            </Card>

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
                    if (!documentId || !pendingAttachment) return;
                    setDeletingAttachment(true);
                    router.delete(`${attachmentsBaseUrl}/${documentId}/attachments/${pendingAttachment.id}`, {
                        preserveScroll: true,
                        onFinish: () => {
                            setDeletingAttachment(false);
                            setPendingAttachment(null);
                        },
                    });
                }}
            />
        </>
    );
}

export function AttachmentUploadCard({
    documentId,
    attachmentsBaseUrl,
    submittingRef,
}: {
    documentId: number;
    attachmentsBaseUrl: string;
    submittingRef: RefObject<boolean>;
}) {
    const [uploadDropKey, setUploadDropKey] = useState(0);
    const uploadForm = useForm<{ title: string; file: File | null }>({
        title: '',
        file: null,
    });

    function submitAttachment(e: FormEvent) {
        e.preventDefault();
        submittingRef.current = true;
        uploadForm.post(`${attachmentsBaseUrl}/${documentId}/attachments`, {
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

    return (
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
                            {uploadForm.errors.title ? <FieldError>{uploadForm.errors.title}</FieldError> : null}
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
                            {uploadForm.errors.file ? <FieldError>{uploadForm.errors.file}</FieldError> : null}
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
    );
}
