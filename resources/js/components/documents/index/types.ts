import { DOCUMENT_TYPES } from '@/lib/document-types';

export interface DocumentRow {
    id: number;
    document_type_code: number;
    document_type_name?: string | null;
    title: string;
    slug?: string | null;
    teu?: string | null;
    publication_year?: string | null;
    is_published: boolean;
    nomor?: string | null;
    legal_status?: string | null;
    attachment_count: number;
}

export interface DocumentPaginator {
    data: DocumentRow[];
    current_page: number;
    last_page: number;
    per_page: number;
    from?: number | null;
    to?: number | null;
    total: number;
}

export interface DocumentFilters {
    q: string;
    type: string;
    status: string;
    year: string;
    sort: string;
    per_page?: number;
}

export interface DocumentFilterPatch {
    q?: string;
    type?: string;
    status?: string;
    year?: string;
    sort?: string;
    page?: number;
    per_page?: number;
}

export const DOCUMENT_TYPE_ITEMS = [
    { label: 'Semua Tipe', value: '' },
    ...DOCUMENT_TYPES.map((type) => ({ label: type.label, value: String(type.code) })),
];

export const DOCUMENT_SORT_ITEMS = [
    { label: 'Terbaru ditambahkan', value: '' },
    { label: 'Terlama ditambahkan', value: 'oldest' },
    { label: 'Tahun terbaru', value: 'year_desc' },
    { label: 'Judul (A–Z)', value: 'title_asc' },
];

export const DOCUMENT_PER_PAGE_ITEMS = [
    { label: '10', value: '10' },
    { label: '20', value: '20' },
    { label: '50', value: '50' },
    { label: '100', value: '100' },
];
