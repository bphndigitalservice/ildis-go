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

const UPPERCASE_WORDS = new Set(['PUU', 'UU', 'UUD', 'MPR', 'DPR', 'DPD', 'RI', 'JDIH', 'BPHN']);
const LOWERCASE_WORDS = new Set(['dan', 'di', 'ke', 'dari', 'yang', 'untuk', 'pada', 'atau']);

export function formatDocumentTypeName(raw: string): string {
    const trimmed = raw.trim();
    if (!trimmed) return '';
    return trimmed
        .split(/\s+/)
        .map((word, index) =>
            word
                .split('-')
                .map((part, partIndex) => {
                    const upper = part.toUpperCase();
                    if (UPPERCASE_WORDS.has(upper)) return upper;
                    const lower = part.toLowerCase();
                    if (index > 0 && partIndex === 0 && LOWERCASE_WORDS.has(lower)) return lower;
                    if (partIndex > 0 && lower === 'undangan') return lower;
                    return lower.charAt(0).toUpperCase() + lower.slice(1);
                })
                .join('-'),
        )
        .join(' ');
}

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
