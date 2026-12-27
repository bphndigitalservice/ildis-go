import { RotateCcwIcon, SearchIcon, XIcon } from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';

import {
    DOCUMENT_SORT_ITEMS,
    DOCUMENT_TYPE_ITEMS,
    type DocumentFilterPatch,
    type DocumentFilters,
} from '@/components/documents/index/types';
import { Button } from '@/components/ui/button';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';

export function DocumentStatusTabs({
    status,
    draftCount,
    publishedCount,
    onChange,
}: {
    status: string;
    draftCount: number;
    publishedCount: number;
    onChange: (nextStatus: string) => void;
}) {
    const totalAll = draftCount + publishedCount;

    return (
        <Tabs value={status} onValueChange={(value) => onChange(value ?? '')}>
            <TabsList variant="line" aria-label="Filter status publikasi">
                <TabsTrigger value="">
                    Semua
                    <span className="ml-1.5 rounded-full bg-muted px-1.5 py-0.5 text-[11px] tabular-nums text-muted-foreground">
                        {totalAll.toLocaleString('id-ID')}
                    </span>
                </TabsTrigger>
                <TabsTrigger value="draft">
                    Draft
                    <span className="ml-1.5 rounded-full bg-muted px-1.5 py-0.5 text-[11px] tabular-nums text-muted-foreground">
                        {draftCount.toLocaleString('id-ID')}
                    </span>
                </TabsTrigger>
                <TabsTrigger value="published">
                    Publik
                    <span className="ml-1.5 rounded-full bg-muted px-1.5 py-0.5 text-[11px] tabular-nums text-muted-foreground">
                        {publishedCount.toLocaleString('id-ID')}
                    </span>
                </TabsTrigger>
            </TabsList>
        </Tabs>
    );
}

export function DocumentFilterBar({
    filters,
    hasFilters,
    onVisit,
    onClear,
}: {
    filters: DocumentFilters;
    hasFilters: boolean;
    onVisit: (patch: DocumentFilterPatch) => void;
    onClear: () => void;
}) {
    const [q, setQ] = useState(filters.q);
    const [year, setYear] = useState(filters.year);

    useEffect(() => {
        setQ(filters.q);
        setYear(filters.year);
    }, [filters.q, filters.year]);

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        onVisit({ q, year, page: 1 });
    }

    return (
        <form onSubmit={handleSubmit} className="w-full">
            <FieldGroup className="flex-row flex-wrap items-end gap-2.5">
                <Field className="min-w-60 flex-1">
                    <FieldLabel htmlFor="admin-doc-q">Cari dokumen</FieldLabel>
                    <div className="relative">
                        <SearchIcon
                            className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground"
                            aria-hidden="true"
                        />
                        <Input
                            id="admin-doc-q"
                            type="search"
                            value={q}
                            onChange={(e) => setQ(e.target.value)}
                            placeholder="Judul, nomor peraturan/panggil, atau TEU..."
                            className="pr-8 pl-8"
                        />
                        {q ? (
                            <button
                                type="button"
                                onClick={() => {
                                    setQ('');
                                    onVisit({ q: '', page: 1 });
                                }}
                                aria-label="Hapus kata kunci pencarian"
                                className="absolute top-1/2 right-2 -translate-y-1/2 rounded-sm p-0.5 text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
                            >
                                <XIcon className="size-3.5" aria-hidden="true" />
                            </button>
                        ) : null}
                    </div>
                </Field>
                <Field className="w-40">
                    <FieldLabel htmlFor="admin-doc-type">Tipe</FieldLabel>
                    <Select
                        items={DOCUMENT_TYPE_ITEMS}
                        value={filters.type}
                        onValueChange={(value) => onVisit({ type: value ?? '', page: 1 })}
                    >
                        <SelectTrigger id="admin-doc-type" size="sm" className="w-full">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectGroup>
                                {DOCUMENT_TYPE_ITEMS.map((item) => (
                                    <SelectItem key={item.value || 'all'} value={item.value}>
                                        {item.label}
                                    </SelectItem>
                                ))}
                            </SelectGroup>
                        </SelectContent>
                    </Select>
                </Field>
                <Field className="w-24">
                    <FieldLabel htmlFor="admin-doc-year">Tahun</FieldLabel>
                    <Input
                        id="admin-doc-year"
                        inputMode="numeric"
                        maxLength={4}
                        value={year}
                        onChange={(e) => setYear(e.target.value)}
                        placeholder="Semua"
                    />
                </Field>
                <Field className="w-44">
                    <FieldLabel htmlFor="admin-doc-sort">Urutkan</FieldLabel>
                    <Select
                        items={DOCUMENT_SORT_ITEMS}
                        value={filters.sort}
                        onValueChange={(value) => onVisit({ sort: value ?? '', page: 1 })}
                    >
                        <SelectTrigger id="admin-doc-sort" size="sm" className="w-full">
                            <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                            <SelectGroup>
                                {DOCUMENT_SORT_ITEMS.map((item) => (
                                    <SelectItem key={item.value || 'newest'} value={item.value}>
                                        {item.label}
                                    </SelectItem>
                                ))}
                            </SelectGroup>
                        </SelectContent>
                    </Select>
                </Field>
                <div className="flex items-center gap-1.5">
                    <Button type="submit" size="sm" variant="secondary">
                        Cari
                    </Button>
                    {hasFilters ? (
                        <Button type="button" size="sm" variant="ghost" onClick={onClear}>
                            <RotateCcwIcon data-icon="inline-start" aria-hidden="true" />
                            Reset
                        </Button>
                    ) : null}
                </div>
            </FieldGroup>
        </form>
    );
}
