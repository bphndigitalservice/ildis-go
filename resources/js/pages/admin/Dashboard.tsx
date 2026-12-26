import { Link } from '@inertiajs/react';
import { ArrowRightIcon } from 'lucide-react';

import { AdminLayout } from '@/components/AdminLayout';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

interface Summary {
    total_documents: number;
    published_documents: number;
    unpublished_documents: number;
    draft_regulations: number;
    total_users: number;
    pending_feedback: number;
}

interface ActivityLog {
    id: number;
    controller?: string | null;
    action?: string | null;
    description?: string | null;
    created_at?: string | null;
}

export default function Dashboard({ summary, recent_logs = [] }: { summary: Summary; recent_logs: ActivityLog[] }) {
    const cards = [
        { label: 'Total Dokumen', value: summary.total_documents, href: '/admin/documents' },
        { label: 'Terpublikasi', value: summary.published_documents, href: '/admin/documents' },
        { label: 'Belum Dipublikasi', value: summary.unpublished_documents, href: '/admin/documents' },
        { label: 'Rancangan PUU', value: summary.draft_regulations, href: '/admin/legislation' },
        { label: 'Pengguna', value: summary.total_users, href: '/admin/users' },
        { label: 'Masukan Menunggu', value: summary.pending_feedback, href: '/admin/cms/feedback' },
    ];

    return (
        <AdminLayout title="Dasbor" description="Ringkasan dokumen, rancangan, pengguna, dan masukan.">
            <ul className="grid grid-cols-1 gap-px bg-border p-px sm:grid-cols-2 lg:grid-cols-3">
                {cards.map((card) => (
                    <li key={card.label} className="bg-background">
                        <Link
                            href={card.href}
                            className="group flex h-full flex-col gap-2 p-5 outline-none transition-colors hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
                        >
                            <span className="flex items-center justify-between gap-2 text-sm text-muted-foreground">
                                {card.label}
                                <ArrowRightIcon
                                    className="size-4 shrink-0 transition-transform group-hover:translate-x-0.5 group-hover:text-foreground motion-reduce:transition-none"
                                    aria-hidden="true"
                                />
                            </span>
                            <span className="text-3xl font-medium tracking-tighter">
                                {card.value.toLocaleString('id-ID')}
                            </span>
                        </Link>
                    </li>
                ))}
            </ul>

            <Card>
                <CardHeader>
                    <CardTitle>Aktivitas Terbaru</CardTitle>
                </CardHeader>
                <CardContent>
                    {recent_logs.length === 0 ? (
                        <p className="text-sm text-muted-foreground">Belum ada aktivitas tercatat.</p>
                    ) : (
                        <ul className="flex flex-col">
                            {recent_logs.map((log) => (
                                <li
                                    key={log.id}
                                    className="flex items-center justify-between gap-4 border-b py-2.5 last:border-b-0"
                                >
                                    <div className="flex min-w-0 flex-wrap items-center gap-2">
                                        <Badge variant="outline">{log.action ?? 'event'}</Badge>
                                        <span className="text-sm">{log.description ?? '-'}</span>
                                    </div>
                                    <span className="shrink-0 text-xs text-muted-foreground">
                                        {log.created_at ?? ''}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    )}
                </CardContent>
            </Card>
        </AdminLayout>
    );
}
