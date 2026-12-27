import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import { AdminLayout } from '@/components/AdminLayout';
import { ConfirmDelete } from '@/components/ConfirmDelete';
import { LazyImage } from '@/components/LazyImage';
import { type NewsCoverPayload } from '@/components/NewsCover';
import { RichText } from '@/components/PublicPage';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatDate } from '@/lib/datetime';

interface NewsItem {
    id: number;
    title: string;
    body: string;
    published_date: string;
    is_published: boolean;
    cover?: NewsCoverPayload | null;
}

export default function NewsShow({ item }: { item: NewsItem }) {
    const [pendingDelete, setPendingDelete] = useState(false);
    const [deleting, setDeleting] = useState(false);
    const [coverFailed, setCoverFailed] = useState(false);
    const coverUrl = item.cover?.url;

    return (
        <AdminLayout
            title={item.title}
            crumbs={[{ href: '/admin/cms/news', label: 'Berita' }]}
            actions={
                <>
                    <Button
                        variant="outline"
                        className="dark:bg-background"
                        render={<Link href="/admin/cms/news" />}
                        nativeButton={false}
                    >
                        Kembali
                    </Button>
                    <Button render={<Link href={`/admin/cms/news/${item.id}/edit`} />} nativeButton={false}>
                        Ubah
                    </Button>
                    <Button
                        type="button"
                        variant="outline"
                        className="text-destructive hover:text-destructive dark:bg-background"
                        onClick={() => setPendingDelete(true)}
                    >
                        Hapus
                    </Button>
                </>
            }
        >
            <Card className="max-w-3xl">
                <CardHeader>
                    <CardTitle>Detail Berita</CardTitle>
                </CardHeader>
                <CardContent className="flex flex-col gap-6">
                    <dl className="flex flex-col">
                        <div className="flex justify-between gap-4 border-b py-2.5">
                            <dt className="text-muted-foreground">Tanggal</dt>
                            <dd className="text-right font-medium">{formatDate(item.published_date)}</dd>
                        </div>
                        <div className="flex justify-between gap-4 border-b py-2.5">
                            <dt className="text-muted-foreground">Judul</dt>
                            <dd className="text-right font-medium">{item.title}</dd>
                        </div>
                        <div className="flex justify-between gap-4 border-b py-2.5 last:border-b-0">
                            <dt className="text-muted-foreground">Status</dt>
                            <dd className="text-right font-medium">
                                <Badge variant={item.is_published ? 'default' : 'outline'}>
                                    {item.is_published ? 'Publik' : 'Draft'}
                                </Badge>
                            </dd>
                        </div>
                    </dl>

                    {item.cover?.has_cover && coverUrl && !coverFailed ? (
                        <LazyImage
                            src={coverUrl}
                            alt={item.title}
                            blurhash={item.cover.blurhash}
                            className="max-h-80 w-full border border-border object-cover"
                            onError={() => setCoverFailed(true)}
                        />
                    ) : null}

                    <RichText html={item.body} />
                </CardContent>
            </Card>

            <ConfirmDelete
                open={pendingDelete}
                title="Hapus berita?"
                description={`Yakin akan menghapus ${item.title}.`}
                pending={deleting}
                onOpenChange={(open) => {
                    if (!open && !deleting) setPendingDelete(false);
                }}
                onConfirm={() => {
                    setDeleting(true);
                    router.delete(`/admin/cms/news/${item.id}`, {
                        onSuccess: () => {
                            setPendingDelete(false);
                        },
                        onFinish: () => {
                            setDeleting(false);
                        },
                    });
                }}
            />
        </AdminLayout>
    );
}
