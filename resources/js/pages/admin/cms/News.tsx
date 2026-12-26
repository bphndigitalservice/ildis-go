import { useForm } from '@inertiajs/react';
import { type ColumnDef } from '@tanstack/react-table';
import { PlusIcon } from 'lucide-react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { CreateSheet } from '@/components/CreateSheet';
import { DocumentFileDrop } from '@/components/DocumentFileDrop';
import { GridEmpty, RecordsGrid, useInertiaLoading } from '@/components/RecordsGrid';
import { type DataGridFeatures } from '@/components/reui/data-grid/data-grid';
import { DataGridColumnHeader } from '@/components/reui/data-grid/data-grid-column-header';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Skeleton } from '@/components/ui/skeleton';
import { Textarea } from '@/components/ui/textarea';

interface NewsRow {
    id: number;
    title: string;
    is_published: boolean;
}

export default function NewsIndex({ news }: { news: NewsRow[] }) {
    const form = useForm<{ title: string; body: string; image: File | null; is_published: boolean }>({
        title: '',
        body: '',
        image: null,
        is_published: true,
    });
    const [createOpen, setCreateOpen] = useState(false);
    const loading = useInertiaLoading();

    useEffect(() => {
        if (Object.keys(form.errors).length > 0) setCreateOpen(true);
    }, [form.errors]);

    function submitCreate(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/cms/news', {
            forceFormData: true,
            onSuccess: () => {
                form.reset();
                setCreateOpen(false);
            },
        });
    }

    const columns = useMemo<ColumnDef<DataGridFeatures, NewsRow>[]>(
        () => [
            {
                accessorKey: 'title',
                header: ({ column }) => <DataGridColumnHeader title="Judul" column={column} />,
                cell: ({ row }) => <span className="font-medium">{row.original.title}</span>,
                meta: { skeleton: <Skeleton className="h-4 w-48" />, autoSize: true },
            },
            {
                id: 'status',
                accessorFn: (row) => (row.is_published ? 'Publik' : 'Draft'),
                header: ({ column }) => <DataGridColumnHeader title="Status" column={column} />,
                cell: ({ row }) => (
                    <Badge variant={row.original.is_published ? 'default' : 'outline'}>
                        {row.original.is_published ? 'Publik' : 'Draft'}
                    </Badge>
                ),
                meta: { skeleton: <Skeleton className="h-4 w-16" /> },
            },
        ],
        [],
    );

    return (
        <AdminLayout
            title="Berita"
            description="Kelola berita yang tampil di portal publik."
            actions={
                <Button type="button" onClick={() => setCreateOpen(true)}>
                    <PlusIcon data-icon="inline-start" />
                    Tambah Berita
                </Button>
            }
        >
            <Card>
                <CardHeader>
                    <CardTitle>Daftar Berita</CardTitle>
                </CardHeader>
                <CardContent className="min-w-0">
                    <RecordsGrid
                        data={news}
                        columns={columns}
                        getRowId={(row) => String(row.id)}
                        recordCount={news.length}
                        isLoading={loading}
                        emptyMessage={
                            <GridEmpty
                                title="Belum ada berita"
                                description="Tambah berita untuk mulai mengisi portal."
                                action={
                                    <Button type="button" size="sm" onClick={() => setCreateOpen(true)}>
                                        Tambah Berita
                                    </Button>
                                }
                            />
                        }
                    />
                </CardContent>
            </Card>

            <CreateSheet
                open={createOpen}
                onOpenChange={setCreateOpen}
                title="Tambah Berita"
                description="Publikasikan berita baru ke portal."
                formId="news-create"
                submitLabel="Publikasikan"
                processing={form.processing}
            >
                <form id="news-create" onSubmit={submitCreate}>
                    <FieldGroup>
                        <Field data-invalid={form.errors.title ? true : undefined}>
                            <FieldLabel htmlFor="news_title">Judul berita</FieldLabel>
                            <Input
                                id="news_title"
                                type="text"
                                required
                                value={form.data.title}
                                onChange={(e) => form.setData('title', e.target.value)}
                                aria-invalid={form.errors.title ? true : undefined}
                            />
                            {form.errors.title ? <FieldError>{form.errors.title}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.image ? true : undefined}>
                            <FieldLabel htmlFor="news_image">Gambar sampul</FieldLabel>
                            <DocumentFileDrop
                                id="news_image"
                                accept="image/png,image/jpeg,image/webp,.png,.jpg,.jpeg,.webp"
                                maxSize={10 * 1024 * 1024}
                                invalid={Boolean(form.errors.image)}
                                hint="Opsional. PNG, JPG, atau WebP, maksimal 10 MB."
                                pickLabel="Pilih gambar"
                                onFile={(file) => form.setData('image', file)}
                            />
                            {form.errors.image ? <FieldError>{form.errors.image}</FieldError> : null}
                        </Field>
                        <Field data-invalid={form.errors.body ? true : undefined}>
                            <FieldLabel htmlFor="news_body">Isi berita</FieldLabel>
                            <Textarea
                                id="news_body"
                                rows={4}
                                required
                                value={form.data.body}
                                onChange={(e) => form.setData('body', e.target.value)}
                                aria-invalid={form.errors.body ? true : undefined}
                            />
                            {form.errors.body ? <FieldError>{form.errors.body}</FieldError> : null}
                        </Field>
                    </FieldGroup>
                </form>
            </CreateSheet>
        </AdminLayout>
    );
}
