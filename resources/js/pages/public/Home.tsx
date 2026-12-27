import { Head, Link, router, usePage } from '@inertiajs/react';
import { ArrowRightIcon, SearchIcon } from 'lucide-react';
import { type FormEvent, type ReactNode, useState } from 'react';

import { HeroBeams } from '@/components/HeroBeams';
import PublicLayout from '@/components/PublicLayout';
import {
    DocumentStats,
    PublicContainer,
    PublicEmpty,
    PublicPageBody,
    RecordList,
    RecordRow,
} from '@/components/PublicPage';
import { Button } from '@/components/ui/button';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { DOCUMENT_TYPES, documentPath, documentTypeLabel } from '@/lib/document-types';
import { plainText } from '@/lib/plain-text';
import type { SharedProps } from '@/types/inertia';

interface TypeCount {
    document_type_code: number;
    count: number;
}

interface DocSummary {
    id: number;
    document_type_code: number;
    title: string;
    slug?: string | null;
    publication_year?: string | null;
    view_count?: number;
    download_count?: number;
}

interface Props {
    counts?: TypeCount[];
    latestDocs?: DocSummary[];
    popularDocs?: DocSummary[];
}

export default function Home({ counts = [], latestDocs = [], popularDocs = [] }: Props) {
    const { props } = usePage<SharedProps>();
    const institution = plainText(props.site?.instansi ?? '');
    const [q, setQ] = useState('');
    const countMap = new Map(counts.map((c) => [c.document_type_code, c.count]));

    function handleSearch(e: FormEvent) {
        e.preventDefault();
        router.get('/dokumen', { q });
    }

    return (
        <PublicLayout>
            <Head title="Beranda" />
            <div className="relative isolate overflow-hidden border-b border-border bg-background text-foreground">
                <HeroBeams />
                <PublicContainer className="grid gap-10 py-12 md:py-20 lg:grid-cols-[minmax(0,1fr)_22rem] lg:gap-16">
                    <section className="flex flex-col justify-center gap-8">
                        <div className="flex flex-col gap-4">
                            <h1 className="text-4xl leading-[1.05] font-medium tracking-tighter md:text-5xl lg:text-6xl">
                                Jaringan Dokumentasi dan Informasi Hukum
                            </h1>
                            <p className="max-w-xl text-base leading-relaxed md:text-lg">
                                Cari peraturan, monografi, artikel, dan putusan
                                {institution ? ` yang dikelola ${institution}` : ''}.
                            </p>
                        </div>
                        <form onSubmit={handleSearch} role="search">
                            <FieldGroup>
                                <Field orientation="horizontal">
                                    <FieldLabel htmlFor="home-search" className="sr-only">
                                        Cari dokumen
                                    </FieldLabel>
                                    <Input
                                        id="home-search"
                                        type="search"
                                        value={q}
                                        onChange={(e) => setQ(e.target.value)}
                                        placeholder="Judul, nomor, atau subjek"
                                        className="h-12 min-w-0 flex-1 bg-background dark:bg-background"
                                    />
                                    <Button type="submit" className="h-12 px-5 has-data-[icon=inline-start]:pl-4">
                                        <SearchIcon data-icon="inline-start" />
                                        Cari
                                    </Button>
                                </Field>
                            </FieldGroup>
                        </form>
                    </section>

                    <nav aria-label="Koleksi dokumen" className="self-center border border-border bg-background">
                        <h2 className="border-b border-border px-5 py-3 text-sm text-muted-foreground">Koleksi</h2>
                        <ul className="flex flex-col divide-y divide-border">
                            {DOCUMENT_TYPES.map((type) => (
                                <li key={type.code}>
                                    <Link
                                        href={type.path}
                                        className="flex min-h-16 items-center justify-between gap-4 px-5 py-3 transition-colors hover:bg-muted"
                                    >
                                        <span className="text-sm font-medium">{type.fullLabel}</span>
                                        <span className="text-xl font-medium tracking-tight tabular-nums">
                                            {(countMap.get(type.code) ?? 0).toLocaleString('id-ID')}
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </nav>
                </PublicContainer>
            </div>

            <PublicPageBody className="grid gap-12 lg:grid-cols-2 lg:gap-16">
                <LatestSection title="Dokumen Terbaru" href="/dokumen" linkLabel="Semua dokumen">
                    {latestDocs.length > 0 ? (
                        <RecordList>
                            {latestDocs.map((d) => (
                                <RecordRow
                                    key={d.id}
                                    href={documentPath(d.document_type_code, d.slug, d.id)}
                                    title={d.title}
                                    meta={[documentTypeLabel(d.document_type_code), d.publication_year]
                                        .filter(Boolean)
                                        .join(' · ')}
                                >
                                    <DocumentStats
                                        views={d.view_count}
                                        downloads={d.download_count}
                                        className="pt-0.5"
                                    />
                                </RecordRow>
                            ))}
                        </RecordList>
                    ) : (
                        <PublicEmpty
                            title="Belum ada dokumen"
                            description="Dokumen hukum yang diterbitkan akan tampil di sini."
                        />
                    )}
                </LatestSection>

                <LatestSection title="Dokumen Terpopuler" href="/dokumen" linkLabel="Semua dokumen">
                    {popularDocs.length > 0 ? (
                        <RecordList>
                            {popularDocs.map((d) => (
                                <RecordRow
                                    key={d.id}
                                    href={documentPath(d.document_type_code, d.slug, d.id)}
                                    title={d.title}
                                    meta={[documentTypeLabel(d.document_type_code), d.publication_year]
                                        .filter(Boolean)
                                        .join(' · ')}
                                >
                                    <DocumentStats
                                        views={d.view_count}
                                        downloads={d.download_count}
                                        className="pt-0.5"
                                    />
                                </RecordRow>
                            ))}
                        </RecordList>
                    ) : (
                        <PublicEmpty
                            title="Belum ada dokumen"
                            description="Dokumen hukum terpopuler akan tampil di sini."
                        />
                    )}
                </LatestSection>
            </PublicPageBody>
        </PublicLayout>
    );
}

function LatestSection({
    title,
    href,
    linkLabel,
    children,
}: {
    title: string;
    href: string;
    linkLabel: string;
    children: ReactNode;
}) {
    return (
        <section className="flex min-w-0 flex-col gap-4">
            <div className="flex items-center justify-between gap-4">
                <h2 className="text-xl font-medium tracking-tight">{title}</h2>
                <Link
                    href={href}
                    className="inline-flex min-h-11 items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
                >
                    {linkLabel}
                    <ArrowRightIcon className="size-4" aria-hidden="true" />
                </Link>
            </div>
            {children}
        </section>
    );
}
