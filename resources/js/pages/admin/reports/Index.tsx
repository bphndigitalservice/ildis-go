import { useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

interface VerificationNote {
    id: number;
    document_id: number;
    note: string;
    created_at?: string | null;
}

interface ActivityLog {
    id: number;
    action?: string | null;
    description?: string | null;
    created_at?: string | null;
}

interface VisitorStat {
    id: number;
    stat_type: string;
    stat_date: string;
    total_visits: number;
    unique_visits: number;
}

export default function ReportsIndex({
    verification_notes = [],
    activity_logs = [],
    visitor_stats = [],
}: {
    verification_notes: VerificationNote[];
    activity_logs: ActivityLog[];
    visitor_stats: VisitorStat[];
}) {
    const [feedMessage, setFeedMessage] = useState<string | null>(null);
    const [loading, setLoading] = useState(false);

    async function triggerFeed() {
        setLoading(true);
        setFeedMessage(null);
        try {
            const res = await fetch('/admin/reports/feed', {
                method: 'POST',
                headers: { 'X-Requested-With': 'XMLHttpRequest' },
            });
            const data = await res.json();
            setFeedMessage(
                res.ok ? `Feed JDIHN berhasil diperbarui (${data.count} dokumen).` : `Gagal memperbarui feed.`,
            );
        } finally {
            setLoading(false);
        }
    }

    return (
        <AdminLayout title="Laporan, Audit & Feed JDIHN">
            <Card>
                <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-4">
                    <div className="flex flex-col gap-1">
                        <CardTitle>Integrasi Feed JDIHN</CardTitle>
                        <CardDescription>
                            Regenerasi file <code>/feed/document.json</code> secara manual dari dokumen yang sudah
                            terpublikasi.
                        </CardDescription>
                    </div>
                    <Button type="button" onClick={triggerFeed} disabled={loading}>
                        {loading ? <Spinner data-icon="inline-start" /> : null}
                        {loading ? 'Memproses...' : 'Generate Feed JDIHN'}
                    </Button>
                </CardHeader>
                {feedMessage ? (
                    <CardContent>
                        <Alert>
                            <AlertDescription>{feedMessage}</AlertDescription>
                        </Alert>
                    </CardContent>
                ) : null}
            </Card>

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
                <Card>
                    <CardHeader>
                        <CardTitle>Catatan Verifikasi Terbaru</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <ul className="flex flex-col text-sm">
                            {verification_notes.map((n) => (
                                <li key={n.id} className="border-b py-2 last:border-b-0">
                                    <span className="mr-2 font-mono text-xs text-muted-foreground">
                                        Doc #{n.document_id}
                                    </span>
                                    {n.note}
                                </li>
                            ))}
                            {verification_notes.length === 0 ? (
                                <li className="py-4 text-muted-foreground">Belum ada catatan verifikasi.</li>
                            ) : null}
                        </ul>
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Statistik Pengunjung</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>Periode</TableHead>
                                    <TableHead>Tanggal</TableHead>
                                    <TableHead className="text-right">Total</TableHead>
                                    <TableHead className="text-right">Unik</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {visitor_stats.map((s) => (
                                    <TableRow key={s.id}>
                                        <TableCell>{s.stat_type}</TableCell>
                                        <TableCell className="text-muted-foreground">{s.stat_date}</TableCell>
                                        <TableCell className="text-right">{s.total_visits}</TableCell>
                                        <TableCell className="text-right">{s.unique_visits}</TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </CardContent>
                </Card>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Log Aktivitas ({activity_logs.length})</CardTitle>
                </CardHeader>
                <CardContent>
                    <ul className="flex flex-col text-sm">
                        {activity_logs.map((l) => (
                            <li key={l.id} className="flex justify-between gap-4 border-b py-2 last:border-b-0">
                                <span className="flex min-w-0 flex-wrap items-center gap-2">
                                    <Badge variant="secondary">{l.action}</Badge>
                                    {l.description}
                                </span>
                                <span className="shrink-0 text-xs text-muted-foreground">{l.created_at ?? ''}</span>
                            </li>
                        ))}
                    </ul>
                </CardContent>
            </Card>
        </AdminLayout>
    );
}
