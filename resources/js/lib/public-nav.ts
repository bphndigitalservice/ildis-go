import { DOCUMENT_TYPES } from '@/lib/document-types';

export interface NavLinkItem {
    readonly kind: 'link';
    readonly label: string;
    readonly href: string;
}

export interface NavGroupItem {
    readonly kind: 'group';
    readonly label: string;
    readonly widthClass: string;
    readonly items: readonly Omit<NavLinkItem, 'kind'>[];
}

export type NavEntry = NavLinkItem | NavGroupItem;

export const navEntries: readonly NavEntry[] = [
    { kind: 'link', label: 'Beranda', href: '/' },
    { kind: 'link', label: 'Tentang Kami', href: '/tentang-kami' },
    {
        kind: 'group',
        label: 'Jenis Dokumen',
        widthClass: 'w-48',
        items: DOCUMENT_TYPES.map((type) => ({ label: type.label, href: type.path })),
    },
    { kind: 'link', label: 'Pembentukan PUU', href: '/pembentukan-puu' },
    { kind: 'link', label: 'Berita', href: '/berita' },
    { kind: 'link', label: 'Statistik', href: '/statistik' },
];

export function isCurrent(href: string, path: string) {
    return href === '/' ? path === '/' : path === href || path.startsWith(`${href}/`);
}
