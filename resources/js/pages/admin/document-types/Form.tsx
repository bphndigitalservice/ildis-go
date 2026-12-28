import { Link } from '@inertiajs/react';

import { AdminLayout } from '@/components/AdminLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

import { type ParentOption } from './shared';

interface DocumentTypeData {
    id: number;
    code: string;
    parent_id?: number | null;
    name: string;
    abbreviation: string;
    status?: string | null;
}

export default function DocumentTypeFormPage({
    document_type,
}: {
    document_type?: DocumentTypeData | null;
    parents?: ParentOption[];
}) {
    const isEdit = Boolean(document_type);

    return (
        <AdminLayout
            title="Tipe Dokumen"
            description="Katalog tipe dokumen JDIHN hanya dapat dilihat."
            crumbs={
                isEdit && document_type
                    ? [
                          { href: '/admin/document-types', label: 'Tipe Dokumen' },
                          { href: `/admin/document-types/${document_type.id}`, label: document_type.name },
                      ]
                    : [{ href: '/admin/document-types', label: 'Tipe Dokumen' }]
            }
        >
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>Katalog terkunci</CardTitle>
                    <CardDescription>
                        Tipe dokumen mengikuti katalog JDIHN dan tidak dapat ditambah, diubah, atau dihapus.
                    </CardDescription>
                </CardHeader>
                <CardContent>
                    <Button
                        variant="outline"
                        render={
                            <Link
                                href={
                                    isEdit && document_type
                                        ? `/admin/document-types/${document_type.id}`
                                        : '/admin/document-types'
                                }
                            />
                        }
                        nativeButton={false}
                    >
                        Kembali
                    </Button>
                </CardContent>
            </Card>
        </AdminLayout>
    );
}
