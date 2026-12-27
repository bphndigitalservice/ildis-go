import { Link } from '@inertiajs/react';
import {
    AlertTriangleIcon,
    CheckCircle2Icon,
    ExternalLinkIcon,
    EyeOffIcon,
    MoreHorizontalIcon,
    PaperclipIcon,
    Trash2Icon,
} from 'lucide-react';

import { type DocumentRow } from '@/components/documents/index/types';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { documentPath, documentTypeLabel } from '@/lib/document-types';
import { cn } from '@/lib/utils';

function isRepealedStatus(status?: string | null): boolean {
    if (!status) return false;
    const normalized = status.toLowerCase();
    return normalized.includes('dicabut') || normalized.includes('tidak berlaku');
}

export function DocumentCatalogTable({
    rows,
    togglingId,
    onTogglePublish,
    onDelete,
}: {
    rows: DocumentRow[];
    togglingId: number | null;
    onTogglePublish: (row: DocumentRow) => void;
    onDelete: (row: DocumentRow) => void;
}) {
    return (
        <Table>
            <TableHeader>
                <TableRow className="hover:bg-transparent">
                    <TableHead className="pl-4">Dokumen</TableHead>
                    <TableHead>Nomor</TableHead>
                    <TableHead className="hidden md:table-cell">Tipe</TableHead>
                    <TableHead className="hidden text-end sm:table-cell">Tahun</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead className="pr-4 text-end">Aksi</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {rows.map((row) => {
                    const typeLabel = documentTypeLabel(row.document_type_code) ?? String(row.document_type_code);
                    const isToggling = togglingId === row.id;

                    return (
                        <TableRow key={row.id}>
                            <TableCell className="max-w-lg min-w-64 py-3 pl-4 whitespace-normal">
                                <Link
                                    href={`/admin/documents/${row.id}/edit`}
                                    className="line-clamp-2 text-sm leading-snug font-medium text-foreground underline-offset-4 hover:underline"
                                >
                                    {row.title}
                                </Link>
                                <div className="mt-1 flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-xs text-muted-foreground">
                                    <span>{row.document_type_name || typeLabel}</span>
                                    {row.teu ? (
                                        <>
                                            <span aria-hidden="true">·</span>
                                            <span className="max-w-56 truncate">{row.teu}</span>
                                        </>
                                    ) : null}
                                    <span aria-hidden="true">·</span>
                                    {row.attachment_count === 0 ? (
                                        <span className="inline-flex items-center gap-1 text-amber-700 dark:text-amber-400">
                                            <AlertTriangleIcon className="size-3 shrink-0" aria-hidden="true" />
                                            Tanpa berkas PDF
                                        </span>
                                    ) : (
                                        <span className="inline-flex items-center gap-1">
                                            <PaperclipIcon className="size-3 shrink-0" aria-hidden="true" />
                                            {row.attachment_count} berkas
                                        </span>
                                    )}
                                </div>
                            </TableCell>
                            <TableCell className="py-3 font-mono text-xs text-foreground">
                                {row.nomor || <span className="text-muted-foreground">—</span>}
                            </TableCell>
                            <TableCell className="hidden py-3 md:table-cell">
                                <Badge variant="secondary">{typeLabel}</Badge>
                            </TableCell>
                            <TableCell className="hidden py-3 text-end tabular-nums sm:table-cell">
                                {row.publication_year || <span className="text-muted-foreground">—</span>}
                            </TableCell>
                            <TableCell className="py-3">
                                <div className="flex flex-col items-start gap-1">
                                    <Badge
                                        variant="outline"
                                        className={cn(
                                            row.is_published
                                                ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
                                                : 'text-muted-foreground',
                                        )}
                                    >
                                        {row.is_published ? 'Publik' : 'Draft'}
                                    </Badge>
                                    {row.legal_status ? (
                                        <span
                                            className={cn(
                                                'text-[11px] leading-none',
                                                isRepealedStatus(row.legal_status)
                                                    ? 'text-destructive'
                                                    : 'text-muted-foreground',
                                            )}
                                        >
                                            {row.legal_status}
                                        </span>
                                    ) : null}
                                </div>
                            </TableCell>
                            <TableCell className="py-3 pr-4">
                                <div className="flex justify-end gap-1">
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        render={<Link href={`/admin/documents/${row.id}/edit`} />}
                                        nativeButton={false}
                                    >
                                        Edit
                                    </Button>
                                    <DropdownMenu>
                                        <DropdownMenuTrigger
                                            render={
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="icon-sm"
                                                    disabled={isToggling}
                                                    aria-label={`Aksi lainnya untuk ${row.title}`}
                                                />
                                            }
                                        >
                                            <MoreHorizontalIcon className="size-4" aria-hidden="true" />
                                        </DropdownMenuTrigger>
                                        <DropdownMenuContent align="end" className="w-48">
                                            <DropdownMenuItem
                                                disabled={isToggling}
                                                onClick={() => onTogglePublish(row)}
                                            >
                                                {row.is_published ? (
                                                    <>
                                                        <EyeOffIcon className="size-4" aria-hidden="true" />
                                                        Jadikan Draft
                                                    </>
                                                ) : (
                                                    <>
                                                        <CheckCircle2Icon className="size-4" aria-hidden="true" />
                                                        Publikasikan
                                                    </>
                                                )}
                                            </DropdownMenuItem>
                                            {row.is_published ? (
                                                <DropdownMenuItem
                                                    render={
                                                        <a
                                                            href={documentPath(
                                                                row.document_type_code,
                                                                row.slug,
                                                                row.id,
                                                            )}
                                                            target="_blank"
                                                            rel="noopener noreferrer"
                                                        />
                                                    }
                                                >
                                                    <ExternalLinkIcon className="size-4" aria-hidden="true" />
                                                    Lihat di portal
                                                </DropdownMenuItem>
                                            ) : null}
                                            <DropdownMenuSeparator />
                                            <DropdownMenuItem variant="destructive" onClick={() => onDelete(row)}>
                                                <Trash2Icon className="size-4" aria-hidden="true" />
                                                Hapus dokumen
                                            </DropdownMenuItem>
                                        </DropdownMenuContent>
                                    </DropdownMenu>
                                </div>
                            </TableCell>
                        </TableRow>
                    );
                })}
            </TableBody>
        </Table>
    );
}
