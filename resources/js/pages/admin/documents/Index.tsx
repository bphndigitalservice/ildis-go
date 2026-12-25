import { Link, router } from '@inertiajs/react';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

interface DocumentRow {
    id: number;
    document_type_code: number;
    title: string;
    slug?: string | null;
    publication_year?: string | null;
    is_published: boolean;
}

const typeLabels: Record<number, string> = {
    1: 'Peraturan',
    2: 'Monografi',
    3: 'Artikel',
    4: 'Putusan',
};

const typeItems = [
    { label: 'Semua Tipe', value: '' },
    { label: 'Peraturan', value: '1' },
    { label: 'Monografi', value: '2' },
    { label: 'Artikel', value: '3' },
    { label: 'Putusan', value: '4' },
];

export default function DocumentsIndex({
    documents = [],
    filters = { q: '', type: '' },
}: {
    documents: DocumentRow[];
    filters: { q: string; type: string };
}) {
    const [q, setQ] = useState(filters.q ?? '');
    const [type, setType] = useState(filters.type ?? '');

    function handleFilter(e: FormEvent) {
        e.preventDefault();
        router.get('/admin/documents', { q, type }, { preserveState: true });
    }

    return (
        <AdminLayout title="Dokumen Hukum">
            <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
                <form onSubmit={handleFilter} className="w-full lg:max-w-2xl">
                    <FieldGroup className="flex-row flex-wrap items-end gap-2">
                        <Field className="min-w-48 flex-1">
                            <FieldLabel htmlFor="admin-doc-q">Cari</FieldLabel>
                            <Input
                                id="admin-doc-q"
                                type="search"
                                value={q}
                                onChange={(e) => setQ(e.target.value)}
                                placeholder="Cari judul atau TEU..."
                            />
                        </Field>
                        <Field className="w-44">
                            <FieldLabel htmlFor="admin-doc-type">Tipe</FieldLabel>
                            <Select items={typeItems} value={type} onValueChange={(value) => setType(value ?? '')}>
                                <SelectTrigger id="admin-doc-type" className="w-full">
                                    <SelectValue />
                                </SelectTrigger>
                                <SelectContent>
                                    <SelectGroup>
                                        {typeItems.map((item) => (
                                            <SelectItem key={item.value || 'all'} value={item.value}>
                                                {item.label}
                                            </SelectItem>
                                        ))}
                                    </SelectGroup>
                                </SelectContent>
                            </Select>
                        </Field>
                        <Button type="submit">Filter</Button>
                    </FieldGroup>
                </form>

                <Button render={<Link href="/admin/documents/create" />} nativeButton={false}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Dokumen
                </Button>
            </div>

            <Card>
                <CardContent>
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead>ID</TableHead>
                                <TableHead>Tipe</TableHead>
                                <TableHead>Judul</TableHead>
                                <TableHead>Tahun</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead className="text-right">Aksi</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {documents.map((doc) => (
                                <TableRow key={doc.id}>
                                    <TableCell className="text-muted-foreground">{doc.id}</TableCell>
                                    <TableCell>
                                        {typeLabels[doc.document_type_code] ?? doc.document_type_code}
                                    </TableCell>
                                    <TableCell className="max-w-md whitespace-normal font-medium">
                                        {doc.title}
                                    </TableCell>
                                    <TableCell>{doc.publication_year ?? '-'}</TableCell>
                                    <TableCell>
                                        <Badge variant={doc.is_published ? 'default' : 'secondary'}>
                                            {doc.is_published ? 'Publik' : 'Draft'}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-2">
                                            <Button
                                                variant="link"
                                                size="sm"
                                                render={<Link href={`/admin/documents/${doc.id}/edit`} />}
                                                nativeButton={false}
                                            >
                                                Edit
                                            </Button>
                                            <Button
                                                type="button"
                                                variant="destructive"
                                                size="sm"
                                                onClick={() => router.delete(`/admin/documents/${doc.id}`)}
                                            >
                                                Hapus
                                            </Button>
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))}
                            {documents.length === 0 ? (
                                <TableRow>
                                    <TableCell colSpan={6} className="py-8 text-center text-muted-foreground">
                                        Belum ada dokumen.
                                    </TableCell>
                                </TableRow>
                            ) : null}
                        </TableBody>
                    </Table>
                </CardContent>
            </Card>
        </AdminLayout>
    );
}
