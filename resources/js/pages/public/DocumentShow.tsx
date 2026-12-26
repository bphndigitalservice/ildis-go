import { Head } from '@inertiajs/react';

import PublicLayout from '@/components/PublicLayout';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { documentTypeLabel } from '@/lib/document-types';

interface Props {
    document: {
        id: number;
        title: string;
        document_type_code: number;
        teu?: string | null;
        publication_year?: string | null;
        publication_place?: string | null;
        source?: string | null;
        abstract?: string | null;
        view_count: number;
    };
    regulation?: {
        regulation_number?: string | null;
        signatory?: string | null;
        status_note?: string | null;
        last_status?: string | null;
    } | null;
    attachments: Array<{ id: number; title: string; file_path?: string | null }>;
    subjects: Array<{ id: number; subject: string }>;
    statuses?: Array<{
        id: number;
        regulation_status?: string | null;
        status?: string | null;
        note?: string | null;
    }>;
}

export default function DocumentShow({ document, regulation, attachments = [], subjects = [], statuses = [] }: Props) {
    const typeLabel = documentTypeLabel(document.document_type_code);
    const statusLabels = uniqueLabels([
        regulation?.last_status,
        regulation?.status_note,
        ...statuses.flatMap((item) => [item.regulation_status, item.status]),
    ]);
    const metadata = [
        regulation?.regulation_number ? { label: 'Nomor Peraturan', value: regulation.regulation_number } : null,
        document.publication_year ? { label: 'Tahun', value: document.publication_year } : null,
        document.teu ? { label: 'T.E.U.', value: document.teu } : null,
        document.source ? { label: 'Sumber', value: document.source } : null,
    ].filter((item): item is { label: string; value: string } => item !== null);

    return (
        <PublicLayout>
            <Head title={document.title} />
            <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_18rem]">
                <article className="flex min-w-0 flex-col gap-6">
                    <div className="flex flex-col gap-3">
                        <h1 className="text-2xl font-semibold tracking-tight">{document.title}</h1>
                        {typeLabel || statusLabels.length > 0 ? (
                            <div className="flex flex-wrap items-center gap-2">
                                {typeLabel ? <Badge variant="secondary">{typeLabel}</Badge> : null}
                                {statusLabels.map((label) => (
                                    <Badge key={label} variant="outline">
                                        {label}
                                    </Badge>
                                ))}
                            </div>
                        ) : null}
                    </div>
                    <Card>
                        <CardContent className="flex flex-col gap-6">
                            {metadata.length > 0 ? (
                                <dl className="grid gap-4 sm:grid-cols-2">
                                    {metadata.map((item) => (
                                        <div key={item.label} className="flex flex-col gap-1">
                                            <dt className="text-sm text-muted-foreground">{item.label}</dt>
                                            <dd className="text-sm font-medium">{item.value}</dd>
                                        </div>
                                    ))}
                                </dl>
                            ) : null}

                            {document.abstract ? (
                                <section className="flex flex-col gap-2">
                                    {metadata.length > 0 ? <Separator /> : null}
                                    <h2 className="text-sm font-semibold">Abstrak</h2>
                                    {/\.(pdf|docx?)$/i.test(document.abstract) ? (
                                        <a
                                            href={`/common/dokumen/${encodeURIComponent(document.abstract.split('/').pop() ?? document.abstract)}`}
                                            className={buttonVariants({ variant: 'link' })}
                                            target="_blank"
                                            rel="noreferrer"
                                        >
                                            {document.abstract.split('/').pop()}
                                        </a>
                                    ) : (
                                        <p className="text-sm whitespace-pre-line text-muted-foreground">
                                            {document.abstract}
                                        </p>
                                    )}
                                </section>
                            ) : null}

                            {subjects.length > 0 ? (
                                <section className="flex flex-col gap-2">
                                    {metadata.length > 0 || document.abstract ? <Separator /> : null}
                                    <h2 className="text-sm font-semibold">Subjek</h2>
                                    <div className="flex flex-wrap gap-2">
                                        {subjects.map((s) => (
                                            <Badge key={s.id} variant="secondary">
                                                {s.subject}
                                            </Badge>
                                        ))}
                                    </div>
                                </section>
                            ) : null}
                        </CardContent>
                    </Card>
                </article>

                <aside className="lg:sticky lg:top-24">
                    <Card>
                        <CardHeader>
                            <CardTitle>Lampiran</CardTitle>
                        </CardHeader>
                        <CardContent>
                            {attachments.length > 0 ? (
                                <ul className="flex flex-col gap-2">
                                    {attachments.map((att) => {
                                        const file = att.file_path?.split('/').pop();
                                        return (
                                            <li key={att.id}>
                                                {file ? (
                                                    <a
                                                        href={`/common/dokumen/${encodeURIComponent(file)}`}
                                                        className={buttonVariants({ variant: 'link' })}
                                                        target="_blank"
                                                        rel="noreferrer"
                                                    >
                                                        {att.title || file}
                                                    </a>
                                                ) : (
                                                    <span className="text-sm text-muted-foreground">{att.title}</span>
                                                )}
                                            </li>
                                        );
                                    })}
                                </ul>
                            ) : (
                                <p className="text-sm text-muted-foreground">Tidak ada lampiran.</p>
                            )}
                        </CardContent>
                    </Card>
                </aside>
            </div>
        </PublicLayout>
    );
}

function uniqueLabels(values: Array<string | null | undefined>) {
    const labels: string[] = [];
    for (const value of values) {
        const label = value?.trim();
        if (label && !labels.includes(label)) {
            labels.push(label);
        }
    }
    return labels;
}
