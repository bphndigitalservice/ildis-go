import { Link, useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { DocumentFileDrop } from '@/components/DocumentFileDrop';
import { LazyImage } from '@/components/LazyImage';
import { type NewsCoverPayload } from '@/components/NewsCover';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { DatePicker } from '@/components/ui/date-picker';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { WysiwygEditor } from '@/components/WysiwygEditor';

interface NewsItem {
    id: number;
    title: string;
    body: string;
    published_date: string;
    is_published: boolean;
    cover?: NewsCoverPayload | null;
}

const statusItems = [
    { label: 'Publik', value: '1' },
    { label: 'Draft', value: '0' },
];

function dateValue(value?: string | null): string {
    return value ? value.slice(0, 10) : '';
}

export default function NewsForm({ item }: { item?: NewsItem | null }) {
    const isEdit = Boolean(item);
    const form = useForm<{
        published_date: string;
        title: string;
        body: string;
        image: File | null;
        is_published: boolean;
    }>({
        published_date: dateValue(item?.published_date),
        title: item?.title ?? '',
        body: item?.body ?? '',
        image: null,
        is_published: item?.is_published ?? true,
    });

    function submit(e: FormEvent) {
        e.preventDefault();
        if (isEdit && item) {
            form.put(`/admin/cms/news/${item.id}`, { forceFormData: true });
            return;
        }
        form.post('/admin/cms/news', { forceFormData: true });
    }

    return (
        <AdminLayout
            title={isEdit ? 'Ubah Berita' : 'Tambah Berita'}
            description={item?.title}
            crumbs={[{ href: '/admin/cms/news', label: 'Berita' }]}
        >
            <Card className="max-w-2xl">
                <CardHeader>
                    <CardTitle>{isEdit ? 'Form Ubah Berita' : 'Form Tambah Berita'}</CardTitle>
                </CardHeader>
                <CardContent>
                    <form onSubmit={submit}>
                        <FieldGroup>
                            <Field data-invalid={form.errors.published_date ? true : undefined}>
                                <FieldLabel htmlFor="published_date">Tanggal</FieldLabel>
                                <DatePicker
                                    id="published_date"
                                    required
                                    value={form.data.published_date}
                                    placeholder="Pilih tanggal berita"
                                    invalid={Boolean(form.errors.published_date)}
                                    onChange={(value) => form.setData('published_date', value)}
                                />
                                {form.errors.published_date ? (
                                    <FieldError>{form.errors.published_date}</FieldError>
                                ) : null}
                            </Field>

                            <Field data-invalid={form.errors.title ? true : undefined}>
                                <FieldLabel htmlFor="title">Judul</FieldLabel>
                                <Input
                                    id="title"
                                    type="text"
                                    required
                                    value={form.data.title}
                                    onChange={(e) => form.setData('title', e.target.value)}
                                    aria-invalid={form.errors.title ? true : undefined}
                                />
                                {form.errors.title ? <FieldError>{form.errors.title}</FieldError> : null}
                            </Field>

                            <Field data-invalid={form.errors.body ? true : undefined}>
                                <FieldLabel
                                    id="body-label"
                                    htmlFor="body"
                                    onClick={() => document.getElementById('body')?.focus()}
                                >
                                    Isi berita
                                </FieldLabel>
                                <WysiwygEditor
                                    id="body"
                                    labelledBy="body-label"
                                    value={form.data.body}
                                    invalid={Boolean(form.errors.body)}
                                    onChange={(html) => form.setData('body', html)}
                                />
                                {form.errors.body ? <FieldError>{form.errors.body}</FieldError> : null}
                            </Field>

                            <Field data-invalid={form.errors.image ? true : undefined}>
                                <FieldLabel htmlFor="image">Gambar sampul</FieldLabel>
                                {isEdit && item?.cover?.has_cover && item.cover.url ? (
                                    <LazyImage
                                        src={item.cover.url}
                                        alt={item.title}
                                        blurhash={item.cover.blurhash}
                                        className="max-h-48 w-full border border-border object-cover"
                                    />
                                ) : null}
                                <DocumentFileDrop
                                    id="image"
                                    accept="image/png,image/jpeg,image/webp,.png,.jpg,.jpeg,.webp"
                                    maxSize={10 * 1024 * 1024}
                                    invalid={Boolean(form.errors.image)}
                                    existingFileName={item?.cover?.has_cover ? 'Sampul saat ini' : null}
                                    hint="Opsional. PNG, JPG, atau WebP, maksimal 10 MB."
                                    pickLabel="Pilih gambar"
                                    onFile={(file) => form.setData('image', file)}
                                />
                                {form.errors.image ? <FieldError>{form.errors.image}</FieldError> : null}
                            </Field>

                            <Field data-invalid={form.errors.is_published ? true : undefined}>
                                <FieldLabel htmlFor="is_published">Status</FieldLabel>
                                <Select
                                    items={statusItems}
                                    value={form.data.is_published ? '1' : '0'}
                                    onValueChange={(value) => form.setData('is_published', value === '1')}
                                >
                                    <SelectTrigger id="is_published" className="w-full">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        <SelectGroup>
                                            {statusItems.map((status) => (
                                                <SelectItem key={status.value} value={status.value}>
                                                    {status.label}
                                                </SelectItem>
                                            ))}
                                        </SelectGroup>
                                    </SelectContent>
                                </Select>
                                {form.errors.is_published ? <FieldError>{form.errors.is_published}</FieldError> : null}
                            </Field>

                            <div className="flex gap-2">
                                <Button type="submit" disabled={form.processing}>
                                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                    {isEdit ? 'Ubah' : 'Simpan'}
                                </Button>
                                <Button variant="outline" render={<Link href="/admin/cms/news" />} nativeButton={false}>
                                    Batal
                                </Button>
                            </div>
                        </FieldGroup>
                    </form>
                </CardContent>
            </Card>
        </AdminLayout>
    );
}
