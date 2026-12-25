import { Head } from '@inertiajs/react';
import PublicLayout from '../../components/PublicLayout';

interface Props {
    document: {
        id: number;
        title: string;
        teu?: string | null;
        publication_year?: string | null;
        publication_place?: string | null;
        source?: string | null;
        abstract?: string | null;
        view_count: number;
    };
    regulation?: { regulation_number?: string | null; signatory?: string | null; status_note?: string | null } | null;
    attachments: Array<{ id: number; title: string; file_path?: string | null }>;
    subjects: Array<{ id: number; subject: string }>;
}

export default function DocumentShow({ document, regulation, attachments = [], subjects = [] }: Props) {
    return (
        <PublicLayout>
            <Head title={document.title} />
            <article className="rounded-2xl bg-white border border-slate-200 p-8">
                <h1 className="text-2xl font-bold text-slate-900 mb-4">{document.title}</h1>
                <dl className="grid sm:grid-cols-2 gap-4 text-sm border-t border-slate-100 pt-4 mb-6">
                    {regulation?.regulation_number && (
                        <div>
                            <dt className="text-slate-500">Nomor Peraturan</dt>
                            <dd className="font-medium">{regulation.regulation_number}</dd>
                        </div>
                    )}
                    {document.publication_year && (
                        <div>
                            <dt className="text-slate-500">Tahun</dt>
                            <dd className="font-medium">{document.publication_year}</dd>
                        </div>
                    )}
                    {document.teu && (
                        <div>
                            <dt className="text-slate-500">T.E.U.</dt>
                            <dd className="font-medium">{document.teu}</dd>
                        </div>
                    )}
                    {document.source && (
                        <div>
                            <dt className="text-slate-500">Sumber</dt>
                            <dd className="font-medium">{document.source}</dd>
                        </div>
                    )}
                </dl>

                {document.abstract && (
                    <section className="mb-6">
                        <h2 className="text-sm font-semibold text-slate-700 mb-2">Abstrak</h2>
                        <p className="text-sm text-slate-600 whitespace-pre-line">{document.abstract}</p>
                    </section>
                )}

                {subjects.length > 0 && (
                    <section className="mb-6">
                        <h2 className="text-sm font-semibold text-slate-700 mb-2">Subjek</h2>
                        <div className="flex flex-wrap gap-2">
                            {subjects.map((s) => (
                                <span key={s.id} className="rounded-full bg-slate-100 px-3 py-1 text-xs text-slate-700">
                                    {s.subject}
                                </span>
                            ))}
                        </div>
                    </section>
                )}

                {attachments.length > 0 && (
                    <section>
                        <h2 className="text-sm font-semibold text-slate-700 mb-2">Lampiran</h2>
                        <ul className="space-y-2">
                            {attachments.map((att) => {
                                const file = att.file_path?.split('/').pop();
                                return (
                                    <li key={att.id}>
                                        {file ? (
                                            <a
                                                href={`/common/dokumen/${encodeURIComponent(file)}`}
                                                className="text-sm text-blue-600 hover:underline"
                                                target="_blank"
                                                rel="noreferrer"
                                            >
                                                {att.title || file}
                                            </a>
                                        ) : (
                                            <span className="text-sm text-slate-600">{att.title}</span>
                                        )}
                                    </li>
                                );
                            })}
                        </ul>
                    </section>
                )}
            </article>
        </PublicLayout>
    );
}
