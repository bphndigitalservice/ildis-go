import { DOCUMENT_TYPES } from '@/lib/document-types';

export interface DocumentTypeOption {
    id: number;
    parent_id?: number | null;
    code?: string;
    name: string;
}

export interface NamedOption {
    id: number;
    name: string;
}

export interface DocumentLookups {
    languages: NamedOption[];
    legal_fields: NamedOption[];
    regions: NamedOption[];
    government_affairs: NamedOption[];
}

export interface RegulationNaming {
    pinned_names: string[];
    title_prefixes: Record<string, string>;
}

export const emptyRegulationNaming: RegulationNaming = {
    pinned_names: [],
    title_prefixes: {},
};

export interface DocumentFormData {
    document_type_code: number;
    document_type_id: number;
    title: string;
    publication_year: string;
    publication_place: string;
    regulation_number: string;
    enacted_date: string;
    promulgated_date: string;
    signatory: string;
    initiative: string;
    source: string;
    language_id: number;
    legal_field_id: number;
    government_affair_id: number;
    teu: string;
    publisher: string;
    call_number: string;
    physical_description: string;
    classification: string;
    isbn: string;
    acquisition_source: string;
    applicant: string;
    respondent: string;
    court_institution: string;
    case_classification: string;
    sub_classification: string;
    verdict_status: string;
    legal_status: string;
    attachment_title: string;
    file: File | null;
    abstract_file: File | null;
    cover_file: File | null;
    is_published: boolean;
    is_featured: boolean;
}

export type DocumentFormErrors = Partial<Record<keyof DocumentFormData, string>>;

export const emptyLookups: DocumentLookups = {
    languages: [],
    legal_fields: [],
    regions: [],
    government_affairs: [],
};

export function emptyDocumentForm(overrides: Partial<DocumentFormData> = {}): DocumentFormData {
    return {
        document_type_code: 1,
        document_type_id: 0,
        title: '',
        publication_year: String(new Date().getFullYear()),
        publication_place: '',
        regulation_number: '',
        enacted_date: '',
        promulgated_date: '',
        signatory: '',
        initiative: '',
        source: '',
        language_id: 0,
        legal_field_id: 0,
        government_affair_id: 0,
        teu: '',
        publisher: '',
        call_number: '',
        physical_description: '',
        classification: '',
        isbn: '',
        acquisition_source: '',
        applicant: '',
        respondent: '',
        court_institution: '',
        case_classification: '',
        sub_classification: '',
        verdict_status: '',
        legal_status: '',
        attachment_title: '',
        file: null,
        abstract_file: null,
        cover_file: null,
        is_published: false,
        is_featured: false,
        ...overrides,
    };
}

export const subtypeLabels: Record<number, string> = {
    1: 'Jenis Peraturan',
    2: 'Jenis Monografi',
    3: 'Jenis Artikel',
    4: 'Jenis Putusan',
};

export const documentTypeItems = DOCUMENT_TYPES.map((type) => ({
    label: type.fullLabel,
    value: String(type.code),
}));

export const yearItems = Array.from({ length: new Date().getFullYear() - 1944 }, (_, index) => {
    const year = String(new Date().getFullYear() - index);
    return { label: year, value: year };
});

export const acquisitionItems = [
    { label: 'Beli', value: 'Beli' },
    { label: 'Hibah', value: 'Hibah' },
];

export const legalStatusItems = [
    { label: 'Berlaku', value: 'Berlaku' },
    { label: 'Tidak Berlaku', value: 'Tidak Berlaku' },
];

export const cassationItems = [
    { label: 'Pertama', value: 'Pertama' },
    { label: 'Banding', value: 'Banding' },
    { label: 'Kasasi', value: 'Kasasi' },
    { label: 'Peninjauan Kembali', value: 'Peninjauan Kembali' },
];

export const pinnedJenis = [
    'UNDANG-UNDANG',
    'PERATURAN PEMERINTAH',
    'PERATURAN PRESIDEN',
    'PERATURAN DAERAH PROVINSI',
    'PERATURAN DAERAH KABUPATEN',
    'PERATURAN DAERAH KOTA',
];

export function childrenOf(types: DocumentTypeOption[], parentId: number): DocumentTypeOption[] {
    return types.filter((type) => type.parent_id === parentId);
}

const ROOTS_BY_CODE: Record<number, number[]> = {
    1: [1, 2, 3, 102, 1102, 1294],
    2: [4],
    3: [5, 1109],
    4: [6],
};

export function rootsForCode(types: DocumentTypeOption[], code: number): number[] {
    const allowed = new Set(ROOTS_BY_CODE[code] ?? []);
    return types.filter((type) => type.parent_id == null && allowed.has(type.id)).map((type) => type.id);
}

export function jenisOptionsForCode(types: DocumentTypeOption[], code: number): DocumentTypeOption[] {
    const roots = new Set(rootsForCode(types, code));
    const parents = new Set(types.flatMap((type) => (type.parent_id == null ? [] : [type.parent_id])));
    return types.filter((type) => {
        if (type.parent_id != null) return roots.has(type.parent_id);
        return roots.has(type.id) && !parents.has(type.id);
    });
}

export function selectionFromTypeId(
    types: DocumentTypeOption[],
    typeId: number | null | undefined,
    code: number,
): { jenisId: number; bentukId: number } {
    if (!typeId) return { jenisId: 0, bentukId: 0 };
    const selected = types.find((type) => type.id === typeId);
    if (!selected) return { jenisId: typeId, bentukId: 0 };
    const roots = new Set(rootsForCode(types, code));
    if ((selected.parent_id != null && roots.has(selected.parent_id)) || selected.parent_id == null) {
        return { jenisId: selected.id, bentukId: 0 };
    }
    return { jenisId: selected.parent_id ?? 0, bentukId: selected.id };
}

export function namedItems(options: NamedOption[]) {
    return options.map((option) => ({ label: option.name, value: String(option.id) }));
}

export function duplicateJenisNames(options: { name: string }[]): Set<string> {
    const counts = new Map<string, number>();
    for (const option of options) {
        counts.set(option.name, (counts.get(option.name) ?? 0) + 1);
    }
    const duplicates = new Set<string>();
    for (const [name, count] of counts) {
        if (count > 1) {
            duplicates.add(name);
        }
    }
    return duplicates;
}

export function jenisOptionLabel(name: string, parentName: string | undefined, duplicate: boolean): string {
    if (duplicate && parentName) {
        return `${name} (${parentName})`;
    }
    return name;
}

export function composeRegulationTitle(prefix: string, number: string, year: string): string {
    const parts = [prefix.trim()];
    const cleanNumber = number.trim().replace(/^(?:nomor|no\.?)\s+/i, '');
    const cleanYear = year.trim();
    if (cleanNumber) parts.push(`Nomor ${cleanNumber}`);
    if (cleanYear) parts.push(`Tahun ${cleanYear}`);
    return `${parts.join(' ')} tentang `;
}
