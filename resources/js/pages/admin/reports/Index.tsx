import { router } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { useMemo, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { Badge } from '@/components/reui/badge';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Frame, FrameDescription, FrameHeader, FramePanel, FrameTitle } from '@/components/reui/frame';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Skeleton } from '@/components/ui/skeleton';
import { Spinner } from '@/components/ui/spinner';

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
    verification_notes,
    activity_logs,
    visitor_stats,
}: {
    verification_notes: VerificationNote[];
    activity_logs: ActivityLog[];
    visitor_stats: VisitorStat[];
}) {
    const [feedMessage, setFeedMessage] = useState<string | null>(null);
    const [loading, setLoading] = useState(false);
    const gridLoading = useInertiaLoading();

    const columns = useMemo<ColumnDef<DataGridFeatures, VisitorStat>[]>(
        () => [
            {
                accessorKey: 'stat_type',
                header: ({ column }) => <DataGridColumnHeader title="Periode" column={column} />,
                meta: { skeleton: <Skeleton className="h-4 w-20" /> },
            },
            {
                accessorKey: 'stat_date',
                header: ({ column }) => <DataGridColumnHeader title="Tanggal" column={column} />,
                cell: ({ row }) => <span className="text-muted-foreground">{row.original.stat_date}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-24" />, autoSize: true },
            },
            {
                accessorKey: 'total_visits',
                header: ({ column }) => <DataGridColumnHeader title="Total" column={column} />,
                meta: {
                    headerClassName: 'text-end [&>div]:justify-end',
                    cellClassName: 'text-end tabular-nums',
                    skeleton: <Skeleton className="h-4 w-12" />,
                },
            },
            {
                accessorKey: 'unique_visits',
                header: ({ column }) => <DataGridColumnHeader title="Unik" column={column} />,
                meta: {
                    headerClassName: 'text-end [&>div]:justify-end',
                    cellClassName: 'text-end tabular-nums',
                    skeleton: <Skeleton className="h-4 w-12" />,
                },
            },
        ],
        [],
    );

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
            <Frame spacing="default">
                <FramePanel>
                    <FrameHeader className="flex flex-row flex-wrap items-start justify-between gap-4">
                        <div className="flex flex-col gap-0.5">
                            <FrameTitle>Integrasi Feed JDIHN</FrameTitle>
                            <FrameDescription>
                                Regenerasi file /feed/document.json dari dokumen yang sudah terpublikasi.
                            </FrameDescription>
                        </div>
                        <Button type="button" size="sm" onClick={triggerFeed} disabled={loading}>
                            {loading ? <Spinner data-icon="inline-start" /> : null}
                            {loading ? 'Memproses...' : 'Generate Feed'}
                        </Button>
                    </FrameHeader>
                    {feedMessage ? (
                        <Alert>
                            <AlertDescription>{feedMessage}</AlertDescription>
                        </Alert>
                    ) : null}
                </FramePanel>
            </Frame>

            <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
                <Frame spacing="default">
                    <FramePanel>
                        <FrameHeader>
                            <FrameTitle>Catatan Verifikasi Terbaru</FrameTitle>
                        </FrameHeader>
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
                                <li>
                                    <GridEmpty
                                        title="Belum ada catatan verifikasi"
                                        description="Catatan verifikasi dokumen akan tampil di sini."
                                        action={
                                            <Button
                                                type="button"
                                                size="sm"
                                                variant="outline"
                                                onClick={() => router.reload()}
                                            >
                                                Coba lagi
                                            </Button>
                                        }
                                    />
                                </li>
                            ) : null}
                        </ul>
                    </FramePanel>
                </Frame>

                <Frame spacing="default">
                    <FramePanel className="min-w-0">
                        <FrameHeader>
                            <FrameTitle>Statistik Pengunjung</FrameTitle>
                        </FrameHeader>
                        <RecordsGrid
                            data={visitor_stats}
                            columns={columns}
                            getRowId={(row) => String(row.id)}
                            recordCount={visitor_stats.length}
                            isLoading={gridLoading}
                            emptyMessage={
                                <GridEmpty
                                    title="Belum ada statistik"
                                    description="Kunjungan tercatat akan tampil di sini."
                                    action={
                                        <Button
                                            type="button"
                                            size="sm"
                                            variant="outline"
                                            onClick={() => router.reload()}
                                        >
                                            Coba lagi
                                        </Button>
                                    }
                                />
                            }
                        />
                    </FramePanel>
                </Frame>
            </div>

            <Frame spacing="default">
                <FramePanel>
                    <FrameHeader>
                        <FrameTitle>Log Aktivitas</FrameTitle>
                    </FrameHeader>
                    {activity_logs.length === 0 ? (
                        <GridEmpty
                            title="Belum ada log aktivitas"
                            description="Aktivitas admin akan tampil di sini."
                            action={
                                <Button type="button" size="sm" variant="outline" onClick={() => router.reload()}>
                                    Coba lagi
                                </Button>
                            }
                        />
                    ) : (
                        <ul className="flex flex-col text-sm">
                            {activity_logs.map((l) => (
                                <li key={l.id} className="flex justify-between gap-4 border-b py-2 last:border-b-0">
                                    <span className="flex min-w-0 flex-wrap items-center gap-2">
                                        <Badge variant="outline">{l.action}</Badge>
                                        {l.description}
                                    </span>
                                    <span className="shrink-0 text-xs text-muted-foreground">{l.created_at ?? ''}</span>
                                </li>
                            ))}
                        </ul>
                    )}
                </FramePanel>
            </Frame>
        </AdminLayout>
    );
}
