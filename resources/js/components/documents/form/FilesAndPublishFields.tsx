import { useState } from 'react';

import { DocumentFileDrop } from '@/components/DocumentFileDrop';
import { RequiredMark } from '@/components/documents/form/FormControls';
import { type DocumentFormData, type DocumentFormErrors } from '@/components/documents/form/types';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

export function DocumentFilesFields({
    data,
    errors,
    idPrefix,
    fileRequired,
    existingFileName,
    onChange,
}: {
    data: DocumentFormData;
    errors: DocumentFormErrors;
    idPrefix: string;
    fileRequired: boolean;
    existingFileName?: string | null;
    onChange: (patch: Partial<DocumentFormData>) => void;
}) {
    const isPeraturan = data.document_type_code === 1;
    const isMonografi = data.document_type_code === 2;
    const isPutusan = data.document_type_code === 4;

    return (
        <FieldGroup>
            {!isMonografi ? (
                <Field>
                    <FieldLabel htmlFor={`${idPrefix}-attachment_title`}>Judul Berkas Utama (opsional)</FieldLabel>
                    <Input
                        id={`${idPrefix}-attachment_title`}
                        type="text"
                        placeholder="Kosongkan untuk menggunakan judul dokumen"
                        value={data.attachment_title}
                        onChange={(e) => onChange({ attachment_title: e.target.value })}
                    />
                </Field>
            ) : null}

            <Field data-invalid={errors.file ? true : undefined}>
                <FieldLabel htmlFor={`${idPrefix}-file`}>
                    Berkas Dokumen Hukum
                    {fileRequired ? <RequiredMark /> : null}
                </FieldLabel>
                <DocumentFileDrop
                    id={`${idPrefix}-file`}
                    accept="application/pdf,.pdf"
                    maxSize={16 * 1024 * 1024}
                    required={fileRequired}
                    invalid={Boolean(errors.file)}
                    existingFileName={existingFileName}
                    label="Berkas Dokumen Hukum"
                    hint="PDF wajib. Letakkan berkas di sini atau pilih berkas. Maks. 16 MB."
                    pickLabel="Pilih berkas dokumen"
                    onFile={(file) => onChange({ file })}
                />
                {errors.file ? <FieldError>{errors.file}</FieldError> : null}
            </Field>

            {isPeraturan || isMonografi || isPutusan ? (
                <Field data-invalid={errors.abstract_file ? true : undefined}>
                    <FieldLabel htmlFor={`${idPrefix}-abstract_file`}>Berkas Abstrak</FieldLabel>
                    <DocumentFileDrop
                        id={`${idPrefix}-abstract_file`}
                        accept="application/pdf,.pdf"
                        maxSize={16 * 1024 * 1024}
                        invalid={Boolean(errors.abstract_file)}
                        label="Berkas Abstrak"
                        hint="PDF abstrak. Letakkan berkas di sini atau pilih berkas. Maks. 16 MB."
                        pickLabel="Pilih berkas abstrak"
                        onFile={(file) => onChange({ abstract_file: file })}
                    />
                    {errors.abstract_file ? <FieldError>{errors.abstract_file}</FieldError> : null}
                </Field>
            ) : null}

            {isMonografi ? (
                <Field data-invalid={errors.cover_file ? true : undefined}>
                    <FieldLabel htmlFor={`${idPrefix}-cover_file`}>Gambar Sampul</FieldLabel>
                    <DocumentFileDrop
                        id={`${idPrefix}-cover_file`}
                        accept="image/png,image/jpeg,image/bmp,.png,.jpg,.jpeg,.bmp"
                        maxSize={10 * 1024 * 1024}
                        invalid={Boolean(errors.cover_file)}
                        label="Gambar Sampul"
                        hint="PNG, JPG, atau BMP. Letakkan berkas di sini atau pilih berkas. Maks. 10 MB."
                        pickLabel="Pilih gambar sampul"
                        onFile={(file) => onChange({ cover_file: file })}
                    />
                    {errors.cover_file ? <FieldError>{errors.cover_file}</FieldError> : null}
                </Field>
            ) : null}
        </FieldGroup>
    );
}

export function DocumentPublishFields({
    data,
    idPrefix,
    onChange,
}: {
    data: DocumentFormData;
    idPrefix: string;
    onChange: (patch: Partial<DocumentFormData>) => void;
}) {
    const [publishConfirmOpen, setPublishConfirmOpen] = useState(false);

    return (
        <FieldGroup>
            <Field orientation="horizontal" className="items-start">
                <Checkbox
                    id={`${idPrefix}-is_published`}
                    checked={data.is_published}
                    onCheckedChange={(checked) => {
                        if (checked === true && !data.is_published) {
                            setPublishConfirmOpen(true);
                            return;
                        }
                        onChange({
                            is_published: checked === true,
                            is_featured: checked === true ? data.is_featured : false,
                        });
                    }}
                />
                <div className="flex flex-col gap-1">
                    <FieldLabel htmlFor={`${idPrefix}-is_published`} className="font-medium">
                        Publikasikan dokumen
                    </FieldLabel>
                    <FieldDescription>
                        Draft tidak tampil di portal. Jika dipublikasikan, halaman katalog dan berkas dapat diunduh
                        publik.
                    </FieldDescription>
                </div>
            </Field>
            <Field orientation="horizontal" className="items-start">
                <Checkbox
                    id={`${idPrefix}-is_featured`}
                    checked={data.is_featured}
                    disabled={!data.is_published}
                    onCheckedChange={(checked) => onChange({ is_featured: checked === true })}
                />
                <div className="flex flex-col gap-1">
                    <FieldLabel htmlFor={`${idPrefix}-is_featured`} className="font-medium">
                        Promosikan ke beranda
                    </FieldLabel>
                    <FieldDescription>Beranda hanya menampilkan dokumen yang sudah dipublikasikan.</FieldDescription>
                </div>
            </Field>
            <AlertDialog open={publishConfirmOpen} onOpenChange={setPublishConfirmOpen}>
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Publikasikan dokumen?</AlertDialogTitle>
                        <AlertDialogDescription>
                            Dokumen dan berkas akan tampil di portal publik dan dapat diunduh pengunjung. Klik Simpan
                            untuk menerapkan perubahan ini.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Batal</AlertDialogCancel>
                        <AlertDialogAction
                            onClick={() => {
                                onChange({ is_published: true });
                                setPublishConfirmOpen(false);
                            }}
                        >
                            Ya, tandai untuk dipublikasikan
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </FieldGroup>
    );
}
