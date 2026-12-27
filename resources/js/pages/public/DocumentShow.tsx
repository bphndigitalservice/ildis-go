import { Head } from '@inertiajs/react';
import { DownloadIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import PublicLayout from '@/components/PublicLayout';
import { DocumentStats, PublicPageBody, PublicPageHeader } from '@/components/PublicPage';
import { Badge } from '@/components/ui/badge';
import { formatDate } from '@/lib/datetime';
import { documentTypeByCode } from '@/lib/document-types';

interface DocumentDetails {
    document_type?: string;
    document_form?: string;
    document_type_abbreviation?: string;
    publisher?: string;
    language?: string;
    legal_field?: string;
    legal_status?: string;
    initiator?: string;
    government_affair?: string;
    region?: string;
    classification?: string;
    material_designation?: string;
    publication_frequency?: string;
}

interface RegulationData {
    regulation_number?: string | null;
    enacted_date?: string | null;
    promulgated_date?: string | null;
    read_date?: string | null;
    initiative?: string | null;
    signatory?: string | null;
    status_note?: string | null;
    last_status?: string | null;
}

interface PublicationData {
    call_number?: string | null;
    edition?: string | null;
    printing?: string | null;
    isbn?: string | null;
    physical_description?: string | null;
    series_title?: string | null;
    specific_detail_info?: string | null;
    book_registration_number?: string | null;
    acquisition_source?: string | null;
    responsibility_statement?: string | null;
}

interface DecisionData {
    court_institution?: string | null;
    applicant?: string | null;
    respondent?: string | null;
    case_type?: string | null;
    sub_classification?: string | null;
    verdict_status?: string | null;
    final_and_binding?: string | null;
}

interface AuthorItem {
    id: number;
    name: string;
    type?: string | null;
    category?: string | null;
}

interface AbstractItem {
    id: number;
    title?: string | null;
    file_path?: string | null;
    body_1?: string | null;
    body_2?: string | null;
    body_3?: string | null;
    note_1?: string | null;
    note_2?: string | null;
    note_3?: string | null;
    note_4?: string | null;
    note_5?: string | null;
}

interface StatusItem {
    id: number;
    regulation_status?: string | null;
    target_reference_text?: string | null;
    effective_at?: string | null;
    status?: string | null;
    note?: string | null;
}

interface RelationItem {
    id: number;
    relation_type: string;
    target_title?: string | null;
    relation_status?: string | null;
    context_detail?: string | null;
    note?: string | null;
}

interface JudicialReviewItem {
    id: number;
    decision_summary?: string | null;
    review_status?: string | null;
    note?: string | null;
}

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
        cover_image?: string | null;
        label?: string | null;
        view_count: number;
        download_count: number;
    };
    details?: DocumentDetails | null;
    regulation?: RegulationData | null;
    publication?: PublicationData | null;
    decision?: DecisionData | null;
    authors?: AuthorItem[];
    attachments?: Array<{ id: number; title: string; file_path?: string | null; external_url?: string | null }>;
    subjects?: Array<{ id: number; subject: string }>;
    abstracts?: AbstractItem[];
    statuses?: StatusItem[];
    relations?: RelationItem[];
    judicial_reviews?: JudicialReviewItem[];
}

interface MetadataRow {
    label: string;
    value: string;
}

export default function DocumentShow({
    document,
    details,
    regulation,
    publication,
    decision,
    authors = [],
    attachments = [],
    subjects = [],
    abstracts = [],
    statuses = [],
    relations = [],
    judicial_reviews = [],
}: Props) {
    const type = documentTypeByCode(document.document_type_code);
    const abstractFile = /\.(pdf|docx?)$/i.test(document.abstract ?? '')
        ? document.abstract?.split('/').pop()
        : undefined;
    const coverFile = document.cover_image?.split('/').pop();
    const statusLabels = uniqueLabels([
        details?.legal_status,
        regulation?.last_status,
        regulation?.status_note,
        ...statuses.flatMap((item) => [item.regulation_status, item.status]),
    ]);
    const metadata = buildMetadataRows({
        document,
        details: details ?? undefined,
        regulation: regulation ?? undefined,
        publication: publication ?? undefined,
        decision: decision ?? undefined,
        authors,
        typeLabel: type?.fullLabel,
    });
    const fallbackAbstracts = document.abstract
        ? []
        : abstracts.filter(
              (item) =>
                  clean(item.file_path) ||
                  clean(item.body_1) ||
                  clean(item.body_2) ||
                  clean(item.body_3) ||
                  clean(item.note_1),
          );

    return (
        <PublicLayout>
            <Head title={document.title} />
            <article>
                <PublicPageHeader
                    title={document.title}
                    back={type ? { href: type.path, label: type.fullLabel } : { href: '/dokumen', label: 'Dokumen' }}
                >
                    <div className="flex flex-wrap items-center gap-3">
                        {statusLabels.map((label) => (
                            <Badge
                                key={label}
                                variant="outline"
                                className="h-auto min-h-6 bg-background whitespace-normal"
                            >
                                {label}
                            </Badge>
                        ))}
                        <DocumentStats
                            views={document.view_count}
                            downloads={document.download_count}
                            className="text-sm"
                        />
                    </div>
                </PublicPageHeader>

                <PublicPageBody className="grid items-start gap-12 lg:grid-cols-[minmax(0,1fr)_20rem] lg:gap-16">
                    <div className="flex min-w-0 flex-col gap-12">
                        {metadata.length > 0 ? (
                            <DetailSection title="Informasi dokumen">
                                <dl className="flex flex-col divide-y divide-border border-y border-border">
                                    {metadata.map((item) => (
                                        <div key={item.label} className="grid gap-1 py-3 sm:grid-cols-[14rem_1fr]">
                                            <dt className="text-sm text-muted-foreground">{item.label}</dt>
                                            <dd className="text-sm font-medium break-words whitespace-pre-line">
                                                {item.value}
                                            </dd>
                                        </div>
                                    ))}
                                </dl>
                            </DetailSection>
                        ) : null}

                        {document.abstract ? (
                            <DetailSection title="Abstrak">
                                {abstractFile ? (
                                    <FileLink file={abstractFile} label={abstractFile} />
                                ) : (
                                    <p className="max-w-[70ch] text-base leading-relaxed whitespace-pre-line">
                                        {document.abstract}
                                    </p>
                                )}
                            </DetailSection>
                        ) : fallbackAbstracts.length > 0 ? (
                            <DetailSection title="Abstrak">
                                <div className="flex flex-col gap-4">
                                    {fallbackAbstracts.map((item) => {
                                        const file = item.file_path?.split('/').pop();
                                        const paragraphs = [
                                            item.body_1,
                                            item.body_2,
                                            item.body_3,
                                            item.note_1,
                                            item.note_2,
                                            item.note_3,
                                            item.note_4,
                                            item.note_5,
                                        ]
                                            .map(clean)
                                            .filter((text): text is string => Boolean(text));

                                        return (
                                            <div key={item.id} className="flex flex-col gap-3">
                                                {file ? <FileLink file={file} label={item.title || file} /> : null}
                                                {paragraphs.map((text, index) => (
                                                    <p
                                                        key={index}
                                                        className="max-w-[70ch] text-base leading-relaxed whitespace-pre-line"
                                                    >
                                                        {text}
                                                    </p>
                                                ))}
                                            </div>
                                        );
                                    })}
                                </div>
                            </DetailSection>
                        ) : null}

                        {statuses.length > 0 ? (
                            <DetailSection title="Status peraturan">
                                <ul className="flex flex-col divide-y divide-border border-y border-border">
                                    {statuses.map((item) => {
                                        const badge = clean(item.regulation_status) || clean(item.status);
                                        const date = formatDate(item.effective_at, '');
                                        return (
                                            <li key={item.id} className="flex flex-col gap-1.5 py-3 text-sm">
                                                <div className="flex flex-wrap items-center gap-2">
                                                    {badge ? <Badge variant="outline">{badge}</Badge> : null}
                                                    {date ? (
                                                        <span className="text-xs text-muted-foreground">{date}</span>
                                                    ) : null}
                                                </div>
                                                {clean(item.target_reference_text) ? (
                                                    <p className="font-medium break-words">
                                                        {item.target_reference_text}
                                                    </p>
                                                ) : null}
                                                {clean(item.note) ? (
                                                    <p className="text-muted-foreground whitespace-pre-line">
                                                        {item.note}
                                                    </p>
                                                ) : null}
                                            </li>
                                        );
                                    })}
                                </ul>
                            </DetailSection>
                        ) : null}

                        {relations.length > 0 ? (
                            <DetailSection title="Dokumen terkait">
                                <ul className="flex flex-col divide-y divide-border border-y border-border">
                                    {relations.map((item) => {
                                        const detail = clean(item.context_detail) || clean(item.note);
                                        return (
                                            <li key={item.id} className="flex flex-col gap-1 py-3 text-sm">
                                                {clean(item.relation_status) ? (
                                                    <div>
                                                        <Badge variant="outline">{item.relation_status}</Badge>
                                                    </div>
                                                ) : null}
                                                {clean(item.target_title) ? (
                                                    <p className="font-medium break-words">{item.target_title}</p>
                                                ) : null}
                                                {detail ? (
                                                    <p className="text-muted-foreground whitespace-pre-line">
                                                        {detail}
                                                    </p>
                                                ) : null}
                                            </li>
                                        );
                                    })}
                                </ul>
                            </DetailSection>
                        ) : null}

                        {judicial_reviews.length > 0 ? (
                            <DetailSection title="Uji materi">
                                <ul className="flex flex-col divide-y divide-border border-y border-border">
                                    {judicial_reviews.map((item) => (
                                        <li key={item.id} className="flex flex-col gap-1 py-3 text-sm">
                                            {clean(item.review_status) ? (
                                                <div>
                                                    <Badge variant="outline">{item.review_status}</Badge>
                                                </div>
                                            ) : null}
                                            {clean(item.decision_summary) ? (
                                                <p className="font-medium break-words whitespace-pre-line">
                                                    {item.decision_summary}
                                                </p>
                                            ) : null}
                                            {clean(item.note) ? (
                                                <p className="text-muted-foreground whitespace-pre-line">{item.note}</p>
                                            ) : null}
                                        </li>
                                    ))}
                                </ul>
                            </DetailSection>
                        ) : null}

                        {subjects.length > 0 ? (
                            <DetailSection title="Subjek">
                                <div className="flex flex-wrap gap-2">
                                    {subjects.map((s) => (
                                        <Badge key={s.id} variant="secondary" className="h-7 px-3">
                                            {s.subject}
                                        </Badge>
                                    ))}
                                </div>
                            </DetailSection>
                        ) : null}
                    </div>

                    <aside className="flex flex-col gap-8 lg:sticky lg:top-24">
                        {coverFile ? (
                            <div className="overflow-hidden border border-border bg-muted">
                                <img
                                    src={`/common/dokumen/${encodeURIComponent(coverFile)}`}
                                    alt={document.title}
                                    className="w-full object-cover"
                                />
                            </div>
                        ) : null}

                        <DetailSection title="Lampiran">
                            {attachments.length > 0 ? (
                                <ul className="flex flex-col gap-2">
                                    {attachments.map((att) => {
                                        const file = att.file_path?.split('/').pop();
                                        return (
                                            <li key={att.id}>
                                                {file ? (
                                                    <FileLink file={file} label={att.title || file} />
                                                ) : att.external_url ? (
                                                    <a
                                                        href={att.external_url}
                                                        target="_blank"
                                                        rel="noreferrer"
                                                        className="flex min-h-12 items-center justify-between gap-4 border border-border px-4 py-3 text-sm font-medium transition-colors hover:bg-muted"
                                                    >
                                                        <span className="min-w-0 break-words">
                                                            {att.title || att.external_url}
                                                        </span>
                                                        <DownloadIcon className="size-4 shrink-0" aria-hidden="true" />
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
                        </DetailSection>
                    </aside>
                </PublicPageBody>
            </article>
        </PublicLayout>
    );
}

function buildMetadataRows({
    document,
    details,
    regulation,
    publication,
    decision,
    authors,
    typeLabel,
}: {
    document: Props['document'];
    details?: DocumentDetails;
    regulation?: RegulationData;
    publication?: PublicationData;
    decision?: DecisionData;
    authors: AuthorItem[];
    typeLabel?: string;
}): MetadataRow[] {
    const rows: MetadataRow[] = [];
    const add = (label: string, value?: string | null) => {
        rows.push({ label, value: clean(value) || '-' });
    };
    const addOptional = (label: string, value?: string | null) => {
        const cleaned = clean(value);
        if (cleaned) {
            rows.push({ label, value: cleaned });
        }
    };
    const formattedAuthors = formatAuthors(authors);
    const statusValue = clean(details?.legal_status) || clean(regulation?.last_status);
    const statusNote = clean(regulation?.status_note);

    switch (document.document_type_code) {
        case 1:
            add('Tipe Dokumen', typeLabel ?? 'Peraturan Perundang-undangan');
            add('Jenis Peraturan', details?.document_type);
            addOptional('Bentuk Peraturan', details?.document_form);
            if (
                clean(details?.document_type_abbreviation).toLowerCase() !== clean(details?.document_type).toLowerCase()
            ) {
                addOptional('Singkatan Jenis', details?.document_type_abbreviation);
            }
            add('Nomor Peraturan', regulation?.regulation_number);
            add('Tahun', document.publication_year);
            add('T.E.U. Badan / Pengarang', document.teu);
            addOptional('Pengarang', formattedAuthors);
            add('Tempat Penetapan', document.publication_place);
            add('Tanggal Penetapan', formatDate(regulation?.enacted_date, ''));
            add('Tanggal Pengundangan', formatDate(regulation?.promulgated_date, ''));
            addOptional('Tanggal Dibacakan', formatDate(regulation?.read_date, ''));
            add('Penandatanganan', regulation?.signatory);
            add('Pemrakarsa', clean(regulation?.initiative) || details?.initiator);
            add('Sumber', document.source);
            add('Urusan Pemerintahan', details?.government_affair);
            add('Bidang Hukum', details?.legal_field);
            add('Bahasa', details?.language);
            addOptional('Lokasi', details?.region);
            addOptional('Penerbit', details?.publisher);
            add('Status Peraturan', statusValue);
            if (statusNote && statusNote !== statusValue) {
                addOptional('Keterangan Status', statusNote);
            }
            return rows;

        case 2:
            add('Tipe Dokumen', typeLabel ?? 'Monografi Hukum');
            add('Jenis Monografi', details?.document_type);
            addOptional('Bentuk Dokumen', details?.document_form);
            add('T.E.U. Badan / Pengarang', document.teu);
            addOptional('Pengarang', formattedAuthors);
            add('Nomor Panggil', publication?.call_number);
            addOptional('Edisi', publication?.edition);
            addOptional('Cetakan', publication?.printing);
            add('Tempat Terbit', document.publication_place);
            add('Penerbit', details?.publisher);
            add('Tahun Terbit', document.publication_year);
            add('Deskripsi Fisik', publication?.physical_description);
            addOptional('Judul Seri', publication?.series_title);
            add('Klasifikasi', details?.classification);
            add('ISBN / ISSN', publication?.isbn);
            addOptional('Nomor Induk Buku', publication?.book_registration_number);
            addOptional('Jenis Bahan', details?.material_designation);
            addOptional('Frekuensi Terbit', details?.publication_frequency);
            addOptional('Pernyataan Tanggung Jawab', publication?.responsibility_statement);
            addOptional('Informasi Detail Spesifik', publication?.specific_detail_info);
            add('Anotasi', document.source);
            add('Sumber Perolehan', publication?.acquisition_source);
            add('Bahasa', details?.language);
            add('Bidang Hukum', details?.legal_field);
            addOptional('Lokasi', details?.region);
            return rows;

        case 3:
            add('Tipe Dokumen', typeLabel ?? 'Artikel Hukum');
            add('Jenis Artikel', details?.document_type);
            addOptional('Bentuk Dokumen', details?.document_form);
            add('T.E.U. Badan / Pengarang', document.teu);
            addOptional('Pengarang', formattedAuthors);
            add('Tahun', document.publication_year);
            add('Tanggal Artikel', formatDate(regulation?.enacted_date, ''));
            addOptional('Tempat Terbit', document.publication_place);
            addOptional('Penerbit', details?.publisher);
            add('Sumber', document.source);
            add('Bahasa', details?.language);
            add('Bidang Hukum', details?.legal_field);
            addOptional('Edisi', publication?.edition);
            addOptional('ISBN / ISSN', publication?.isbn);
            addOptional('Frekuensi Terbit', details?.publication_frequency);
            addOptional('Lokasi', details?.region);
            return rows;

        case 4:
            add('Tipe Dokumen', typeLabel ?? 'Putusan Pengadilan');
            add('Jenis Putusan', details?.document_type);
            addOptional('Bentuk Putusan', details?.document_form);
            add('Nomor Putusan', regulation?.regulation_number);
            add('Tahun', document.publication_year);
            add('T.E.U. Badan / Pengarang', document.teu);
            add('Pemohon', decision?.applicant);
            add('Termohon', decision?.respondent);
            add('Tempat Pengadilan', decision?.court_institution);
            add('Tempat Terbit', document.publication_place);
            add('Tanggal Penetapan', formatDate(regulation?.enacted_date, ''));
            addOptional('Tanggal Dibacakan', formatDate(regulation?.read_date, ''));
            add('Penandatanganan', regulation?.signatory);
            add('Klasifikasi', decision?.case_type);
            add('Tingkat Kasasi', decision?.sub_classification);
            add('Amar Putusan', decision?.verdict_status);
            addOptional('Berkekuatan Hukum Tetap', decision?.final_and_binding);
            addOptional('Sumber', document.source);
            add('Bahasa', details?.language);
            add('Bidang Hukum', details?.legal_field);
            addOptional('Status', statusValue);
            return rows;

        default:
            addOptional('Tipe Dokumen', typeLabel);
            addOptional('Jenis Dokumen', details?.document_type);
            addOptional('Nomor', regulation?.regulation_number);
            addOptional('Tahun', document.publication_year);
            addOptional('T.E.U. Badan / Pengarang', document.teu);
            addOptional('Pengarang', formattedAuthors);
            addOptional('Tempat Terbit', document.publication_place);
            addOptional('Penerbit', details?.publisher);
            addOptional('Sumber', document.source);
            addOptional('Bahasa', details?.language);
            addOptional('Bidang Hukum', details?.legal_field);
            addOptional('Status', statusValue);
            return rows;
    }
}

function formatAuthors(authors: AuthorItem[]): string {
    return authors
        .map((author) => {
            const name = clean(author.name);
            if (!name) return '';
            const meta = [clean(author.type), clean(author.category)].filter(Boolean).join(', ');
            return meta ? `${name} (${meta})` : name;
        })
        .filter(Boolean)
        .join('; ');
}

function clean(value?: string | null): string {
    return value?.trim() ?? '';
}

function DetailSection({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="flex flex-col gap-4">
            <h2 className="text-xl font-medium tracking-tight">{title}</h2>
            {children}
        </section>
    );
}

function FileLink({ file, label }: { file: string; label: string }) {
    return (
        <a
            href={`/common/dokumen/${encodeURIComponent(file)}`}
            target="_blank"
            rel="noreferrer"
            className="flex min-h-12 items-center justify-between gap-4 border border-border px-4 py-3 text-sm font-medium transition-colors hover:bg-muted"
        >
            <span className="min-w-0 break-words">{label}</span>
            <DownloadIcon className="size-4 shrink-0" aria-hidden="true" />
        </a>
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
