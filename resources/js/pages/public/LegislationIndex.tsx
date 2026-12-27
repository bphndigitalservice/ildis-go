import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    ChevronDownIcon,
    ChevronLeftIcon,
    ChevronRightIcon,
    LayersIcon,
    MoreHorizontalIcon,
    RotateCcwIcon,
    SearchIcon,
    SlidersHorizontalIcon,
    XIcon,
} from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';

import PublicLayout from '@/components/PublicLayout';
import {
    DocumentStats,
    PublicEmpty,
    PublicPageBody,
    PublicPageHeader,
    RecordList,
    RecordRow,
} from '@/components/PublicPage';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Field, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { documentPath } from '@/lib/document-types';
import { formatDocumentTypeName } from '@/lib/public-nav';
import { cn } from '@/lib/utils';

interface ClusteredType {
    id: number;
    name: string;
    slug: string;
    count: number;
}

interface DocumentHit {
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

interface Draft {
    id: number;
    title: string;
    slug?: string | null;
    year?: string | null;
    summary?: string | null;
}

interface Filters {
    q?: string;
    type?: string;
    type_id?: number;
    year?: string;
}

interface Props {
    clusteredTypes?: ClusteredType[];
    totalClusterCount?: number;
    activeType?: ClusteredType | null;
    filters?: Filters;
    result?: { items: DocumentHit[]; total: number; page: number; per_page: number };
    drafts?: Draft[];
}

interface ActiveChip {
    key: 'type' | 'q' | 'year';
    label: string;
    value: string;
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

function buildHref(path: string, params: { type?: string; q?: string; year?: string; page?: number }) {
    const search = new URLSearchParams();
    if (params.type) search.set('type', params.type);
    if (params.q) search.set('q', params.q);
    if (params.year) search.set('year', params.year);
    if (params.page && params.page > 1) search.set('page', String(params.page));
    const qs = search.toString();
    return qs ? `${path}?${qs}` : path;
}

export default function LegislationIndex({
    clusteredTypes = [],
    totalClusterCount = 0,
    activeType = null,
    filters = {},
    result = { items: [], total: 0, page: 1, per_page: 20 },
    drafts = [],
}: Props) {
    const url = usePage().url;
    const [path] = url.split(/[?#]/);

    const [q, setQ] = useState(filters.q ?? '');
    const [year, setYear] = useState(filters.year ?? '');

    useEffect(() => {
        setQ(filters.q ?? '');
        setYear(filters.year ?? '');
    }, [filters.q, filters.year]);

    const activeChips: ActiveChip[] = [];
    if (activeType) {
        activeChips.push({ key: 'type', label: 'Jenis', value: formatDocumentTypeName(activeType.name) });
    }
    if (filters.q) {
        activeChips.push({ key: 'q', label: 'Kata kunci', value: filters.q });
    }
    if (filters.year) {
        activeChips.push({ key: 'year', label: 'Tahun', value: filters.year });
    }

    const filtered = activeChips.length > 0;
    const [mobileTypesOpen, setMobileTypesOpen] = useState(Boolean(activeType));
    const [mobileSearchOpen, setMobileSearchOpen] = useState(Boolean(filters.q || filters.year));

    const items = result.items ?? [];
    const perPage = Math.max(1, result.per_page || 20);
    const totalPages = Math.max(1, Math.ceil(result.total / perPage));
    const currentPage = Math.min(Math.max(1, result.page || 1), totalPages);

    function handleSearchSubmit(e: FormEvent) {
        e.preventDefault();
        const params: Record<string, string> = {};
        if (activeType?.slug) params.type = activeType.slug;
        if (q.trim()) params.q = q.trim();
        if (year.trim()) params.year = year.trim();
        router.get(path, params);
    }

    function removeChip(key: ActiveChip['key']) {
        const params: Record<string, string> = {};
        if (key !== 'type' && activeType?.slug) params.type = activeType.slug;
        if (key !== 'q' && filters.q) params.q = filters.q;
        if (key !== 'year' && filters.year) params.year = filters.year;
        router.get(path, params);
    }

    const pageTitle = activeType ? `${formatDocumentTypeName(activeType.name)} — Pembentukan PUU` : 'Pembentukan PUU';

    return (
        <PublicLayout>
            <Head title={pageTitle} />
            <PublicPageHeader
                title="Pembentukan Peraturan Perundang-undangan"
                description="Telusuri naskah akademik, penelitian hukum, pengkajian, analisis dan evaluasi, rancangan peraturan, serta dokumen pembentukan PUU lainnya."
            />

            <PublicPageBody className="md:py-10">
                <div className="grid grid-cols-1 gap-8 lg:grid-cols-[18.5rem_minmax(0,1fr)] lg:items-start">
                    <aside
                        aria-label="Filter dokumen pembentukan PUU"
                        className="flex flex-col gap-6 lg:sticky lg:top-24"
                    >
                        {clusteredTypes.length > 0 ? (
                            <nav aria-label="Jenis dokumen pembentukan PUU" className="border border-border bg-card">
                                <div className="border-b border-border px-4 py-3">
                                    <button
                                        type="button"
                                        onClick={() => setMobileTypesOpen((open) => !open)}
                                        aria-expanded={mobileTypesOpen}
                                        aria-controls="puu-type-filter-list"
                                        className="flex w-full items-center justify-between gap-2 text-left lg:hidden"
                                    >
                                        <span className="flex items-center gap-2 text-sm font-medium text-foreground">
                                            <LayersIcon className="size-4 text-muted-foreground" aria-hidden="true" />
                                            Jenis Dokumen
                                            {activeType ? (
                                                <Badge variant="secondary" className="max-w-36 truncate">
                                                    {formatDocumentTypeName(activeType.name)}
                                                </Badge>
                                            ) : null}
                                        </span>
                                        <ChevronDownIcon
                                            className={cn(
                                                'size-4 text-muted-foreground transition-transform',
                                                mobileTypesOpen && 'rotate-180',
                                            )}
                                            aria-hidden="true"
                                        />
                                    </button>
                                    <div className="hidden items-center justify-between gap-2 lg:flex">
                                        <span className="flex items-center gap-2 text-sm font-medium text-foreground">
                                            <LayersIcon className="size-4 text-muted-foreground" aria-hidden="true" />
                                            Jenis Dokumen
                                        </span>
                                        <span className="text-xs text-muted-foreground tabular-nums">
                                            {clusteredTypes.length} jenis
                                        </span>
                                    </div>
                                </div>

                                <ul
                                    id="puu-type-filter-list"
                                    className={cn(
                                        'flex flex-col divide-y divide-border bg-background',
                                        mobileTypesOpen ? 'flex' : 'hidden lg:flex',
                                    )}
                                >
                                    <li>
                                        <Link
                                            href={buildHref(path, { q: filters.q, year: filters.year })}
                                            aria-current={!activeType ? 'true' : undefined}
                                            className={cn(
                                                'flex min-h-11 items-center justify-between gap-3 px-4 py-2.5 text-sm transition-colors hover:bg-muted/60',
                                                !activeType
                                                    ? 'bg-muted font-medium text-foreground shadow-[inset_2px_0_0_0_var(--foreground)]'
                                                    : 'text-muted-foreground hover:text-foreground',
                                            )}
                                        >
                                            <span className="min-w-0 break-words">Semua Jenis</span>
                                            <span className="shrink-0 text-xs tabular-nums">
                                                {totalClusterCount.toLocaleString('id-ID')}
                                            </span>
                                        </Link>
                                    </li>
                                    {clusteredTypes.map((type) => {
                                        const isActive = activeType?.id === type.id;
                                        return (
                                            <li key={type.id}>
                                                <Link
                                                    href={buildHref(path, {
                                                        type: type.slug,
                                                        q: filters.q,
                                                        year: filters.year,
                                                    })}
                                                    aria-current={isActive ? 'true' : undefined}
                                                    className={cn(
                                                        'flex min-h-11 items-center justify-between gap-3 px-4 py-2.5 text-sm transition-colors hover:bg-muted/60',
                                                        isActive
                                                            ? 'bg-muted font-medium text-foreground shadow-[inset_2px_0_0_0_var(--foreground)]'
                                                            : 'text-muted-foreground hover:text-foreground',
                                                    )}
                                                >
                                                    <span className="min-w-0 break-words">
                                                        {formatDocumentTypeName(type.name)}
                                                    </span>
                                                    <span className="shrink-0 text-xs tabular-nums">
                                                        {type.count.toLocaleString('id-ID')}
                                                    </span>
                                                </Link>
                                            </li>
                                        );
                                    })}
                                </ul>
                            </nav>
                        ) : null}

                        <div className="border border-border bg-card">
                            <div className="border-b border-border px-4 py-3">
                                <button
                                    type="button"
                                    onClick={() => setMobileSearchOpen((open) => !open)}
                                    aria-expanded={mobileSearchOpen}
                                    aria-controls="puu-search-panel"
                                    className="flex w-full items-center justify-between gap-2 text-left lg:hidden"
                                >
                                    <span className="flex items-center gap-2 text-sm font-medium text-foreground">
                                        <SlidersHorizontalIcon
                                            className="size-4 text-muted-foreground"
                                            aria-hidden="true"
                                        />
                                        Filter Pencarian
                                    </span>
                                    <ChevronDownIcon
                                        className={cn(
                                            'size-4 text-muted-foreground transition-transform',
                                            mobileSearchOpen && 'rotate-180',
                                        )}
                                        aria-hidden="true"
                                    />
                                </button>
                                <div className="hidden items-center justify-between gap-2 lg:flex">
                                    <span className="flex items-center gap-2 text-sm font-medium text-foreground">
                                        <SlidersHorizontalIcon
                                            className="size-4 text-muted-foreground"
                                            aria-hidden="true"
                                        />
                                        Filter Pencarian
                                    </span>
                                </div>
                            </div>

                            <div
                                id="puu-search-panel"
                                className={cn('p-4', mobileSearchOpen ? 'block' : 'hidden lg:block')}
                            >
                                <form onSubmit={handleSearchSubmit} role="search" className="flex flex-col gap-4">
                                    <Field>
                                        <FieldLabel htmlFor="puu-q">Kata kunci</FieldLabel>
                                        <Input
                                            id="puu-q"
                                            name="q"
                                            type="search"
                                            value={q}
                                            onChange={(e) => setQ(e.target.value)}
                                            placeholder="Judul atau subjek..."
                                            className="bg-background"
                                        />
                                    </Field>
                                    <Field>
                                        <FieldLabel htmlFor="puu-year">Tahun</FieldLabel>
                                        <Input
                                            id="puu-year"
                                            name="year"
                                            inputMode="numeric"
                                            value={year}
                                            onChange={(e) => setYear(e.target.value)}
                                            placeholder="Semua tahun"
                                            className="bg-background"
                                        />
                                    </Field>
                                    <div className="flex flex-col gap-2 pt-1">
                                        <Button type="submit" className="h-10 w-full">
                                            <SearchIcon data-icon="inline-start" aria-hidden="true" />
                                            Terapkan filter
                                        </Button>
                                        {filtered ? (
                                            <Button
                                                variant="outline"
                                                className="h-10 w-full"
                                                nativeButton={false}
                                                render={<Link href={path} />}
                                            >
                                                <RotateCcwIcon data-icon="inline-start" aria-hidden="true" />
                                                Reset filter
                                            </Button>
                                        ) : null}
                                    </div>
                                </form>
                            </div>
                        </div>
                    </aside>

                    <section aria-label="Daftar dokumen pembentukan PUU" className="flex min-w-0 flex-col gap-8">
                        <div className="flex min-w-0 flex-col gap-6">
                            <div className="flex flex-col gap-3">
                                <div className="flex min-h-11 items-center justify-between gap-4 text-sm">
                                    <p className="text-muted-foreground">
                                        <span className="font-medium text-foreground tabular-nums">
                                            {result.total.toLocaleString('id-ID')}
                                        </span>{' '}
                                        dokumen
                                        {totalPages > 1 ? (
                                            <span className="tabular-nums">
                                                {' '}
                                                · Halaman {currentPage.toLocaleString('id-ID')} dari{' '}
                                                {totalPages.toLocaleString('id-ID')}
                                            </span>
                                        ) : null}
                                    </p>
                                    {filtered && items.length > 0 ? (
                                        <Link
                                            href={path}
                                            className="inline-flex min-h-11 items-center underline underline-offset-4"
                                        >
                                            Hapus filter
                                        </Link>
                                    ) : null}
                                </div>

                                {activeChips.length > 0 ? (
                                    <div className="flex flex-wrap items-center gap-2" aria-label="Filter aktif">
                                        {activeChips.map((chip) => (
                                            <Badge
                                                key={chip.key}
                                                variant="secondary"
                                                className="gap-1.5 py-1 pr-1.5 pl-2.5 text-xs"
                                            >
                                                <span className="text-muted-foreground">{chip.label}:</span>
                                                <span className="font-medium text-foreground">{chip.value}</span>
                                                <button
                                                    type="button"
                                                    onClick={() => removeChip(chip.key)}
                                                    aria-label={`Hapus filter ${chip.label}`}
                                                    className="inline-flex size-4 items-center justify-center rounded-sm text-muted-foreground transition-colors hover:bg-background/80 hover:text-foreground"
                                                >
                                                    <XIcon className="size-3" aria-hidden="true" />
                                                </button>
                                            </Badge>
                                        ))}
                                    </div>
                                ) : null}
                            </div>

                            {items.length > 0 ? (
                                <>
                                    <RecordList>
                                        {items.map((item) => (
                                            <RecordRow
                                                key={item.id}
                                                href={documentPath(item.document_type_code, item.slug, item.id)}
                                                title={item.title}
                                                meta={[
                                                    item.document_type_name
                                                        ? formatDocumentTypeName(item.document_type_name)
                                                        : null,
                                                    item.regulation_number ? `No. ${item.regulation_number}` : null,
                                                    item.publication_year ? `Tahun ${item.publication_year}` : null,
                                                ]
                                                    .filter(Boolean)
                                                    .join(' · ')}
                                            >
                                                <span className="flex flex-wrap items-center gap-3 pt-0.5">
                                                    {item.legal_status_name ? (
                                                        <Badge variant="outline">{item.legal_status_name}</Badge>
                                                    ) : null}
                                                    <DocumentStats
                                                        views={item.view_count}
                                                        downloads={item.download_count}
                                                    />
                                                </span>
                                            </RecordRow>
                                        ))}
                                    </RecordList>

                                    {totalPages > 1 ? (
                                        <nav
                                            aria-label="Navigasi halaman"
                                            className="flex items-center justify-between gap-3 pt-2"
                                        >
                                            {currentPage > 1 ? (
                                                <Button
                                                    variant="outline"
                                                    className="h-11 px-4"
                                                    nativeButton={false}
                                                    render={
                                                        <Link
                                                            href={buildHref(path, {
                                                                type: activeType?.slug,
                                                                q: filters.q,
                                                                year: filters.year,
                                                                page: currentPage - 1,
                                                            })}
                                                        />
                                                    }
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
                                                                        href={buildHref(path, {
                                                                            type: activeType?.slug,
                                                                            q: filters.q,
                                                                            year: filters.year,
                                                                            page: entry,
                                                                        })}
                                                                        aria-current={
                                                                            entry === currentPage ? 'page' : undefined
                                                                        }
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
                                                    render={
                                                        <Link
                                                            href={buildHref(path, {
                                                                type: activeType?.slug,
                                                                q: filters.q,
                                                                year: filters.year,
                                                                page: currentPage + 1,
                                                            })}
                                                        />
                                                    }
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
                                    ) : null}
                                </>
                            ) : drafts.length === 0 ? (
                                filtered ? (
                                    <PublicEmpty
                                        title="Tidak ada dokumen yang cocok"
                                        description="Coba pilih jenis dokumen lain atau hapus filter pencarian."
                                    >
                                        <Button
                                            variant="outline"
                                            className="h-11 px-5"
                                            nativeButton={false}
                                            render={<Link href={path} />}
                                        >
                                            Hapus filter
                                        </Button>
                                    </PublicEmpty>
                                ) : (
                                    <PublicEmpty
                                        title="Belum ada dokumen"
                                        description="Dokumen pembentukan PUU yang diterbitkan akan tampil di sini."
                                    />
                                )
                            ) : null}
                        </div>

                        {drafts.length > 0 ? (
                            <div className="flex flex-col gap-4">
                                <h2 className="text-lg font-medium tracking-tight">Rancangan Peraturan</h2>
                                <RecordList>
                                    {drafts.map((d) => (
                                        <RecordRow
                                            key={d.id}
                                            href={`/pembentukan-puu/${d.slug || d.id}`}
                                            title={d.title}
                                            meta={d.year ? `Tahun ${d.year}` : null}
                                        />
                                    ))}
                                </RecordList>
                            </div>
                        ) : null}
                    </section>
                </div>
            </PublicPageBody>
        </PublicLayout>
    );
}
