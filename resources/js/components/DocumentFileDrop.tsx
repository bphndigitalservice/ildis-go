import { CircleAlertIcon, FileIcon, PlusIcon, XIcon } from 'lucide-react';

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { formatBytes, useFileUpload, type FileMetadata } from '@/hooks/use-file-upload';
import { cn } from '@/lib/utils';

export function DocumentFileDrop({
    id,
    accept,
    maxSize,
    required,
    invalid,
    existingFileName,
    hint,
    pickLabel = 'Pilih berkas',
    label,
    describedBy,
    onFile,
}: {
    id: string;
    accept: string;
    maxSize: number;
    required?: boolean;
    invalid?: boolean;
    existingFileName?: string | null;
    hint: string;
    pickLabel?: string;
    /** Names the pick button when several drop zones share a page. */
    label?: string;
    describedBy?: string;
    onFile: (file: File | null) => void;
}) {
    const [
        { files, isDragging, errors },
        { removeFile, handleDragEnter, handleDragLeave, handleDragOver, handleDrop, openFileDialog, getInputProps },
    ] = useFileUpload({
        maxSize,
        accept,
        multiple: false,
        onFilesChange: (next) => {
            const picked = next[0]?.file;
            onFile(picked instanceof File ? picked : null);
        },
    });

    const selected = files[0];

    return (
        <div className="flex w-full flex-col gap-3">
            <div
                className={cn(
                    'flex flex-wrap items-center gap-3 border border-dashed p-4 transition-colors focus-within:border-ring',
                    isDragging
                        ? 'border-primary bg-primary/5'
                        : 'border-muted-foreground/25 hover:border-muted-foreground/50',
                    invalid ? 'border-destructive' : null,
                )}
                onDragEnter={handleDragEnter}
                onDragLeave={handleDragLeave}
                onDragOver={handleDragOver}
                onDrop={handleDrop}
            >
                <input
                    {...getInputProps({ id: `${id}-input`, required: required && !selected && !existingFileName })}
                    className="sr-only"
                    tabIndex={-1}
                    aria-hidden="true"
                />
                <Button
                    id={id}
                    type="button"
                    variant="outline"
                    className="h-11 md:h-7"
                    aria-label={label ? `${pickLabel}: ${label}` : undefined}
                    aria-invalid={invalid ? true : undefined}
                    aria-describedby={describedBy}
                    onClick={openFileDialog}
                >
                    <PlusIcon data-icon="inline-start" aria-hidden />
                    {pickLabel}
                </Button>
                <div className="flex min-w-0 flex-1 items-center gap-2">
                    {selected ? (
                        <div className="group/item relative shrink-0">
                            <div
                                className="flex size-12 items-center justify-center border bg-muted"
                                title={`${selected.file.name} (${formatBytes(selected.file.size)})`}
                            >
                                {selected.preview && selected.file.type.startsWith('image/') ? (
                                    <img src={selected.preview} alt="" className="size-full object-contain" />
                                ) : (
                                    <FileIcon className="size-5 text-muted-foreground" aria-hidden />
                                )}
                            </div>
                            <Button
                                type="button"
                                variant="outline"
                                size="icon-sm"
                                className="absolute -end-2 -top-2 rounded-full"
                                aria-label={label ? `Hapus ${label}` : 'Hapus berkas'}
                                onClick={() => removeFile(selected.id)}
                            >
                                <XIcon aria-hidden />
                            </Button>
                        </div>
                    ) : (
                        <p className="min-w-0 text-sm wrap-anywhere text-muted-foreground">
                            {existingFileName ? `Berkas saat ini: ${existingFileName}` : hint}
                        </p>
                    )}
                </div>
                {selected ? (
                    <p className="min-w-0 text-xs wrap-anywhere text-muted-foreground">
                        {selected.file.name} · {formatBytes(fileSize(selected.file))}
                    </p>
                ) : null}
            </div>
            {selected || existingFileName ? <p className="text-xs text-muted-foreground">{hint}</p> : null}
            {errors.length > 0 ? (
                <Alert variant="destructive">
                    <CircleAlertIcon />
                    <AlertTitle>Berkas ditolak</AlertTitle>
                    <AlertDescription>
                        {errors.map((error) => (
                            <p key={error}>{error}</p>
                        ))}
                    </AlertDescription>
                </Alert>
            ) : null}
        </div>
    );
}

function fileSize(file: File | FileMetadata): number {
    return file.size;
}
