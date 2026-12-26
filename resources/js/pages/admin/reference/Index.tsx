import { Link, router, useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

interface NamedItem {
    id: number;
    name: string;
}

export default function ReferenceIndex({
    document_types = [],
    legal_fields = [],
    languages = [],
    publishers = [],
    initiators = [],
}: {
    document_types: NamedItem[];
    legal_fields: NamedItem[];
    languages: NamedItem[];
    publishers: NamedItem[];
    initiators: NamedItem[];
}) {
    const form = useForm({ name: '' });

    function submitLegalField(e: FormEvent) {
        e.preventDefault();
        form.post('/admin/reference/legal-fields', { onSuccess: () => form.reset() });
    }

    return (
        <AdminLayout title="Data Referensi & Taksonomi">
            <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
                <Card>
                    <CardHeader>
                        <CardTitle>Bidang Hukum ({legal_fields.length})</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        <form onSubmit={submitLegalField}>
                            <FieldGroup className="flex-row items-end gap-2">
                                <Field className="flex-1">
                                    <FieldLabel htmlFor="legal_field_name">Nama bidang hukum</FieldLabel>
                                    <Input
                                        id="legal_field_name"
                                        type="text"
                                        required
                                        placeholder="Nama bidang hukum baru..."
                                        value={form.data.name}
                                        onChange={(e) => form.setData('name', e.target.value)}
                                    />
                                </Field>
                                <Button type="submit" disabled={form.processing}>
                                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                    Tambah
                                </Button>
                            </FieldGroup>
                        </form>
                        <ul className="flex flex-col">
                            {legal_fields.map((item) => (
                                <li
                                    key={item.id}
                                    className="flex items-center justify-between gap-2 border-b py-2 last:border-b-0"
                                >
                                    <span>{item.name}</span>
                                    <Button
                                        type="button"
                                        variant="destructive"
                                        size="sm"
                                        onClick={() => router.delete(`/admin/reference/legal-fields/${item.id}`)}
                                    >
                                        Hapus
                                    </Button>
                                </li>
                            ))}
                        </ul>
                    </CardContent>
                </Card>

                <Card>
                    <CardHeader>
                        <CardTitle>Ringkasan Master Referensi</CardTitle>
                    </CardHeader>
                    <CardContent>
                        <dl className="flex flex-col">
                            <div className="flex justify-between border-b py-2.5">
                                <dt className="text-muted-foreground">Jenis Dokumen</dt>
                                <dd className="flex items-center gap-2">
                                    <span className="font-semibold">{document_types.length}</span>
                                    <Button
                                        variant="link"
                                        size="sm"
                                        render={<Link href="/admin/document-types" />}
                                        nativeButton={false}
                                    >
                                        Kelola
                                    </Button>
                                </dd>
                            </div>
                            <div className="flex justify-between border-b py-2.5">
                                <dt className="text-muted-foreground">Bahasa</dt>
                                <dd className="font-semibold">{languages.length}</dd>
                            </div>
                            <div className="flex justify-between border-b py-2.5">
                                <dt className="text-muted-foreground">Penerbit</dt>
                                <dd className="font-semibold">{publishers.length}</dd>
                            </div>
                            <div className="flex justify-between py-2.5">
                                <dt className="text-muted-foreground">Pemrakarsa</dt>
                                <dd className="font-semibold">{initiators.length}</dd>
                            </div>
                        </dl>
                    </CardContent>
                </Card>
            </div>
        </AdminLayout>
    );
}
