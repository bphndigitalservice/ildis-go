import { Head, Link, router } from '@inertiajs/react';
import { FilterIcon, SearchIcon } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import PublicLayout from '@/components/PublicLayout';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { cn } from '@/lib/utils';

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

const segMap: Record<number, string> = { 1: 'peraturan', 2: 'monografi', 3: 'artikel', 4: 'putusan' };

export default function DocumentsIndex({ heading, filters, result }: Props) {
    const [q, setQ] = useState(filters?.q ?? '');
    const [year, setYear] = useState(filters?.year ?? '');
    const [filtersOpen, setFiltersOpen] = useState(Boolean(filters?.q || filters?.year));

    function handleFilter(e: FormEvent) {
        e.preventDefault();
        router.get(window.location.pathname, { q, year });
    }

    return (
        <PublicLayout>
            <Head title={heading} />
            <div className="flex flex-col gap-6">
                <h1 className="text-2xl font-semibold tracking-tight">{heading}</h1>
                <div className="grid items-start gap-6 lg:grid-cols-[16rem_minmax(0,1fr)]">
                    <aside className="flex flex-col gap-3 lg:sticky lg:top-24">
                        <Button
                            type="button"
                            variant="outline"
                            className="w-full lg:hidden"
                            aria-expanded={filtersOpen}
                            aria-controls="catalog-filters"
                            onClick={() => setFiltersOpen((open) => !open)}
                        >
                            <FilterIcon data-icon="inline-start" />
                            Filter
                        </Button>

                        <Card id="catalog-filters" className={cn(!filtersOpen && 'hidden', 'lg:flex')}>
                            <CardHeader>
                                <CardTitle>Filter</CardTitle>
                                <CardDescription>Kata kunci dan tahun</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <form onSubmit={handleFilter}>
                                    <FieldGroup>
                                        <Field>
                                            <FieldLabel htmlFor="catalog-q">Kata kunci</FieldLabel>
                                            <Input
                                                id="catalog-q"
                                                name="q"
                                                type="search"
                                                value={q}
                                                onChange={(e) => setQ(e.target.value)}
                                                placeholder="Kata kunci, nomor peraturan, atau subjek..."
                                            />
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor="catalog-year">Tahun</FieldLabel>
                                            <Input
                                                id="catalog-year"
                                                name="year"
                                                value={year}
                                                onChange={(e) => setYear(e.target.value)}
                                                placeholder="Tahun"
                                            />
                                        </Field>
                                        <Button type="submit" className="w-full">
                                            <SearchIcon data-icon="inline-start" />
                                            Filter
                                        </Button>
                                    </FieldGroup>
                                </form>
                            </CardContent>
                        </Card>
                    </aside>

                    <section className="flex min-w-0 flex-col gap-4">
                        <p className="text-sm text-muted-foreground">Menampilkan {result.total} dokumen</p>
                        <div className="flex flex-col gap-3">
                            {(result.items ?? []).map((item) => (
                                <Link
                                    key={item.id}
                                    href={`/${segMap[item.document_type_code] ?? 'dokumen'}/${item.slug || item.id}`}
                                    className="block"
                                >
                                    <Card size="sm">
                                        <CardHeader>
                                            <div className="flex flex-wrap items-center gap-2">
                                                {item.document_type_name ? (
                                                    <Badge variant="secondary">{item.document_type_name}</Badge>
                                                ) : null}
                                                {item.regulation_number ? (
                                                    <span className="text-xs text-muted-foreground">
                                                        No. {item.regulation_number}
                                                    </span>
                                                ) : null}
                                                {item.publication_year ? (
                                                    <span className="text-xs text-muted-foreground">
                                                        Tahun {item.publication_year}
                                                    </span>
                                                ) : null}
                                                {item.legal_status_name ? (
                                                    <Badge variant="outline">{item.legal_status_name}</Badge>
                                                ) : null}
                                            </div>
                                            <CardTitle>{item.title}</CardTitle>
                                        </CardHeader>
                                    </Card>
                                </Link>
                            ))}
                        </div>
                    </section>
                </div>
            </div>
        </PublicLayout>
    );
}
