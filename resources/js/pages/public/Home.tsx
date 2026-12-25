import { Head, Link, router, usePage } from '@inertiajs/react';
import { SearchIcon } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import PublicLayout from '@/components/PublicLayout';
import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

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
}

interface NewsItem {
    id: number;
    title: string;
    slug?: string | null;
    published_date: string;
}

interface SiteProps {
    instansi: string;
}

interface SharedProps {
    site?: SiteProps;
    [key: string]: unknown;
}

interface Props {
    counts: TypeCount[];
    latestDocs: DocSummary[];
    latestNews: NewsItem[];
}

const typeLabels: Record<number, { label: string; path: string }> = {
    1: { label: 'Peraturan', path: '/peraturan' },
    2: { label: 'Monografi', path: '/monografi' },
    3: { label: 'Artikel', path: '/artikel' },
    4: { label: 'Putusan', path: '/putusan' },
};

const typeCodes = [1, 2, 3, 4] as const;

export default function Home({ counts = [], latestDocs = [], latestNews = [] }: Props) {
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
            <div className="flex flex-col gap-10">
                <section className="flex flex-col items-center gap-6 rounded-xl bg-muted px-6 py-10 text-center">
                    <div className="flex max-w-3xl flex-col gap-2">
                        <h1 className="font-heading text-3xl font-semibold tracking-tight">
                            Jaringan Dokumentasi dan Informasi Hukum
                        </h1>
                        {institution ? <p className="text-muted-foreground">{institution}</p> : null}
                    </div>

                    <form onSubmit={handleSearch} className="w-full max-w-2xl">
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
                                    placeholder="Cari judul, nomor peraturan, atau subjek..."
                                    className="min-w-0 flex-1"
                                />
                                <Button type="submit">
                                    <SearchIcon data-icon="inline-start" />
                                    Cari
                                </Button>
                            </Field>
                        </FieldGroup>
                    </form>

                    <div className="flex flex-wrap justify-center gap-2">
                        {typeCodes.map((code) => (
                            <Badge key={code} variant="secondary" render={<Link href={typeLabels[code].path} />}>
                                {typeLabels[code].label} {countMap.get(code) ?? 0}
                            </Badge>
                        ))}
                    </div>
                </section>

                <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                    {typeCodes.map((code) => (
                        <Link key={code} href={typeLabels[code].path} className="block">
                            <Card>
                                <CardHeader>
                                    <CardTitle>{countMap.get(code) ?? 0}</CardTitle>
                                    <CardDescription>{typeLabels[code].label}</CardDescription>
                                </CardHeader>
                            </Card>
                        </Link>
                    ))}
                </section>

                <div className="grid gap-8 md:grid-cols-2">
                    <section className="flex flex-col gap-4">
                        <h2 className="text-lg font-semibold">Dokumen Terbaru</h2>
                        <div className="flex flex-col gap-3">
                            {latestDocs.map((d) => {
                                const seg = typeLabels[d.document_type_code]?.path ?? '/dokumen';
                                return (
                                    <Link key={d.id} href={`${seg}/${d.slug || d.id}`} className="block">
                                        <Card size="sm">
                                            <CardHeader>
                                                <CardTitle>{d.title}</CardTitle>
                                                {d.publication_year ? (
                                                    <CardDescription>Tahun {d.publication_year}</CardDescription>
                                                ) : null}
                                            </CardHeader>
                                        </Card>
                                    </Link>
                                );
                            })}
                        </div>
                    </section>

                    <section className="flex flex-col gap-4">
                        <div className="flex items-center justify-between gap-3">
                            <h2 className="text-lg font-semibold">Berita Terbaru</h2>
                            <Link href="/berita" className={buttonVariants({ variant: 'link' })}>
                                Semua berita
                            </Link>
                        </div>
                        <div className="flex flex-col gap-3">
                            {latestNews.map((n) => (
                                <Link key={n.id} href={`/berita/${n.slug || n.id}`} className="block">
                                    <Card size="sm">
                                        <CardHeader>
                                            <CardTitle>{n.title}</CardTitle>
                                            <CardDescription>{n.published_date.slice(0, 10)}</CardDescription>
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

function plainText(value: string) {
    return value
        .replace(/<[^>]+>/g, ' ')
        .replace(/&nbsp;/g, ' ')
        .replace(/\s+/g, ' ')
        .trim();
}
