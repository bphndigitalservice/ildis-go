import { router, useForm } from '@inertiajs/react';
import { type FormEvent } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Textarea } from '@/components/ui/textarea';

interface NewsRow {
    id: number;
    title: string;
    is_published: boolean;
}

interface SettingRow {
    id: number;
    key: string;
    value?: string | null;
}

interface FeedbackRow {
    id: number;
    sender_name: string;
    comment: string;
    status: string;
}

export default function CmsIndex({
    news = [],
    settings = [],
    feedback = [],
}: {
    news: NewsRow[];
    settings: SettingRow[];
    feedback: FeedbackRow[];
}) {
    const newsForm = useForm({ title: '', body: '', is_published: true });
    const settingForm = useForm({ key: '', value: '' });

    function submitNews(e: FormEvent) {
        e.preventDefault();
        newsForm.post('/admin/cms/news', { onSuccess: () => newsForm.reset() });
    }

    function submitSetting(e: FormEvent) {
        e.preventDefault();
        settingForm.post('/admin/cms/settings', { onSuccess: () => settingForm.reset() });
    }

    return (
        <AdminLayout title="CMS, Berita & Moderasi">
            <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
                <Card>
                    <CardHeader>
                        <CardTitle>Berita ({news.length})</CardTitle>
                    </CardHeader>
                    <CardContent className="flex flex-col gap-4">
                        <form onSubmit={submitNews}>
                            <FieldGroup>
                                <Field>
                                    <FieldLabel htmlFor="news_title">Judul berita</FieldLabel>
                                    <Input
                                        id="news_title"
                                        type="text"
                                        required
                                        placeholder="Judul berita"
                                        value={newsForm.data.title}
                                        onChange={(e) => newsForm.setData('title', e.target.value)}
                                    />
                                </Field>
                                <Field>
                                    <FieldLabel htmlFor="news_body">Isi berita</FieldLabel>
                                    <Textarea
                                        id="news_body"
                                        rows={3}
                                        required
                                        placeholder="Isi berita"
                                        value={newsForm.data.body}
                                        onChange={(e) => newsForm.setData('body', e.target.value)}
                                    />
                                </Field>
                                <Button type="submit" disabled={newsForm.processing}>
                                    {newsForm.processing ? <Spinner data-icon="inline-start" /> : null}
                                    Publikasikan Berita
                                </Button>
                            </FieldGroup>
                        </form>
                        <ul className="flex flex-col">
                            {news.map((n) => (
                                <li
                                    key={n.id}
                                    className="flex items-center justify-between gap-2 border-b py-2 last:border-b-0"
                                >
                                    <span>{n.title}</span>
                                    <Badge variant={n.is_published ? 'default' : 'secondary'}>
                                        {n.is_published ? 'Publik' : 'Draft'}
                                    </Badge>
                                </li>
                            ))}
                        </ul>
                    </CardContent>
                </Card>

                <div className="flex flex-col gap-6">
                    <Card>
                        <CardHeader>
                            <CardTitle>Pengaturan Situs</CardTitle>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-4">
                            <form onSubmit={submitSetting}>
                                <FieldGroup className="flex-row flex-wrap items-end gap-2">
                                    <Field className="w-32">
                                        <FieldLabel htmlFor="setting_key">Key</FieldLabel>
                                        <Input
                                            id="setting_key"
                                            type="text"
                                            required
                                            placeholder="Key"
                                            value={settingForm.data.key}
                                            onChange={(e) => settingForm.setData('key', e.target.value)}
                                        />
                                    </Field>
                                    <Field className="min-w-32 flex-1">
                                        <FieldLabel htmlFor="setting_value">Value</FieldLabel>
                                        <Input
                                            id="setting_value"
                                            type="text"
                                            placeholder="Value"
                                            value={settingForm.data.value}
                                            onChange={(e) => settingForm.setData('value', e.target.value)}
                                        />
                                    </Field>
                                    <Button type="submit" disabled={settingForm.processing}>
                                        {settingForm.processing ? <Spinner data-icon="inline-start" /> : null}
                                        Simpan
                                    </Button>
                                </FieldGroup>
                            </form>
                            <ul className="flex flex-col text-xs">
                                {settings.map((s) => (
                                    <li
                                        key={s.id}
                                        className="flex items-center justify-between gap-2 border-b py-1.5 last:border-b-0"
                                    >
                                        <code className="font-mono">{s.key}</code>
                                        <span className="text-muted-foreground">{s.value ?? ''}</span>
                                    </li>
                                ))}
                            </ul>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Moderasi Masukan ({feedback.length})</CardTitle>
                        </CardHeader>
                        <CardContent>
                            <ul className="flex flex-col">
                                {feedback.map((f) => (
                                    <li
                                        key={f.id}
                                        className="flex items-center justify-between gap-2 border-b py-2 last:border-b-0"
                                    >
                                        <div>
                                            <div className="font-medium">{f.sender_name}</div>
                                            <div className="text-xs text-muted-foreground">{f.comment}</div>
                                        </div>
                                        {f.status !== 'approved' ? (
                                            <Button
                                                type="button"
                                                size="sm"
                                                onClick={() => router.post(`/admin/cms/feedback/${f.id}/approve`)}
                                            >
                                                Setujui
                                            </Button>
                                        ) : (
                                            <Badge variant="secondary">Disetujui</Badge>
                                        )}
                                    </li>
                                ))}
                            </ul>
                        </CardContent>
                    </Card>
                </div>
            </div>
        </AdminLayout>
    );
}
