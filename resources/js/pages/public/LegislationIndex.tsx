import { Head, Link, router, usePage } from '@inertiajs/react';
import { LayersIcon, RotateCcwIcon, SearchIcon, SlidersHorizontalIcon } from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';

import {
    ActiveFilterChips,
    CollapsibleFilterCard,
    PublicDocumentRow,
    PublicPagination,
    type ActiveFilterChip,
    type PublicDocumentHit,
} from '@/components/PublicCatalog';
import PublicLayout from '@/components/PublicLayout';
import { PublicEmpty, PublicPageBody, PublicPageHeader, RecordList, RecordRow } from '@/components/PublicPage';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Field, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { formatDocumentTypeName } from '@/lib/public-nav';
import { cn } from '@/lib/utils';

interface ClusteredType {
    id: number;
    name: string;
    slug: string;
    count: number;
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
    result?: { items: PublicDocumentHit[]; total: number; page: number; per_page: number };
    drafts?: Draft[];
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

    const activeChips: ActiveFilterChip<'type' | 'q' | 'year'>[] = [];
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

    function removeChip(key: 'type' | 'q' | 'year') {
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
                            <CollapsibleFilterCard
                                id="puu-type-filter-list"
                                as="nav"
                                ariaLabel="Jenis dokumen pembentukan PUU"
                                title="Jenis Dokumen"
                                icon={<LayersIcon className="size-4 text-muted-foreground" aria-hidden="true" />}
                                open={mobileTypesOpen}
                                onToggle={() => setMobileTypesOpen((open) => !open)}
                                mobileBadge={
                                    activeType ? (
                                        <Badge variant="secondary" className="max-w-36 truncate">
                                            {formatDocumentTypeName(activeType.name)}
                                        </Badge>
                                    ) : null
                                }
                                desktopMeta={
                                    <span className="text-xs text-muted-foreground tabular-nums">
                                        {clusteredTypes.length} jenis
                                    </span>
                                }
                            >
                                <ul className="flex flex-col divide-y divide-border bg-background">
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
                            </CollapsibleFilterCard>
                        ) : null}

                        <CollapsibleFilterCard
                            id="puu-search-panel"
                            title="Filter Pencarian"
                            icon={<SlidersHorizontalIcon className="size-4 text-muted-foreground" aria-hidden="true" />}
                            open={mobileSearchOpen}
                            onToggle={() => setMobileSearchOpen((open) => !open)}
                            bodyClassName="p-4"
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
                        </CollapsibleFilterCard>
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

                                <ActiveFilterChips chips={activeChips} onRemove={removeChip} />
                            </div>

                            {items.length > 0 ? (
                                <>
                                    <RecordList>
                                        {items.map((item) => (
                                            <PublicDocumentRow
                                                key={item.id}
                                                item={item}
                                                formatTypeName={formatDocumentTypeName}
                                            />
                                        ))}
                                    </RecordList>

                                    <PublicPagination
                                        currentPage={currentPage}
                                        totalPages={totalPages}
                                        pageHref={(page) =>
                                            buildHref(path, {
                                                type: activeType?.slug,
                                                q: filters.q,
                                                year: filters.year,
                                                page,
                                            })
                                        }
                                    />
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
