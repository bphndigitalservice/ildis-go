import { Link, useForm } from '@inertiajs/react';
import { CircleAlertIcon } from 'lucide-react';
import { type ComponentProps, type FormEvent, useEffect, useRef, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { DocumentFileDrop } from '@/components/DocumentFileDrop';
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
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { WysiwygEditor } from '@/components/WysiwygEditor';
import { useUnsavedChanges } from '@/hooks/use-unsaved-changes';
import { cn } from '@/lib/utils';

type SettingKind = 'text' | 'textarea' | 'url' | 'email' | 'select' | 'image' | 'document';

interface SettingField {
    key: string;
    label: string;
    hint?: string;
    kind: SettingKind;
    value: string;
    file_url?: string;
    file_name?: string;
    accept?: string;
    options?: { value: string; label: string }[];
}

interface SettingGroup {
    id: string;
    title: string;
    description: string;
    fields: SettingField[];
}

type SettingValue = string | File | null;
type SettingsFormData = Record<string, SettingValue>;

const fileMaxSize = 10 * 1024 * 1024;
const requiredKeys: readonly string[] = ['instansi'];
const settingsBase = '/admin/cms/settings';

const inputProps: Partial<Record<SettingKind, ComponentProps<typeof Input>>> = {
    email: { type: 'email', autoComplete: 'email' },
    // Not type="url": "#" is a valid placeholder for a link that does not exist yet.
    url: { inputMode: 'url', placeholder: 'https://' },
};

function isFileField(field: SettingField): boolean {
    return field.kind === 'image' || field.kind === 'document';
}

function sectionHref(id: string): string {
    return `${settingsBase}/${id}`;
}

function initialFormData(group: SettingGroup): SettingsFormData {
    return Object.fromEntries(group.fields.map((field) => [field.key, isFileField(field) ? null : field.value]));
}

function withoutFiles(data: SettingsFormData): SettingsFormData {
    return Object.fromEntries(Object.entries(data).map(([key, value]) => [key, value instanceof File ? null : value]));
}

export default function SettingsIndex(props: { groups?: SettingGroup[]; section?: string }) {
    return <SettingsSection key={props.section ?? 'identitas'} {...props} />;
}

function SettingsSection({ groups = [], section }: { groups?: SettingGroup[]; section?: string }) {
    const current = groups.find((group) => group.id === section) ?? groups[0];
    const form = useForm<SettingsFormData>(current ? initialFormData(current) : {});
    const [saves, setSaves] = useState(0);
    const [failures, setFailures] = useState(0);
    const errorSummary = useRef<HTMLDivElement>(null);
    const currentHref = current ? sectionHref(current.id) : settingsBase;

    const unsaved = useUnsavedChanges(form.isDirty, (pathname) => pathname === currentHref);
    const failedFields = (current?.fields ?? []).filter((field) => form.errors[field.key]);

    useEffect(() => {
        if (failures > 0) {
            errorSummary.current?.focus();
        }
    }, [failures]);

    function submit(e: FormEvent) {
        e.preventDefault();
        if (!current) {
            return;
        }
        const submitted = form.data;
        form.post(sectionHref(current.id), {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                // Uploaded files are stored now; keeping them would upload them again on the next save.
                form.setData((currentData) => withoutFiles(currentData));
                form.setDefaults(withoutFiles(submitted));
                setSaves((count) => count + 1);
            },
            onError: () => setFailures((count) => count + 1),
        });
    }

    function change(key: string, value: SettingValue) {
        form.setData(key, value);
        form.clearErrors(key);
    }

    if (!current) {
        return (
            <AdminLayout title="Pengaturan" description="Belum ada bagian pengaturan yang tersedia.">
                <p className="text-sm text-muted-foreground">Pengaturan situs belum dikonfigurasi.</p>
            </AdminLayout>
        );
    }

    return (
        <AdminLayout
            title="Pengaturan"
            description="Kelola identitas, kontak, halaman profil, dan kanal resmi situs."
        >
            <div className="grid items-start gap-6 lg:grid-cols-[13.5rem_minmax(0,40rem)] lg:gap-10">
                <nav aria-label="Bagian pengaturan" className="flex flex-col gap-1">
                    {groups.map((group) => {
                        const active = group.id === current.id;
                        return (
                            <Link
                                key={group.id}
                                href={sectionHref(group.id)}
                                aria-current={active ? 'page' : undefined}
                                className={cn(
                                    'flex min-h-11 items-center rounded-none px-3 py-2 text-sm outline-none transition-colors focus-visible:ring-2 focus-visible:ring-ring md:min-h-9',
                                    active
                                        ? 'bg-muted font-medium text-foreground'
                                        : 'text-muted-foreground hover:bg-muted/70 hover:text-foreground',
                                )}
                            >
                                {group.title}
                            </Link>
                        );
                    })}
                </nav>

                <form id="site-settings" noValidate onSubmit={submit} className="flex min-w-0 flex-col gap-4">
                    {failedFields.length > 0 ? (
                        <Alert ref={errorSummary} variant="destructive" tabIndex={-1}>
                            <CircleAlertIcon aria-hidden />
                            <AlertTitle>Pengaturan belum disimpan. Perbaiki {failedFields.length} isian:</AlertTitle>
                            <AlertDescription>
                                <ul className="flex flex-col">
                                    {failedFields.map((field) => (
                                        <li key={field.key}>
                                            <a
                                                href={`#setting-${field.key}`}
                                                className="inline-flex min-h-11 items-center md:min-h-6"
                                                onClick={(e) => {
                                                    e.preventDefault();
                                                    document.getElementById(`setting-${field.key}`)?.focus();
                                                }}
                                            >
                                                {field.label}: {form.errors[field.key]}
                                            </a>
                                        </li>
                                    ))}
                                </ul>
                            </AlertDescription>
                        </Alert>
                    ) : null}

                    <Card>
                        <CardHeader>
                            <CardTitle>
                                <h2>{current.title}</h2>
                            </CardTitle>
                            <CardDescription>{current.description}</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <FieldGroup>
                                {current.fields.map((field) => (
                                    <SettingControl
                                        key={isFileField(field) ? `${field.key}-${saves}` : field.key}
                                        field={field}
                                        value={form.data[field.key]}
                                        error={form.errors[field.key]}
                                        onChange={(value) => change(field.key, value)}
                                    />
                                ))}
                            </FieldGroup>
                        </CardContent>
                        <CardFooter className="flex flex-wrap items-center gap-x-4 gap-y-2">
                            <Button type="submit" className="h-11 md:h-8" disabled={form.processing}>
                                {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                Simpan
                            </Button>
                            <p role="status" className="text-sm text-muted-foreground">
                                {saveStatus(form.processing, form.isDirty)}
                            </p>
                        </CardFooter>
                    </Card>
                </form>
            </div>

            <AlertDialog
                open={unsaved.leaving}
                onOpenChange={(open) => {
                    if (!open) {
                        unsaved.stay();
                    }
                }}
            >
                <AlertDialogContent>
                    <AlertDialogHeader>
                        <AlertDialogTitle>Tinggalkan tanpa menyimpan?</AlertDialogTitle>
                        <AlertDialogDescription>
                            Perubahan pengaturan yang belum disimpan akan hilang.
                        </AlertDialogDescription>
                    </AlertDialogHeader>
                    <AlertDialogFooter>
                        <AlertDialogCancel>Lanjut mengedit</AlertDialogCancel>
                        <AlertDialogAction variant="destructive" onClick={unsaved.leave}>
                            Buang perubahan
                        </AlertDialogAction>
                    </AlertDialogFooter>
                </AlertDialogContent>
            </AlertDialog>
        </AdminLayout>
    );
}

function saveStatus(processing: boolean, dirty: boolean): string {
    if (processing) {
        return 'Menyimpan…';
    }
    return dirty ? 'Ada perubahan yang belum disimpan.' : 'Tidak ada perubahan.';
}

function SettingControl({
    field,
    value,
    error,
    onChange,
}: {
    field: SettingField;
    value: SettingValue;
    error?: string;
    onChange: (value: SettingValue) => void;
}) {
    const id = `setting-${field.key}`;
    const labelId = `${id}-label`;
    const hintId = field.hint ? `${id}-hint` : undefined;
    const errorId = error ? `${id}-error` : undefined;
    const describedBy = [hintId, errorId].filter(Boolean).join(' ') || undefined;
    const text = typeof value === 'string' ? value : '';
    const required = requiredKeys.includes(field.key);
    const isRichText = field.kind === 'textarea';

    return (
        <Field data-invalid={error ? true : undefined}>
            <FieldLabel
                id={labelId}
                htmlFor={isRichText ? undefined : id}
                // A label only activates native controls, so focus the rich text editor by hand.
                onClick={isRichText ? () => document.getElementById(id)?.focus() : undefined}
            >
                {field.label}
                {required ? <span className="font-normal text-muted-foreground">(wajib)</span> : null}
            </FieldLabel>
            {isFileField(field) ? (
                <FileControl
                    field={field}
                    id={id}
                    describedBy={describedBy}
                    invalid={Boolean(error)}
                    onFile={onChange}
                />
            ) : isRichText ? (
                <WysiwygEditor
                    id={id}
                    labelledBy={labelId}
                    describedBy={describedBy}
                    value={text}
                    invalid={Boolean(error)}
                    onChange={onChange}
                />
            ) : field.kind === 'select' ? (
                <SelectControl
                    id={id}
                    value={text}
                    options={field.options ?? []}
                    required={required}
                    invalid={Boolean(error)}
                    describedBy={describedBy}
                    onChange={onChange}
                />
            ) : (
                <Input
                    {...inputProps[field.kind]}
                    {...(field.key === 'kontak-nomor-footer' ? { type: 'tel', autoComplete: 'tel' } : {})}
                    id={id}
                    value={text}
                    className="h-11 text-base md:h-8"
                    aria-required={required || undefined}
                    aria-invalid={error ? true : undefined}
                    aria-describedby={describedBy}
                    onChange={(e) => onChange(e.target.value)}
                />
            )}
            {field.hint ? <FieldDescription id={hintId}>{field.hint}</FieldDescription> : null}
            {error ? <FieldError id={errorId}>{error}</FieldError> : null}
        </Field>
    );
}

function SelectControl({
    id,
    value,
    options,
    required,
    invalid,
    describedBy,
    onChange,
}: {
    id: string;
    value: string;
    options: { value: string; label: string }[];
    required: boolean;
    invalid: boolean;
    describedBy?: string;
    onChange: (value: string) => void;
}) {
    const items = [{ value: '', label: '— Belum dipilih —' }, ...options];

    return (
        <Select items={items} value={value} onValueChange={(next) => onChange(next ?? '')}>
            <SelectTrigger
                id={id}
                className="h-11 w-full text-base md:h-8"
                aria-required={required || undefined}
                aria-invalid={invalid ? true : undefined}
                aria-describedby={describedBy}
            >
                <SelectValue />
            </SelectTrigger>
            <SelectContent>
                <SelectGroup>
                    {items.map((option) => (
                        <SelectItem key={option.value || 'empty'} value={option.value}>
                            {option.label}
                        </SelectItem>
                    ))}
                </SelectGroup>
            </SelectContent>
        </Select>
    );
}

function FileControl({
    field,
    id,
    describedBy,
    invalid,
    onFile,
}: {
    field: SettingField;
    id: string;
    describedBy?: string;
    invalid: boolean;
    onFile: (file: File | null) => void;
}) {
    const [missing, setMissing] = useState(false);
    const isPDF = field.file_name?.toLowerCase().endsWith('.pdf');

    return (
        <>
            {field.file_url && !isPDF && !missing ? (
                <div className="w-fit max-w-full">
                    <img
                        src={field.file_url}
                        alt={`${field.label} saat ini`}
                        className="h-16 w-auto max-w-full border border-border bg-muted object-contain p-1"
                        onError={() => setMissing(true)}
                    />
                </div>
            ) : null}
            {field.file_url && isPDF ? (
                <a
                    href={field.file_url}
                    target="_blank"
                    rel="noreferrer"
                    className="flex min-h-11 items-center text-sm wrap-anywhere underline underline-offset-4 md:min-h-6"
                >
                    Lihat {field.file_name}
                </a>
            ) : null}
            {missing ? (
                <p className="flex items-start gap-2 text-sm text-foreground">
                    <CircleAlertIcon className="mt-0.5 size-4 shrink-0" aria-hidden />
                    <span className="min-w-0 wrap-anywhere">
                        Berkas {field.file_name} tidak ditemukan di server. Unggah berkas baru.
                    </span>
                </p>
            ) : null}
            <DocumentFileDrop
                id={id}
                label={field.label}
                describedBy={describedBy}
                accept={field.accept ?? ''}
                maxSize={fileMaxSize}
                invalid={invalid}
                existingFileName={missing ? null : field.file_name}
                hint="Pilih berkas atau seret ke sini. Maksimal 10 MB."
                onFile={onFile}
            />
        </>
    );
}
