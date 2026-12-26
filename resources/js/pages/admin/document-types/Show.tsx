import { Link, router } from '@inertiajs/react';

import { AdminLayout } from '@/components/AdminLayout';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatDateTime } from '@/lib/datetime';

interface DocumentTypeData {
    id: number;
    code: string;
    parent_id?: number | null;
    name: string;
    abbreviation: string;
    status?: string | null;
    is_integrated: boolean;
    created_by?: number | null;
    updated_by?: number | null;
    created_at?: string | null;
    updated_at?: string | null;
}

export default function DocumentTypeShow({
    document_type,
    parent,
}: {
    document_type: DocumentTypeData;
    parent?: { id: number; name: string } | null;
}) {
    function destroy() {
        if (!window.confirm('Yakin menghapus data ini?')) {
            return;
        }
        router.delete(`/admin/document-types/${document_type.id}`);
    }

    const rows = [
        { label: 'ID', value: String(document_type.id) },
        { label: 'Kode', value: document_type.code },
        { label: 'Induk', value: parent?.name ?? '-' },
        { label: 'Nama', value: document_type.name },
        { label: 'Singkatan', value: document_type.abbreviation },
        { label: 'Status', value: document_type.status ?? '-' },
        { label: 'Integrasi', value: document_type.is_integrated ? 'Ya' : 'Tidak' },
        { label: 'Dibuat oleh', value: document_type.created_by ? String(document_type.created_by) : '-' },
        { label: 'Diubah oleh', value: document_type.updated_by ? String(document_type.updated_by) : '-' },
        { label: 'Dibuat pada', value: formatDateTime(document_type.created_at) },
        { label: 'Diubah pada', value: formatDateTime(document_type.updated_at) },
    ];

    return (
        <AdminLayout
            title={document_type.name}
            crumbs={[{ href: '/admin/document-types', label: 'Tipe Dokumen' }]}
            actions={
                <>
                    <Button
                        variant="outline"
                        className="dark:bg-background"
                        render={<Link href="/admin/document-types" />}
                        nativeButton={false}
                    >
                        Kembali
                    </Button>
                    <Button
                        type="button"
                        variant="outline"
                        className="text-destructive hover:text-destructive dark:bg-background"
                        onClick={destroy}
                    >
                        Hapus
                    </Button>
                    <Button
                        render={<Link href={`/admin/document-types/${document_type.id}/edit`} />}
                        nativeButton={false}
                    >
                        Ubah
                    </Button>
                </>
            }
        >
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>Detail Data Tipe Dokumen</CardTitle>
                </CardHeader>
                <CardContent>
                    <dl className="flex flex-col">
                        {rows.map((row) => (
                            <div key={row.label} className="flex justify-between gap-4 border-b py-2.5 last:border-b-0">
                                <dt className="text-muted-foreground">{row.label}</dt>
                                <dd className="text-right font-medium">
                                    {row.label === 'Status' && document_type.status ? (
                                        <Badge variant={document_type.status === 'Publish' ? 'default' : 'secondary'}>
                                            {document_type.status}
                                        </Badge>
                                    ) : (
                                        row.value
                                    )}
                                </dd>
                            </div>
                        ))}
                    </dl>
                </CardContent>
            </Card>
        </AdminLayout>
    );
}
