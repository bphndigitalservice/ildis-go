import { Head, Link, router, usePage } from '@inertiajs/react';
import { ChevronLeftIcon, ChevronRightIcon, MoreHorizontalIcon, SearchIcon } from 'lucide-react';
import { type FormEvent, useEffect, useState } from 'react';

import PublicLayout from '@/components/PublicLayout';
import { PublicEmpty, PublicPageBody, PublicPageHeader, RecordList, RecordRow } from '@/components/PublicPage';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Field, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { documentPath } from '@/lib/document-types';

interface DocumentHit {
    id: number;
    document_type_code: number;
    document_type_name?: string | null;
    title: string;
    slug?: string | null;
    publication_year?: string | null;
    regulation_number?: string | null;
    legal_status_name?: string | null;
}

interface Props {
    heading: string;
    filters: { q?: string; year?: string };
    result: { items: DocumentHit[]; total: number; page: number; per_page: number };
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

export default function DocumentsIndex({ heading, filters, result }: Props) {
    const url = usePage().url;
    const [path, queryString = ''] = url.split(/[?#]/);
    const [q, setQ] = useState(filters?.q ?? '');
    const [year, setYear] = useState(filters?.year ?? '');

    useEffect(() => {
        setQ(filters?.q ?? '');
        setYear(filters?.year ?? '');
    }, [filters?.q, filters?.year]);

    const items = result.items ?? [];
    const filtered = Boolean(filters?.q || filters?.year);
    const perPage = Math.max(1, result.per_page || 20);
    const totalPages = Math.max(1, Math.ceil(result.total / perPage));
    const currentPage = Math.min(Math.max(1, result.page || 1), totalPages);

    function handleFilter(e: FormEvent) {
        e.preventDefault();
        const params: Record<string, string> = {};
        if (q.trim()) {
            params.q = q.trim();
        }
        if (year.trim()) {
            params.year = year.trim();
        }
        router.get(path, params);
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

    return (
        <PublicLayout>
            <Head title={heading} />
            <PublicPageHeader title={heading}>
                <form
                    onSubmit={handleFilter}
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

            <PublicPageBody className="flex flex-col gap-6 md:py-10">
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
                {items.length > 0 ? (
                    <>
                        <RecordList>
                            {items.map((item) => (
                                <RecordRow
                                    key={item.id}
                                    href={documentPath(item.document_type_code, item.slug, item.id)}
                                    title={item.title}
                                    meta={[
                                        item.document_type_name,
                                        item.regulation_number ? `No. ${item.regulation_number}` : null,
                                        item.publication_year ? `Tahun ${item.publication_year}` : null,
                                    ]
                                        .filter(Boolean)
                                        .join(' · ')}
                                >
                                    {item.legal_status_name ? (
                                        <Badge variant="outline">{item.legal_status_name}</Badge>
                                    ) : null}
                                </RecordRow>
                            ))}
                        </RecordList>

                        {totalPages > 1 ? (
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
                        ) : null}
                    </>
                ) : filtered ? (
                    <PublicEmpty
                        title="Tidak ada dokumen yang cocok"
                        description="Coba kata kunci yang lebih umum atau kosongkan tahun."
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
                        description="Dokumen hukum yang diterbitkan akan tampil di sini."
                    />
                )}
            </PublicPageBody>
        </PublicLayout>
    );
}
