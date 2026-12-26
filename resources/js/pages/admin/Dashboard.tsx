import { Link } from '@inertiajs/react';

import { AdminLayout } from '@/components/AdminLayout';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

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
        { label: 'Masukan Menunggu', value: summary.pending_feedback, href: '/admin/cms/settings' },
    ];

    return (
        <AdminLayout title="Dashboard">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {cards.map((card) => (
                    <Link key={card.label} href={card.href} className="block">
                        <Card>
                            <CardHeader>
                                <CardDescription>{card.label}</CardDescription>
                                <CardTitle className="text-3xl font-semibold tabular-nums">{card.value}</CardTitle>
                            </CardHeader>
                        </Card>
                    </Link>
                ))}
            </div>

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
                                        <Badge variant="secondary">{log.action ?? 'event'}</Badge>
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
