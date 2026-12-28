import { Head, Link, router, usePage } from '@inertiajs/react';
import { RotateCcwIcon, SearchIcon, SlidersHorizontalIcon } from 'lucide-react';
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
import { PublicEmpty, PublicPageBody, PublicPageHeader, RecordList } from '@/components/PublicPage';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Field, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Separator } from '@/components/ui/separator';

interface NamedOption {
    id: number;
    name: string;
    parent_name?: string;
}

function duplicateJenisNames(options: NamedOption[]): Set<string> {
    const counts = new Map<string, number>();
    for (const option of options) {
        counts.set(option.name, (counts.get(option.name) ?? 0) + 1);
    }
    const duplicates = new Set<string>();
    for (const [name, count] of counts) {
        if (count > 1) {
            duplicates.add(name);
        }
    }
    return duplicates;
}

function jenisFilterLabel(option: NamedOption, duplicates: Set<string>): string {
    if (duplicates.has(option.name) && option.parent_name) {
        return `${option.name} (${option.parent_name})`;
    }
    return option.name;
}

interface FilterOptions {
    document_types: NamedOption[];
    legal_fields: NamedOption[];
    legal_statuses: NamedOption[];
}

interface DocumentFilters {
    q?: string;
    type_id?: number;
    year?: string;
    number?: string;
    legal_field_id?: number;
    legal_status_id?: number;
    subject?: string;
    author?: string;
}

interface Props {
    heading: string;
    typeCode?: number;
    filters: DocumentFilters;
    filterOptions?: FilterOptions;
    result: { items: PublicDocumentHit[]; total: number; page: number; per_page: number };
}

function idToString(value?: number) {
    return value && value > 0 ? String(value) : '';
}

function buildFilterParams(state: {
    q: string;
    subject: string;
    author: string;
    typeId: string;
    legalFieldId: string;
    legalStatusId: string;
    number: string;
    year: string;
}): Record<string, string> {
    const params: Record<string, string> = {};
    if (state.q.trim()) params.q = state.q.trim();
    if (state.subject.trim()) params.subject = state.subject.trim();
    if (state.author.trim()) params.author = state.author.trim();
    if (state.typeId) params.type_id = state.typeId;
    if (state.legalFieldId) params.legal_field_id = state.legalFieldId;
    if (state.legalStatusId) params.legal_status_id = state.legalStatusId;
    if (state.number.trim()) params.number = state.number.trim();
    if (state.year.trim()) params.year = state.year.trim();
    return params;
}

export default function DocumentsIndex({ heading, typeCode = 0, filters, filterOptions, result }: Props) {
    const url = usePage().url;
    const [path, queryString = ''] = url.split(/[?#]/);
    const isRegulation = typeCode === 1;

    const [q, setQ] = useState(filters?.q ?? '');
    const [subject, setSubject] = useState(filters?.subject ?? '');
    const [author, setAuthor] = useState(filters?.author ?? '');
    const [typeId, setTypeId] = useState(idToString(filters?.type_id));
    const [legalFieldId, setLegalFieldId] = useState(idToString(filters?.legal_field_id));
    const [legalStatusId, setLegalStatusId] = useState(idToString(filters?.legal_status_id));
    const [number, setNumber] = useState(filters?.number ?? '');
    const [year, setYear] = useState(filters?.year ?? '');

    useEffect(() => {
        setQ(filters?.q ?? '');
        setSubject(filters?.subject ?? '');
        setAuthor(filters?.author ?? '');
        setTypeId(idToString(filters?.type_id));
        setLegalFieldId(idToString(filters?.legal_field_id));
        setLegalStatusId(idToString(filters?.legal_status_id));
        setNumber(filters?.number ?? '');
        setYear(filters?.year ?? '');
    }, [
        filters?.q,
        filters?.subject,
        filters?.author,
        filters?.type_id,
        filters?.legal_field_id,
        filters?.legal_status_id,
        filters?.number,
        filters?.year,
    ]);

    const docTypes = filterOptions?.document_types ?? [];
    const duplicateTypeNames = duplicateJenisNames(docTypes);
    const legalFields = filterOptions?.legal_fields ?? [];
    const legalStatuses = filterOptions?.legal_statuses ?? [];

    const activeChips: ActiveFilterChip<keyof DocumentFilters>[] = [];
    if (filters?.q) activeChips.push({ key: 'q', label: 'Kata kunci', value: filters.q });
    if (filters?.subject) activeChips.push({ key: 'subject', label: 'Subjek', value: filters.subject });
    if (filters?.author) activeChips.push({ key: 'author', label: 'Pengarang', value: filters.author });
    if (filters?.type_id) {
        const selected = docTypes.find((t) => t.id === filters.type_id);
        const name = selected ? jenisFilterLabel(selected, duplicateTypeNames) : `#${filters.type_id}`;
        activeChips.push({ key: 'type_id', label: 'Jenis', value: name });
    }
    if (filters?.legal_field_id) {
        const name = legalFields.find((f) => f.id === filters.legal_field_id)?.name ?? `#${filters.legal_field_id}`;
        activeChips.push({ key: 'legal_field_id', label: 'Bidang', value: name });
    }
    if (filters?.legal_status_id) {
        const name = legalStatuses.find((s) => s.id === filters.legal_status_id)?.name ?? `#${filters.legal_status_id}`;
        activeChips.push({ key: 'legal_status_id', label: 'Status', value: name });
    }
    if (filters?.number) activeChips.push({ key: 'number', label: 'Nomor', value: filters.number });
    if (filters?.year) activeChips.push({ key: 'year', label: 'Tahun', value: filters.year });

    const activeFilterCount = activeChips.length;
    const filtered = activeFilterCount > 0;
    const [mobileFiltersOpen, setMobileFiltersOpen] = useState(filtered);

    const items = result.items ?? [];
    const perPage = Math.max(1, result.per_page || 20);
    const totalPages = Math.max(1, Math.ceil(result.total / perPage));
    const currentPage = Math.min(Math.max(1, result.page || 1), totalPages);

    const typeSelectItems = [
        { value: '', label: 'Semua jenis' },
        ...docTypes.map((item) => ({ value: String(item.id), label: jenisFilterLabel(item, duplicateTypeNames) })),
    ];
    const fieldSelectItems = [
        { value: '', label: 'Semua bidang' },
        ...legalFields.map((item) => ({ value: String(item.id), label: item.name })),
    ];
    const statusSelectItems = [
        { value: '', label: 'Semua status' },
        ...legalStatuses.map((item) => ({ value: String(item.id), label: item.name })),
    ];

    function handleSimpleFilter(e: FormEvent) {
        e.preventDefault();
        const params: Record<string, string> = {};
        if (q.trim()) params.q = q.trim();
        if (year.trim()) params.year = year.trim();
        router.get(path, params);
    }

    function handleRegulationFilter(e: FormEvent) {
        e.preventDefault();
        router.get(path, buildFilterParams({ q, subject, author, typeId, legalFieldId, legalStatusId, number, year }));
    }

    function removeChip(key: keyof DocumentFilters) {
        const next = buildFilterParams({
            q: key === 'q' ? '' : (filters?.q ?? ''),
            subject: key === 'subject' ? '' : (filters?.subject ?? ''),
            author: key === 'author' ? '' : (filters?.author ?? ''),
            typeId: key === 'type_id' ? '' : idToString(filters?.type_id),
            legalFieldId: key === 'legal_field_id' ? '' : idToString(filters?.legal_field_id),
            legalStatusId: key === 'legal_status_id' ? '' : idToString(filters?.legal_status_id),
            number: key === 'number' ? '' : (filters?.number ?? ''),
            year: key === 'year' ? '' : (filters?.year ?? ''),
        });
        router.get(path, next);
    }

    function pageHref(page: number) {
        const params = new URLSearchParams(queryString);
        if (page <= 1) {
            params.delete('page');
        } else {
            params.set('page', String(page));
        }
        const nextQuery = params.toString();
        return nextQuery ? `${path}?${nextQuery}` : path;
    }

    const resultsBlock = (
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
                        <Link href={path} className="inline-flex min-h-11 items-center underline underline-offset-4">
                            Hapus filter
                        </Link>
                    ) : null}
                </div>

                {isRegulation ? <ActiveFilterChips chips={activeChips} onRemove={removeChip} /> : null}
            </div>

            {items.length > 0 ? (
                <>
                    <RecordList>
                        {items.map((item) => (
                            <PublicDocumentRow key={item.id} item={item} />
                        ))}
                    </RecordList>

                    <PublicPagination currentPage={currentPage} totalPages={totalPages} pageHref={pageHref} />
                </>
            ) : filtered ? (
                <PublicEmpty
                    title="Tidak ada dokumen yang cocok"
                    description={
                        isRegulation
                            ? 'Coba longgarkan kata kunci atau reset salah satu filter di panel pencarian.'
                            : 'Coba kata kunci yang lebih umum atau kosongkan tahun.'
                    }
                >
                    <Button variant="outline" className="h-11 px-5" nativeButton={false} render={<Link href={path} />}>
                        Hapus filter
                    </Button>
                </PublicEmpty>
            ) : (
                <PublicEmpty
                    title="Belum ada dokumen"
                    description="Dokumen hukum yang diterbitkan akan tampil di sini."
                />
            )}
        </div>
    );

    if (isRegulation) {
        return (
            <PublicLayout>
                <Head title={heading} />
                <PublicPageHeader
                    title={heading}
                    description="Telusuri koleksi undang-undang, peraturan pemerintah, peraturan presiden, peraturan menteri, dan peraturan lainnya."
                />

                <PublicPageBody className="md:py-10">
                    <div className="grid grid-cols-1 gap-8 lg:grid-cols-[18.5rem_minmax(0,1fr)] lg:items-start">
                        <aside aria-label="Filter pencarian peraturan" className="lg:sticky lg:top-24">
                            <CollapsibleFilterCard
                                id="regulation-filter-panel"
                                title="Filter Pencarian"
                                icon={
                                    <SlidersHorizontalIcon
                                        className="size-4 text-muted-foreground"
                                        aria-hidden="true"
                                    />
                                }
                                open={mobileFiltersOpen}
                                onToggle={() => setMobileFiltersOpen((open) => !open)}
                                mobileBadge={
                                    activeFilterCount > 0 ? (
                                        <Badge variant="secondary" className="tabular-nums">
                                            {activeFilterCount}
                                        </Badge>
                                    ) : null
                                }
                                desktopMeta={
                                    activeFilterCount > 0 ? (
                                        <Badge variant="secondary" className="tabular-nums">
                                            {activeFilterCount} aktif
                                        </Badge>
                                    ) : null
                                }
                                bodyClassName="p-4"
                            >
                                <form onSubmit={handleRegulationFilter} role="search" className="flex flex-col gap-5">
                                    <div className="flex flex-col gap-3">
                                        <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                                            Kata kunci
                                        </p>
                                        <Field>
                                            <FieldLabel htmlFor="reg-q">Judul</FieldLabel>
                                            <Input
                                                id="reg-q"
                                                name="q"
                                                type="search"
                                                value={q}
                                                onChange={(e) => setQ(e.target.value)}
                                                placeholder="Ketik judul atau kata kunci..."
                                                className="bg-background"
                                            />
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor="reg-subject">Subjek</FieldLabel>
                                            <Input
                                                id="reg-subject"
                                                name="subject"
                                                value={subject}
                                                onChange={(e) => setSubject(e.target.value)}
                                                placeholder="Contoh: agraria, pidana..."
                                                className="bg-background"
                                            />
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor="reg-author">Pengarang / TEU</FieldLabel>
                                            <Input
                                                id="reg-author"
                                                name="author"
                                                value={author}
                                                onChange={(e) => setAuthor(e.target.value)}
                                                placeholder="Nama pengarang atau TEU..."
                                                className="bg-background"
                                            />
                                        </Field>
                                    </div>

                                    <Separator />

                                    <div className="flex flex-col gap-3">
                                        <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                                            Klasifikasi
                                        </p>
                                        <Field>
                                            <FieldLabel htmlFor="reg-type">Jenis peraturan</FieldLabel>
                                            <Select
                                                items={typeSelectItems}
                                                value={typeId}
                                                onValueChange={(value) => setTypeId(value ?? '')}
                                            >
                                                <SelectTrigger id="reg-type" className="w-full bg-background">
                                                    <SelectValue />
                                                </SelectTrigger>
                                                <SelectContent>
                                                    <SelectGroup>
                                                        {typeSelectItems.map((item) => (
                                                            <SelectItem
                                                                key={item.value || 'all-type'}
                                                                value={item.value}
                                                            >
                                                                {item.label}
                                                            </SelectItem>
                                                        ))}
                                                    </SelectGroup>
                                                </SelectContent>
                                            </Select>
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor="reg-field">Bidang hukum</FieldLabel>
                                            <Select
                                                items={fieldSelectItems}
                                                value={legalFieldId}
                                                onValueChange={(value) => setLegalFieldId(value ?? '')}
                                            >
                                                <SelectTrigger id="reg-field" className="w-full bg-background">
                                                    <SelectValue />
                                                </SelectTrigger>
                                                <SelectContent>
                                                    <SelectGroup>
                                                        {fieldSelectItems.map((item) => (
                                                            <SelectItem
                                                                key={item.value || 'all-field'}
                                                                value={item.value}
                                                            >
                                                                {item.label}
                                                            </SelectItem>
                                                        ))}
                                                    </SelectGroup>
                                                </SelectContent>
                                            </Select>
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor="reg-status">Status</FieldLabel>
                                            <Select
                                                items={statusSelectItems}
                                                value={legalStatusId}
                                                onValueChange={(value) => setLegalStatusId(value ?? '')}
                                            >
                                                <SelectTrigger id="reg-status" className="w-full bg-background">
                                                    <SelectValue />
                                                </SelectTrigger>
                                                <SelectContent>
                                                    <SelectGroup>
                                                        {statusSelectItems.map((item) => (
                                                            <SelectItem
                                                                key={item.value || 'all-status'}
                                                                value={item.value}
                                                            >
                                                                {item.label}
                                                            </SelectItem>
                                                        ))}
                                                    </SelectGroup>
                                                </SelectContent>
                                            </Select>
                                        </Field>
                                    </div>

                                    <Separator />

                                    <div className="flex flex-col gap-3">
                                        <p className="text-xs font-medium tracking-wide text-muted-foreground uppercase">
                                            Identitas dokumen
                                        </p>
                                        <div className="grid grid-cols-[minmax(0,1fr)_5.5rem] gap-2.5">
                                            <Field>
                                                <FieldLabel htmlFor="reg-number">Nomor</FieldLabel>
                                                <Input
                                                    id="reg-number"
                                                    name="number"
                                                    value={number}
                                                    onChange={(e) => setNumber(e.target.value)}
                                                    placeholder="Nomor"
                                                    className="bg-background"
                                                />
                                            </Field>
                                            <Field>
                                                <FieldLabel htmlFor="reg-year">Tahun</FieldLabel>
                                                <Input
                                                    id="reg-year"
                                                    name="year"
                                                    inputMode="numeric"
                                                    value={year}
                                                    onChange={(e) => setYear(e.target.value)}
                                                    placeholder="Tahun"
                                                    className="bg-background"
                                                />
                                            </Field>
                                        </div>
                                    </div>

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

                        <section aria-label="Hasil pencarian peraturan" className="min-w-0">
                            {resultsBlock}
                        </section>
                    </div>
                </PublicPageBody>
            </PublicLayout>
        );
    }

    return (
        <PublicLayout>
            <Head title={heading} />
            <PublicPageHeader title={heading}>
                <form
                    onSubmit={handleSimpleFilter}
                    role="search"
                    className="mt-4 grid grid-cols-[minmax(0,1fr)_auto] items-end gap-4 md:grid-cols-[minmax(0,1fr)_9rem_auto]"
                >
                    <Field className="col-span-2 md:col-span-1">
                        <FieldLabel htmlFor="catalog-q">Kata kunci</FieldLabel>
                        <Input
                            id="catalog-q"
                            name="q"
                            type="search"
                            value={q}
                            onChange={(e) => setQ(e.target.value)}
                            placeholder="Judul, nomor, atau subjek"
                            className="bg-background"
                        />
                    </Field>
                    <Field>
                        <FieldLabel htmlFor="catalog-year">Tahun</FieldLabel>
                        <Input
                            id="catalog-year"
                            name="year"
                            inputMode="numeric"
                            value={year}
                            onChange={(e) => setYear(e.target.value)}
                            placeholder="Semua"
                            className="bg-background"
                        />
                    </Field>
                    <Button type="submit" className="h-11 px-5 has-data-[icon=inline-start]:pl-4">
                        <SearchIcon data-icon="inline-start" />
                        Cari
                    </Button>
                </form>
            </PublicPageHeader>

            <PublicPageBody className="flex flex-col gap-6 md:py-10">{resultsBlock}</PublicPageBody>
        </PublicLayout>
    );
}
