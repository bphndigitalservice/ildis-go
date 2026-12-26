import { CircleAlertIcon, FileIcon, PlusIcon, XIcon } from 'lucide-react';

import { Alert, AlertDescription, AlertTitle } from '@/components/reui/alert';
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
    onFile,
}: {
    id: string;
    accept: string;
    maxSize: number;
    required?: boolean;
    invalid?: boolean;
    existingFileName?: string | null;
    hint: string;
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
                    'flex items-center gap-3 border border-dashed p-4 transition-colors',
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
                    {...getInputProps({ id, required: required && !selected && !existingFileName })}
                    className="sr-only"
                />
                <Button type="button" size="sm" onClick={openFileDialog}>
                    <PlusIcon data-icon="inline-start" aria-hidden />
                    Pilih berkas
                </Button>
                <div className="flex min-w-0 flex-1 items-center gap-2">
                    {selected ? (
                        <div className="group/item relative shrink-0">
                            <div
                                className="flex size-12 items-center justify-center border bg-muted"
                                title={`${selected.file.name} (${formatBytes(selected.file.size)})`}
                            >
                                <FileIcon className="size-5 text-muted-foreground" aria-hidden />
                            </div>
                            <Button
                                type="button"
                                variant="outline"
                                size="icon-sm"
                                className="absolute -end-2 -top-2 rounded-full opacity-0 transition-opacity group-hover/item:opacity-100"
                                aria-label="Hapus berkas"
                                onClick={() => removeFile(selected.id)}
                            >
                                <XIcon aria-hidden />
                            </Button>
                        </div>
                    ) : (
                        <p className="truncate text-sm text-muted-foreground">{existingFileName || hint}</p>
                    )}
                </div>
                {selected ? (
                    <p className="shrink-0 text-xs text-muted-foreground">
                        {selected.file.name} · {formatBytes(fileSize(selected.file))}
                    </p>
                ) : null}
            </div>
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
