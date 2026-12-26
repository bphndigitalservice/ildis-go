import { Head } from '@inertiajs/react';
import { ArrowUpRightIcon } from 'lucide-react';
import { useState } from 'react';

import PublicLayout from '@/components/PublicLayout';
import { PublicEmpty, PublicPageBody, PublicPageHeader, RichText } from '@/components/PublicPage';
import { plainText } from '@/lib/plain-text';

interface Setting {
    id: number;
    key: string;
    value?: string | null;
}

const textSections = [
    { key: 'sekilas-sejarah', label: 'Sejarah' },
    { key: 'visi', label: 'Visi' },
    { key: 'misi', label: 'Misi' },
    { key: 'dasar-hukum', label: 'Dasar Hukum' },
    { key: 'timpengelola', label: 'Tim Pengelola' },
] as const;

const imageSections = [
    { key: 'strukturjdih', label: 'Struktur Organisasi JDIH' },
    { key: 'strukturbaghukum', label: 'Struktur Bagian Hukum' },
    { key: 'sop', label: 'Standar Operasional Prosedur' },
] as const;

const linkSections = [
    { key: 'facebook', label: 'Facebook' },
    { key: 'instagram', label: 'Instagram' },
    { key: 'youtube', label: 'YouTube' },
    { key: 'video', label: 'Video Profil' },
    { key: 'ikm', label: 'Indeks Kepuasan Masyarakat' },
    { key: 'android', label: 'Aplikasi Android' },
    { key: 'ios', label: 'Aplikasi iOS' },
] as const;

const excludedKeys = new Set([
    'logo-header',
    'instansi',
    'deskripsi-footer',
    'kontak-alamat-footer',
    'kontak-nomor-footer',
    'kontak-email-footer',
]);

const knownKeys = new Set<string>([
    ...textSections.map((s) => s.key),
    ...imageSections.map((s) => s.key),
    ...linkSections.map((s) => s.key),
    ...excludedKeys,
]);

const acronyms = new Set(['jdih', 'jdihn', 'sop', 'ikm', 'puu', 'sk', 'bphn', 'ios']);
const leadingHeading = /^\s*<h([1-6])[^>]*>([\s\S]*?)<\/h\1>/i;
const imageFilename = /^[^\s<>]+\.(png|jpe?g|webp|gif|svg)$/i;

function humanizeKey(key: string) {
    return key
        .split(/[-_\s]+/)
        .filter(Boolean)
        .map((word) => {
            const lower = word.toLowerCase();
            if (acronyms.has(lower)) {
                return lower === 'ios' ? 'iOS' : lower.toUpperCase();
            }
            return lower.charAt(0).toUpperCase() + lower.slice(1);
        })
        .join(' ');
}

function sectionId(key: string) {
    return key.toLowerCase().replace(/[^a-z0-9_-]+/g, '-');
}

export default function Profile({
    settings = [],
    availableFiles,
}: {
    settings?: Setting[];
    availableFiles?: string[];
}) {
    const [brokenImages, setBrokenImages] = useState<readonly string[]>([]);
    const values = new Map(settings.map((s) => [s.key, s.value?.trim() ?? '']));
    const availableSet = availableFiles ? new Set(availableFiles) : null;

    const texts: Array<{ key: string; label: string; title: string; body: string }> = textSections.flatMap(
        ({ key, label }) => {
            const html = values.get(key) ?? '';
            const title = plainText(leadingHeading.exec(html)?.[2] ?? '') || label;
            const body = html.replace(leadingHeading, '');
            return plainText(body) ? [{ key: sectionId(key), label, title, body }] : [];
        },
    );

    const images: Array<{ key: string; label: string; file: string }> = imageSections.flatMap(({ key, label }) => {
        const id = sectionId(key);
        const file = values.get(key)?.split('/').pop();
        const available = !availableSet || (file ? availableSet.has(file) : false);
        return file && available && !brokenImages.includes(id) ? [{ key: id, label, file }] : [];
    });

    const links: Array<{ key: string; label: string; href: string }> = linkSections.flatMap(({ key, label }) => {
        const href = values.get(key) ?? '';
        return /^https?:\/\//i.test(href) ? [{ key, label, href }] : [];
    });

    for (const s of settings) {
        if (knownKeys.has(s.key)) {
            continue;
        }
        const raw = s.value?.trim() ?? '';
        if (!raw) {
            continue;
        }
        const label = humanizeKey(s.key);
        if (/^https?:\/\//i.test(raw)) {
            links.push({ key: s.key, label, href: raw });
            continue;
        }
        if (imageFilename.test(raw)) {
            const id = sectionId(s.key);
            const file = raw.split('/').pop();
            const available = !availableSet || (file ? availableSet.has(file) : false);
            if (file && available && !brokenImages.includes(id)) {
                images.push({ key: id, label, file });
            }
            continue;
        }
        const title = plainText(leadingHeading.exec(raw)?.[2] ?? '') || label;
        const body = raw.replace(leadingHeading, '');
        if (plainText(body)) {
            texts.push({ key: sectionId(s.key), label, title, body });
        }
    }

    const contents = [
        ...texts.map(({ key, label }) => ({ key, label })),
        ...images.map(({ key, label }) => ({ key, label })),
        ...(links.length > 0 ? [{ key: 'tautan', label: 'Kanal Resmi' }] : []),
    ];

    return (
        <PublicLayout>
            <Head title="Profil JDIH" />
            <PublicPageHeader
                title="Profil JDIH"
                description="Sejarah, visi dan misi, dasar hukum, serta pengelola jaringan dokumentasi hukum."
            />
            <PublicPageBody className="grid items-start gap-10 lg:grid-cols-[14rem_minmax(0,1fr)] lg:gap-16">
                {contents.length > 0 ? (
                    <>
                        <nav aria-label="Isi halaman" className="border-l border-border lg:sticky lg:top-24">
                            {contents.map((item) => (
                                <a
                                    key={item.key}
                                    href={`#${item.key}`}
                                    className="flex min-h-11 items-center px-4 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground lg:min-h-9"
                                >
                                    {item.label}
                                </a>
                            ))}
                        </nav>
                        <div className="flex min-w-0 flex-col divide-y divide-border">
                            {texts.map((section) => (
                                <section
                                    key={section.key}
                                    id={section.key}
                                    className="flex scroll-mt-20 flex-col gap-5 py-10 first:pt-0 last:pb-0"
                                >
                                    <h2 className="text-2xl font-medium tracking-tight">{section.title}</h2>
                                    <RichText html={section.body} />
                                </section>
                            ))}
                            {images.map((section) => (
                                <section
                                    key={section.key}
                                    id={section.key}
                                    className="flex scroll-mt-20 flex-col gap-5 py-10 first:pt-0 last:pb-0"
                                >
                                    <h2 className="text-2xl font-medium tracking-tight">{section.label}</h2>
                                    <img
                                        src={`/common/dokumen/${encodeURIComponent(section.file)}`}
                                        alt={section.label}
                                        className="h-auto max-w-full border border-border"
                                        onError={() => setBrokenImages((keys) => [...keys, section.key])}
                                    />
                                </section>
                            ))}
                            {links.length > 0 ? (
                                <section
                                    id="tautan"
                                    className="flex scroll-mt-20 flex-col gap-5 py-10 first:pt-0 last:pb-0"
                                >
                                    <h2 className="text-2xl font-medium tracking-tight">Kanal Resmi</h2>
                                    <ul className="grid gap-2 sm:grid-cols-2">
                                        {links.map((item) => (
                                            <li key={item.key}>
                                                <a
                                                    href={item.href}
                                                    target="_blank"
                                                    rel="noreferrer"
                                                    className="flex min-h-12 items-center justify-between gap-4 border border-border px-4 text-sm font-medium transition-colors hover:bg-muted"
                                                >
                                                    {item.label}
                                                    <ArrowUpRightIcon className="size-4" aria-hidden="true" />
                                                </a>
                                            </li>
                                        ))}
                                    </ul>
                                </section>
                            ) : null}
                        </div>
                    </>
                ) : (
                    <div className="lg:col-span-2">
                        <PublicEmpty
                            title="Profil belum tersedia"
                            description="Informasi profil akan tampil setelah diisi pengelola."
                        />
                    </div>
                )}
            </PublicPageBody>
        </PublicLayout>
    );
}
