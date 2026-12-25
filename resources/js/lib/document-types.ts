export interface DocumentTypeMeta {
    readonly code: 1 | 2 | 3 | 4;
    readonly label: string;
    readonly fullLabel: string;
    readonly segment: string;
    readonly path: string;
}

export const DOCUMENT_TYPES: readonly DocumentTypeMeta[] = [
    {
        code: 1,
        label: 'Peraturan',
        fullLabel: 'Peraturan Perundang-undangan',
        segment: 'peraturan',
        path: '/peraturan',
    },
    { code: 2, label: 'Monografi', fullLabel: 'Monografi Hukum', segment: 'monografi', path: '/monografi' },
    { code: 3, label: 'Artikel', fullLabel: 'Artikel Hukum', segment: 'artikel', path: '/artikel' },
    { code: 4, label: 'Putusan', fullLabel: 'Putusan Pengadilan', segment: 'putusan', path: '/putusan' },
] as const;

const byCode = new Map<number, DocumentTypeMeta>(DOCUMENT_TYPES.map((t) => [t.code, t]));

export function documentTypeByCode(code: number): DocumentTypeMeta | undefined {
    return byCode.get(code);
}

export function documentTypeLabel(code: number): string | undefined {
    return byCode.get(code)?.label;
}

export function documentPath(code: number, slug: string | null | undefined, id: number): string {
    const base = byCode.get(code)?.path ?? '/dokumen';
    return `${base}/${slug || id}`;
}
