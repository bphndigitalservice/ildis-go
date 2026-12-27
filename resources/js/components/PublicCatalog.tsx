import { Link } from '@inertiajs/react';
import { ChevronDownIcon, ChevronLeftIcon, ChevronRightIcon, MoreHorizontalIcon, XIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { DocumentStats, RecordRow } from '@/components/PublicPage';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { documentPath } from '@/lib/document-types';
import { cn } from '@/lib/utils';

export interface PublicDocumentHit {
    id: number;
    document_type_code: number;
    document_type_name?: string | null;
    title: string;
    slug?: string | null;
    publication_year?: string | null;
    regulation_number?: string | null;
    legal_status_name?: string | null;
    view_count?: number;
    download_count?: number;
}

export interface ActiveFilterChip<K extends string = string> {
    key: K;
    label: string;
    value: string;
}

export function ActiveFilterChips<K extends string>({
    chips,
    onRemove,
}: {
    chips: ActiveFilterChip<K>[];
    onRemove: (key: K) => void;
}) {
    if (chips.length === 0) return null;

    return (
        <div className="flex flex-wrap items-center gap-2" aria-label="Filter aktif">
            {chips.map((chip) => (
                <Badge key={chip.key} variant="secondary" className="gap-1.5 py-1 pr-1.5 pl-2.5 text-xs">
                    <span className="text-muted-foreground">{chip.label}:</span>
                    <span className="font-medium text-foreground">{chip.value}</span>
                    <button
                        type="button"
                        onClick={() => onRemove(chip.key)}
                        aria-label={`Hapus filter ${chip.label}`}
                        className="inline-flex size-4 items-center justify-center rounded-sm text-muted-foreground transition-colors hover:bg-background/80 hover:text-foreground"
                    >
                        <XIcon className="size-3" aria-hidden="true" />
                    </button>
                </Badge>
            ))}
        </div>
    );
}

export function PublicDocumentRow({
    item,
    formatTypeName,
}: {
    item: PublicDocumentHit;
    formatTypeName?: (name: string) => string;
}) {
    const typeName = item.document_type_name
        ? formatTypeName
            ? formatTypeName(item.document_type_name)
            : item.document_type_name
        : null;

    return (
        <RecordRow
            href={documentPath(item.document_type_code, item.slug, item.id)}
            title={item.title}
            meta={[
                typeName,
                item.regulation_number ? `No. ${item.regulation_number}` : null,
                item.publication_year ? `Tahun ${item.publication_year}` : null,
            ]
                .filter(Boolean)
                .join(' · ')}
        >
            <span className="flex flex-wrap items-center gap-3 pt-0.5">
                {item.legal_status_name ? <Badge variant="outline">{item.legal_status_name}</Badge> : null}
                <DocumentStats views={item.view_count} downloads={item.download_count} />
            </span>
        </RecordRow>
    );
}

function pageItems(current: number, total: number): Array<number | 'ellipsis'> {
    if (total <= 7) {
        return Array.from({ length: total }, (_, i) => i + 1);
    }

    const pages = new Set<number>([1, total]);
    for (let p = Math.max(2, current - 1); p <= Math.min(total - 1, current + 1); p++) {
        pages.add(p);
    }

    const sorted = [...pages].sort((a, b) => a - b);
    const items: Array<number | 'ellipsis'> = [];
    for (let i = 0; i < sorted.length; i++) {
        if (i > 0 && sorted[i] - sorted[i - 1] > 1) {
            items.push('ellipsis');
        }
        items.push(sorted[i]);
    }
    return items;
}

export function PublicPagination({
    currentPage,
    totalPages,
    pageHref,
}: {
    currentPage: number;
    totalPages: number;
    pageHref: (page: number) => string;
}) {
    if (totalPages <= 1) return null;

    return (
        <nav aria-label="Navigasi halaman" className="flex items-center justify-between gap-3 pt-2">
            {currentPage > 1 ? (
                <Button
                    variant="outline"
                    className="h-11 px-4"
                    nativeButton={false}
                    render={<Link href={pageHref(currentPage - 1)} />}
                >
                    <ChevronLeftIcon data-icon="inline-start" aria-hidden="true" />
                    Sebelumnya
                </Button>
            ) : (
                <Button type="button" variant="outline" className="h-11 px-4" disabled>
                    <ChevronLeftIcon data-icon="inline-start" aria-hidden="true" />
                    Sebelumnya
                </Button>
            )}

            <span className="text-sm text-muted-foreground tabular-nums sm:hidden">
                {currentPage} / {totalPages}
            </span>

            <ul className="hidden items-center gap-1 sm:flex">
                {pageItems(currentPage, totalPages).map((entry, idx) =>
                    entry === 'ellipsis' ? (
                        <li key={`ellipsis-${idx}`}>
                            <span
                                aria-hidden="true"
                                className="flex size-11 items-center justify-center text-muted-foreground"
                            >
                                <MoreHorizontalIcon className="size-4" />
                            </span>
                        </li>
                    ) : (
                        <li key={entry}>
                            <Button
                                variant={entry === currentPage ? 'default' : 'outline'}
                                className="h-11 min-w-11 px-3 tabular-nums"
                                nativeButton={false}
                                render={
                                    <Link
                                        href={pageHref(entry)}
                                        aria-current={entry === currentPage ? 'page' : undefined}
                                    />
                                }
                            >
                                {entry.toLocaleString('id-ID')}
                            </Button>
                        </li>
                    ),
                )}
            </ul>

            {currentPage < totalPages ? (
                <Button
                    variant="outline"
                    className="h-11 px-4"
                    nativeButton={false}
                    render={<Link href={pageHref(currentPage + 1)} />}
                >
                    Berikutnya
                    <ChevronRightIcon data-icon="inline-end" aria-hidden="true" />
                </Button>
            ) : (
                <Button type="button" variant="outline" className="h-11 px-4" disabled>
                    Berikutnya
                    <ChevronRightIcon data-icon="inline-end" aria-hidden="true" />
                </Button>
            )}
        </nav>
    );
}

export function CollapsibleFilterCard({
    id,
    title,
    icon,
    open,
    onToggle,
    mobileBadge,
    desktopMeta,
    as = 'div',
    ariaLabel,
    bodyClassName,
    children,
}: {
    id: string;
    title: string;
    icon: ReactNode;
    open: boolean;
    onToggle: () => void;
    mobileBadge?: ReactNode;
    desktopMeta?: ReactNode;
    as?: 'div' | 'nav';
    ariaLabel?: string;
    bodyClassName?: string;
    children: ReactNode;
}) {
    const Wrapper = as;
    return (
        <Wrapper aria-label={ariaLabel} className="border border-border bg-card">
            <div className="border-b border-border px-4 py-3">
                <button
                    type="button"
                    onClick={onToggle}
                    aria-expanded={open}
                    aria-controls={id}
                    className="flex w-full items-center justify-between gap-2 text-left lg:hidden"
                >
                    <span className="flex items-center gap-2 text-sm font-medium text-foreground">
                        {icon}
                        {title}
                        {mobileBadge}
                    </span>
                    <ChevronDownIcon
                        className={cn('size-4 text-muted-foreground transition-transform', open && 'rotate-180')}
                        aria-hidden="true"
                    />
                </button>
                <div className="hidden items-center justify-between gap-2 lg:flex">
                    <span className="flex items-center gap-2 text-sm font-medium text-foreground">
                        {icon}
                        {title}
                    </span>
                    {desktopMeta}
                </div>
            </div>
            <div id={id} className={cn(open ? 'block' : 'hidden lg:block', bodyClassName)}>
                {children}
            </div>
        </Wrapper>
    );
}
