import { useState } from 'react';

import { DocumentFileDrop } from '@/components/DocumentFileDrop';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Combobox,
    ComboboxContent,
    ComboboxEmpty,
    ComboboxInput,
    ComboboxItem,
    ComboboxList,
} from '@/components/ui/combobox';
import {
    Field,
    FieldDescription,
    FieldError,
    FieldGroup,
    FieldLabel,
    FieldLegend,
    FieldSeparator,
    FieldSet,
} from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';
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

const subtypeLabels: Record<number, string> = {
    1: 'Jenis Peraturan',
    2: 'Jenis Monografi',
    3: 'Jenis Artikel',
    4: 'Jenis Putusan',
};

const documentTypeItems = DOCUMENT_TYPES.map((type) => ({
    label: type.fullLabel,
    value: String(type.code),
}));

const yearItems = Array.from({ length: new Date().getFullYear() - 1944 }, (_, index) => {
    const year = String(new Date().getFullYear() - index);
    return { label: year, value: year };
});

const acquisitionItems = [
    { label: 'Beli', value: 'Beli' },
    { label: 'Hibah', value: 'Hibah' },
];

const legalStatusItems = [
    { label: 'Berlaku', value: 'Berlaku' },
    { label: 'Tidak Berlaku', value: 'Tidak Berlaku' },
];

const cassationItems = [
    { label: 'Pertama', value: 'Pertama' },
    { label: 'Banding', value: 'Banding' },
    { label: 'Kasasi', value: 'Kasasi' },
    { label: 'Peninjauan Kembali', value: 'Peninjauan Kembali' },
];

const pinnedJenis = [
    'UNDANG-UNDANG',
    'PERATURAN PEMERINTAH',
    'PERATURAN PRESIDEN',
    'PERATURAN DAERAH PROVINSI',
    'PERATURAN DAERAH KABUPATEN',
    'PERATURAN DAERAH KOTA',
];

function childrenOf(types: DocumentTypeOption[], parentId: number): DocumentTypeOption[] {
    return types.filter((type) => type.parent_id === parentId);
}

function rootIdForCode(types: DocumentTypeOption[], code: number): number {
    const roots = types.filter((type) => type.parent_id == null);
    return roots.find((type) => type.id === code)?.id ?? roots.find((type) => type.code === String(code))?.id ?? code;
}

function selectionFromTypeId(
    types: DocumentTypeOption[],
    typeId: number | null | undefined,
    code: number,
): { jenisId: number; bentukId: number } {
    if (!typeId) return { jenisId: 0, bentukId: 0 };
    const selected = types.find((type) => type.id === typeId);
    if (!selected) return { jenisId: typeId, bentukId: 0 };
    const rootId = rootIdForCode(types, code);
    if (selected.parent_id === rootId || selected.parent_id == null) {
        return { jenisId: selected.id, bentukId: 0 };
    }
    return { jenisId: selected.parent_id ?? 0, bentukId: selected.id };
}

function namedItems(options: NamedOption[]) {
    return options.map((option) => ({ label: option.name, value: String(option.id) }));
}

function composeRegulationTitle(prefix: string, number: string, year: string): string {
    const parts = [prefix.trim()];
    const cleanNumber = number.trim().replace(/^(?:nomor|no\.?)\s+/i, '');
    const cleanYear = year.trim();
    if (cleanNumber) parts.push(`Nomor ${cleanNumber}`);
    if (cleanYear) parts.push(`Tahun ${cleanYear}`);
    return `${parts.join(' ')} tentang `;
}

function OptionSelect({
    id,
    value,
    placeholder,
    items,
    invalid,
    onChange,
}: {
    id: string;
    value: string;
    placeholder: string;
    items: { label: string; value: string }[];
    invalid?: boolean;
    onChange: (value: string) => void;
}) {
    if (items.length > 8) {
        return (
            <OptionCombobox
                id={id}
                value={value}
                placeholder={placeholder}
                items={items}
                invalid={invalid}
                onChange={onChange}
            />
        );
    }

    return (
        <Select items={items} value={value || null} onValueChange={(next) => onChange(next ?? '')}>
            <SelectTrigger id={id} size="sm" className="w-full" aria-invalid={invalid ? true : undefined}>
                <SelectValue placeholder={placeholder} />
            </SelectTrigger>
            <SelectContent>
                <SelectGroup>
                    {items.map((item) => (
                        <SelectItem key={item.value} value={item.value}>
                            {item.label}
                        </SelectItem>
                    ))}
                </SelectGroup>
            </SelectContent>
        </Select>
    );
}

function OptionCombobox({
    id,
    value,
    placeholder,
    items,
    invalid,
    onChange,
}: {
    id: string;
    value: string;
    placeholder: string;
    items: { label: string; value: string }[];
    invalid?: boolean;
    onChange: (value: string) => void;
}) {
    const selected = items.find((item) => item.value === value) ?? null;

    return (
        <Combobox
            items={items}
            value={selected}
            onValueChange={(item) => onChange(item?.value ?? '')}
            itemToStringLabel={(item) => item?.label ?? ''}
            isItemEqualToValue={(item, current) => item?.value === current?.value}
        >
            <ComboboxInput
                id={id}
                placeholder={placeholder}
                aria-invalid={invalid ? true : undefined}
                showClear
                className="w-full"
            />
            <ComboboxContent>
                <ComboboxEmpty>Tidak ada yang cocok.</ComboboxEmpty>
                <ComboboxList>
                    {(item: { label: string; value: string }) => (
                        <ComboboxItem key={item.value} value={item}>
                            {item.label}
                        </ComboboxItem>
                    )}
                </ComboboxList>
            </ComboboxContent>
        </Combobox>
    );
}

function RequiredMark() {
    return <span className="text-muted-foreground"> (wajib)</span>;
}

export function DocumentFormFields({
    data,
    errors,
    documentTypes,
    lookups = emptyLookups,
    regulationNaming = emptyRegulationNaming,
    autoTitle = false,
    idPrefix,
    fileRequired,
    existingFileName,
    part = 'all',
    onChange,
}: {
    data: DocumentFormData;
    errors: Partial<Record<keyof DocumentFormData, string>>;
    documentTypes: DocumentTypeOption[];
    lookups?: DocumentLookups;
    regulationNaming?: RegulationNaming;
    autoTitle?: boolean;
    idPrefix: string;
    fileRequired: boolean;
    existingFileName?: string | null;
    part?: 'all' | 'meta' | 'files' | 'publish';
    onChange: (patch: Partial<DocumentFormData>) => void;
}) {
    const rootId = rootIdForCode(documentTypes, data.document_type_code);
    const jenisOptions = childrenOf(documentTypes, rootId);
    const { jenisId, bentukId } = selectionFromTypeId(documentTypes, data.document_type_id, data.document_type_code);
    const bentukOptions = jenisId ? childrenOf(documentTypes, jenisId) : [];
    const instPinned = regulationNaming.pinned_names ?? [];
    const rankJenis = (name: string): number => {
        const instPin = instPinned.indexOf(name);
        if (instPin !== -1) return instPin;
        const defaultPin = pinnedJenis.indexOf(name);
        if (defaultPin !== -1) return instPinned.length + defaultPin;
        return instPinned.length + pinnedJenis.length;
    };
    const jenisItems = jenisOptions
        .map((type) => ({ label: type.name, value: String(type.id) }))
        .sort((left, right) => {
            const leftRank = rankJenis(left.label);
            const rightRank = rankJenis(right.label);
            if (leftRank !== rightRank) return leftRank - rightRank;
            return left.label.localeCompare(right.label, 'id');
        });
    const bentukItems = bentukOptions.map((type) => ({ label: type.name, value: String(type.id) }));
    const languageItems = namedItems(lookups.languages);
    const legalFieldItems = namedItems(lookups.legal_fields);
    const regionItems = lookups.regions.map((region) => ({ label: region.name, value: region.name }));
    const affairItems = namedItems(lookups.government_affairs);
    const isPeraturan = data.document_type_code === 1;
    const isMonografi = data.document_type_code === 2;
    const isArtikel = data.document_type_code === 3;
    const isPutusan = data.document_type_code === 4;
    const showMeta = part === 'all' || part === 'meta';
    const showFiles = part === 'all' || part === 'files';
    const showPublish = part === 'all' || part === 'publish';
    const [publishConfirmOpen, setPublishConfirmOpen] = useState(false);
    const [titleDirty, setTitleDirty] = useState(!autoTitle || data.title.trim() !== '');
    const isTitleDirty = titleDirty && data.title.trim() !== '';

    const selectedJenis = jenisOptions.find((type) => type.id === jenisId);
    const activeTitlePrefix =
        isPeraturan && selectedJenis ? regulationNaming.title_prefixes?.[selectedJenis.name] : undefined;

    function autoTitlePatch(nextJenisId: number, nextNumber: string, nextYear: string): Partial<DocumentFormData> {
        if (!autoTitle || isTitleDirty || data.document_type_code !== 1 || !nextJenisId) {
            return {};
        }
        const jenis = jenisOptions.find((type) => type.id === nextJenisId);
        if (!jenis) return {};
        const prefix = regulationNaming.title_prefixes?.[jenis.name];
        if (!prefix) return {};
        return { title: composeRegulationTitle(prefix, nextNumber, nextYear) };
    }

    function resetAutoTitle() {
        if (!activeTitlePrefix) return;
        setTitleDirty(false);
        onChange({ title: composeRegulationTitle(activeTitlePrefix, data.regulation_number, data.publication_year) });
    }

    function selectType(code: number) {
        onChange({ document_type_code: code, document_type_id: 0 });
    }

    function selectJenis(id: number) {
        onChange({
            document_type_id: id,
            ...autoTitlePatch(id, data.regulation_number, data.publication_year),
        });
    }

    return (
        <FieldGroup>
            {showMeta ? (
                <>
                    <FieldSet>
                        <FieldLegend>Klasifikasi &amp; Identitas</FieldLegend>
                        <FieldGroup>
                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                <Field data-invalid={errors.document_type_code ? true : undefined}>
                                    <FieldLabel htmlFor={`${idPrefix}-document_type_code`}>
                                        Tipe Dokumen
                                        <RequiredMark />
                                    </FieldLabel>
                                    <Select
                                        items={documentTypeItems}
                                        value={String(data.document_type_code)}
                                        onValueChange={(value) => selectType(Number(value ?? 1))}
                                    >
                                        <SelectTrigger
                                            id={`${idPrefix}-document_type_code`}
                                            size="sm"
                                            className="w-full"
                                            aria-invalid={errors.document_type_code ? true : undefined}
                                        >
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectGroup>
                                                {documentTypeItems.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectGroup>
                                        </SelectContent>
                                    </Select>
                                    {errors.document_type_code ? (
                                        <FieldError>{errors.document_type_code}</FieldError>
                                    ) : null}
                                </Field>

                                {jenisOptions.length > 0 ? (
                                    <Field data-invalid={errors.document_type_id ? true : undefined}>
                                        <FieldLabel htmlFor={`${idPrefix}-document_type_id`}>
                                            {subtypeLabels[data.document_type_code] ?? 'Jenis Dokumen'}
                                            <RequiredMark />
                                        </FieldLabel>
                                        <OptionSelect
                                            id={`${idPrefix}-document_type_id`}
                                            value={jenisId ? String(jenisId) : ''}
                                            placeholder="Pilih jenis"
                                            items={jenisItems}
                                            invalid={Boolean(errors.document_type_id)}
                                            onChange={(value) => selectJenis(Number(value || 0))}
                                        />
                                        {errors.document_type_id && bentukOptions.length === 0 ? (
                                            <FieldError>{errors.document_type_id}</FieldError>
                                        ) : null}
                                    </Field>
                                ) : null}
                            </div>

                            {bentukOptions.length > 0 ? (
                                <Field data-invalid={errors.document_type_id ? true : undefined}>
                                    <FieldLabel htmlFor={`${idPrefix}-bentuk`}>
                                        Bentuk Peraturan
                                        <RequiredMark />
                                    </FieldLabel>
                                    <Select
                                        items={bentukItems}
                                        value={bentukId ? String(bentukId) : null}
                                        onValueChange={(value) => onChange({ document_type_id: Number(value ?? 0) })}
                                    >
                                        <SelectTrigger
                                            id={`${idPrefix}-bentuk`}
                                            size="sm"
                                            className="w-full"
                                            aria-invalid={errors.document_type_id ? true : undefined}
                                        >
                                            <SelectValue placeholder="Pilih bentuk" />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectGroup>
                                                {bentukItems.map((item) => (
                                                    <SelectItem key={item.value} value={item.value}>
                                                        {item.label}
                                                    </SelectItem>
                                                ))}
                                            </SelectGroup>
                                        </SelectContent>
                                    </Select>
                                    {errors.document_type_id ? (
                                        <FieldError>{errors.document_type_id}</FieldError>
                                    ) : null}
                                </Field>
                            ) : null}

                            {isPeraturan || isPutusan ? (
                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <Field data-invalid={errors.regulation_number ? true : undefined}>
                                        <FieldLabel htmlFor={`${idPrefix}-regulation_number`}>
                                            {isPutusan ? 'Nomor Putusan' : 'Nomor Peraturan'}
                                            <RequiredMark />
                                        </FieldLabel>
                                        <Input
                                            id={`${idPrefix}-regulation_number`}
                                            type="text"
                                            required
                                            placeholder={isPutusan ? 'Misal: 12/PUU-XXII/2024' : 'Misal: 12'}
                                            value={data.regulation_number}
                                            onChange={(e) =>
                                                onChange({
                                                    regulation_number: e.target.value,
                                                    ...autoTitlePatch(jenisId, e.target.value, data.publication_year),
                                                })
                                            }
                                            aria-invalid={errors.regulation_number ? true : undefined}
                                        />
                                        {errors.regulation_number ? (
                                            <FieldError>{errors.regulation_number}</FieldError>
                                        ) : null}
                                    </Field>
                                    <Field data-invalid={errors.publication_year ? true : undefined}>
                                        <FieldLabel htmlFor={`${idPrefix}-publication_year`}>
                                            Tahun
                                            <RequiredMark />
                                        </FieldLabel>
                                        <OptionSelect
                                            id={`${idPrefix}-publication_year`}
                                            value={data.publication_year}
                                            placeholder="Pilih Tahun"
                                            items={yearItems}
                                            invalid={Boolean(errors.publication_year)}
                                            onChange={(value) =>
                                                onChange({
                                                    publication_year: value,
                                                    ...autoTitlePatch(jenisId, data.regulation_number, value),
                                                })
                                            }
                                        />
                                        {errors.publication_year ? (
                                            <FieldError>{errors.publication_year}</FieldError>
                                        ) : null}
                                    </Field>
                                </div>
                            ) : null}

                            <Field data-invalid={errors.title ? true : undefined}>
                                <div className="flex items-center justify-between gap-2">
                                    <FieldLabel htmlFor={`${idPrefix}-title`}>
                                        {isPutusan ? 'Judul Putusan' : 'Judul'}
                                        <RequiredMark />
                                    </FieldLabel>
                                    {autoTitle && isTitleDirty && activeTitlePrefix ? (
                                        <Button
                                            type="button"
                                            variant="ghost"
                                            size="sm"
                                            className="h-6 px-2 text-xs text-muted-foreground"
                                            onClick={resetAutoTitle}
                                        >
                                            Susun ulang dari nomor &amp; tahun
                                        </Button>
                                    ) : null}
                                </div>
                                <Textarea
                                    id={`${idPrefix}-title`}
                                    required
                                    rows={3}
                                    value={data.title}
                                    onChange={(e) => {
                                        setTitleDirty(e.target.value.trim() !== '');
                                        onChange({ title: e.target.value });
                                    }}
                                    aria-invalid={errors.title ? true : undefined}
                                />
                                <FieldDescription>
                                    {isPeraturan
                                        ? 'Gunakan judul resmi. Contoh: Undang-Undang Nomor 12 Tahun 2024 tentang ...'
                                        : 'Gunakan judul resmi dokumen.'}
                                </FieldDescription>
                                {errors.title ? <FieldError>{errors.title}</FieldError> : null}
                            </Field>
                        </FieldGroup>
                    </FieldSet>

                    <FieldSeparator />

                    <FieldSet>
                        <FieldLegend>
                            {isPutusan
                                ? 'Identitas Peradilan'
                                : isPeraturan
                                  ? 'Penetapan & Pengundangan'
                                  : 'Detail Penerbitan'}
                        </FieldLegend>
                        <FieldGroup>
                            {isPutusan ? (
                                <>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-court_institution`}>
                                                Lembaga Peradilan
                                            </FieldLabel>
                                            <Input
                                                id={`${idPrefix}-court_institution`}
                                                type="text"
                                                placeholder="Misal: Mahkamah Konstitusi"
                                                value={data.court_institution}
                                                onChange={(e) => onChange({ court_institution: e.target.value })}
                                            />
                                        </Field>
                                        <Field data-invalid={errors.publication_place ? true : undefined}>
                                            <FieldLabel htmlFor={`${idPrefix}-publication_place`}>
                                                Kota Pengadilan
                                            </FieldLabel>
                                            <OptionSelect
                                                id={`${idPrefix}-publication_place`}
                                                value={data.publication_place}
                                                placeholder="Pilih Kota Pengadilan"
                                                items={regionItems}
                                                invalid={Boolean(errors.publication_place)}
                                                onChange={(value) => onChange({ publication_place: value })}
                                            />
                                            {errors.publication_place ? (
                                                <FieldError>{errors.publication_place}</FieldError>
                                            ) : null}
                                        </Field>
                                    </div>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-applicant`}>Pemohon</FieldLabel>
                                            <Input
                                                id={`${idPrefix}-applicant`}
                                                type="text"
                                                value={data.applicant}
                                                onChange={(e) => onChange({ applicant: e.target.value })}
                                            />
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-respondent`}>Termohon</FieldLabel>
                                            <Input
                                                id={`${idPrefix}-respondent`}
                                                type="text"
                                                value={data.respondent}
                                                onChange={(e) => onChange({ respondent: e.target.value })}
                                            />
                                        </Field>
                                    </div>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field data-invalid={errors.enacted_date ? true : undefined}>
                                            <FieldLabel htmlFor={`${idPrefix}-enacted_date`}>
                                                Tanggal Putusan
                                                <RequiredMark />
                                            </FieldLabel>
                                            <Input
                                                id={`${idPrefix}-enacted_date`}
                                                type="date"
                                                required
                                                value={data.enacted_date}
                                                onChange={(e) => onChange({ enacted_date: e.target.value })}
                                                aria-invalid={errors.enacted_date ? true : undefined}
                                            />
                                            {errors.enacted_date ? (
                                                <FieldError>{errors.enacted_date}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-sub_classification`}>
                                                Tingkat Kasasi
                                            </FieldLabel>
                                            <OptionSelect
                                                id={`${idPrefix}-sub_classification`}
                                                value={data.sub_classification}
                                                placeholder="Pilih Tingkat Kasasi"
                                                items={cassationItems}
                                                onChange={(value) => onChange({ sub_classification: value })}
                                            />
                                        </Field>
                                    </div>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-verdict_status`}>Amar Putusan</FieldLabel>
                                            <Input
                                                id={`${idPrefix}-verdict_status`}
                                                type="text"
                                                placeholder="Misal: Mengabulkan sebagian"
                                                value={data.verdict_status}
                                                onChange={(e) => onChange({ verdict_status: e.target.value })}
                                            />
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-signatory`}>
                                                Hakim / Panitera Penandatangan
                                            </FieldLabel>
                                            <Input
                                                id={`${idPrefix}-signatory`}
                                                type="text"
                                                value={data.signatory}
                                                onChange={(e) => onChange({ signatory: e.target.value })}
                                            />
                                        </Field>
                                    </div>
                                    <Field>
                                        <FieldLabel htmlFor={`${idPrefix}-case_classification`}>
                                            Klasifikasi Perkara
                                        </FieldLabel>
                                        <Textarea
                                            id={`${idPrefix}-case_classification`}
                                            rows={3}
                                            value={data.case_classification}
                                            onChange={(e) => onChange({ case_classification: e.target.value })}
                                        />
                                    </Field>
                                </>
                            ) : null}

                            {isPeraturan ? (
                                <>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field data-invalid={errors.enacted_date ? true : undefined}>
                                            <FieldLabel htmlFor={`${idPrefix}-enacted_date`}>
                                                Tanggal Penetapan
                                                <RequiredMark />
                                            </FieldLabel>
                                            <Input
                                                id={`${idPrefix}-enacted_date`}
                                                type="date"
                                                required
                                                value={data.enacted_date}
                                                onChange={(e) => onChange({ enacted_date: e.target.value })}
                                                aria-invalid={errors.enacted_date ? true : undefined}
                                            />
                                            {errors.enacted_date ? (
                                                <FieldError>{errors.enacted_date}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-promulgated_date`}>
                                                Tanggal Pengundangan
                                            </FieldLabel>
                                            <Input
                                                id={`${idPrefix}-promulgated_date`}
                                                type="date"
                                                value={data.promulgated_date}
                                                onChange={(e) => onChange({ promulgated_date: e.target.value })}
                                            />
                                        </Field>
                                    </div>
                                    <Field data-invalid={errors.publication_place ? true : undefined}>
                                        <FieldLabel htmlFor={`${idPrefix}-publication_place`}>
                                            Tempat Penetapan
                                        </FieldLabel>
                                        <OptionSelect
                                            id={`${idPrefix}-publication_place`}
                                            value={data.publication_place}
                                            placeholder="Pilih Tempat Penetapan"
                                            items={regionItems}
                                            invalid={Boolean(errors.publication_place)}
                                            onChange={(value) => onChange({ publication_place: value })}
                                        />
                                        {errors.publication_place ? (
                                            <FieldError>{errors.publication_place}</FieldError>
                                        ) : null}
                                    </Field>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-signatory`}>Penandatanganan</FieldLabel>
                                            <Input
                                                id={`${idPrefix}-signatory`}
                                                type="text"
                                                value={data.signatory}
                                                onChange={(e) => onChange({ signatory: e.target.value })}
                                            />
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-initiative`}>Pemrakarsa</FieldLabel>
                                            <Input
                                                id={`${idPrefix}-initiative`}
                                                type="text"
                                                value={data.initiative}
                                                onChange={(e) => onChange({ initiative: e.target.value })}
                                            />
                                        </Field>
                                    </div>
                                </>
                            ) : null}

                            {isMonografi ? (
                                <>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field data-invalid={errors.publication_year ? true : undefined}>
                                            <FieldLabel htmlFor={`${idPrefix}-publication_year`}>
                                                Tahun Terbit
                                                <RequiredMark />
                                            </FieldLabel>
                                            <OptionSelect
                                                id={`${idPrefix}-publication_year`}
                                                value={data.publication_year}
                                                placeholder="Pilih Tahun"
                                                items={yearItems}
                                                invalid={Boolean(errors.publication_year)}
                                                onChange={(value) => onChange({ publication_year: value })}
                                            />
                                            {errors.publication_year ? (
                                                <FieldError>{errors.publication_year}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={errors.publisher ? true : undefined}>
                                            <FieldLabel htmlFor={`${idPrefix}-publisher`}>
                                                Penerbit
                                                <RequiredMark />
                                            </FieldLabel>
                                            <Input
                                                id={`${idPrefix}-publisher`}
                                                type="text"
                                                required
                                                value={data.publisher}
                                                onChange={(e) => onChange({ publisher: e.target.value })}
                                                aria-invalid={errors.publisher ? true : undefined}
                                            />
                                            {errors.publisher ? <FieldError>{errors.publisher}</FieldError> : null}
                                        </Field>
                                    </div>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field data-invalid={errors.publication_place ? true : undefined}>
                                            <FieldLabel htmlFor={`${idPrefix}-publication_place`}>
                                                Tempat Terbit
                                                <RequiredMark />
                                            </FieldLabel>
                                            <OptionSelect
                                                id={`${idPrefix}-publication_place`}
                                                value={data.publication_place}
                                                placeholder="Pilih Tempat Terbit"
                                                items={regionItems}
                                                invalid={Boolean(errors.publication_place)}
                                                onChange={(value) => onChange({ publication_place: value })}
                                            />
                                            {errors.publication_place ? (
                                                <FieldError>{errors.publication_place}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={errors.acquisition_source ? true : undefined}>
                                            <FieldLabel htmlFor={`${idPrefix}-acquisition_source`}>
                                                Sumber Perolehan
                                                <RequiredMark />
                                            </FieldLabel>
                                            <OptionSelect
                                                id={`${idPrefix}-acquisition_source`}
                                                value={data.acquisition_source}
                                                placeholder="Pilih Sumber Perolehan"
                                                items={acquisitionItems}
                                                invalid={Boolean(errors.acquisition_source)}
                                                onChange={(value) => onChange({ acquisition_source: value })}
                                            />
                                            {errors.acquisition_source ? (
                                                <FieldError>{errors.acquisition_source}</FieldError>
                                            ) : null}
                                        </Field>
                                    </div>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-call_number`}>Nomor Panggil</FieldLabel>
                                            <Input
                                                id={`${idPrefix}-call_number`}
                                                type="text"
                                                placeholder="Misal: 342.02 IND k"
                                                value={data.call_number}
                                                onChange={(e) => onChange({ call_number: e.target.value })}
                                            />
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-isbn`}>ISBN</FieldLabel>
                                            <Input
                                                id={`${idPrefix}-isbn`}
                                                type="text"
                                                placeholder="Misal: 978-602-..."
                                                value={data.isbn}
                                                onChange={(e) => onChange({ isbn: e.target.value })}
                                            />
                                        </Field>
                                    </div>
                                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-physical_description`}>
                                                Deskripsi Fisik
                                            </FieldLabel>
                                            <Input
                                                id={`${idPrefix}-physical_description`}
                                                type="text"
                                                placeholder="Misal: xii, 240 hlm.; 21 cm"
                                                value={data.physical_description}
                                                onChange={(e) => onChange({ physical_description: e.target.value })}
                                            />
                                        </Field>
                                        <Field>
                                            <FieldLabel htmlFor={`${idPrefix}-classification`}>Klasifikasi</FieldLabel>
                                            <Input
                                                id={`${idPrefix}-classification`}
                                                type="text"
                                                value={data.classification}
                                                onChange={(e) => onChange({ classification: e.target.value })}
                                            />
                                        </Field>
                                    </div>
                                </>
                            ) : null}

                            {isArtikel ? (
                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <Field data-invalid={errors.publication_year ? true : undefined}>
                                        <FieldLabel htmlFor={`${idPrefix}-publication_year`}>
                                            Tahun
                                            <RequiredMark />
                                        </FieldLabel>
                                        <OptionSelect
                                            id={`${idPrefix}-publication_year`}
                                            value={data.publication_year}
                                            placeholder="Pilih Tahun"
                                            items={yearItems}
                                            invalid={Boolean(errors.publication_year)}
                                            onChange={(value) => onChange({ publication_year: value })}
                                        />
                                        {errors.publication_year ? (
                                            <FieldError>{errors.publication_year}</FieldError>
                                        ) : null}
                                    </Field>
                                    <Field>
                                        <FieldLabel htmlFor={`${idPrefix}-enacted_date`}>Tanggal Artikel</FieldLabel>
                                        <Input
                                            id={`${idPrefix}-enacted_date`}
                                            type="date"
                                            value={data.enacted_date}
                                            onChange={(e) => onChange({ enacted_date: e.target.value })}
                                        />
                                    </Field>
                                </div>
                            ) : null}
                        </FieldGroup>
                    </FieldSet>

                    <FieldSeparator />

                    <FieldSet>
                        <FieldLegend>Katalog &amp; Status JDIH</FieldLegend>
                        <FieldGroup>
                            {isPeraturan || isArtikel || isMonografi ? (
                                <Field data-invalid={errors.source ? true : undefined}>
                                    <FieldLabel htmlFor={`${idPrefix}-source`}>
                                        {isMonografi ? 'Anotasi' : 'Sumber'}
                                        {isArtikel ? <RequiredMark /> : null}
                                    </FieldLabel>
                                    <Textarea
                                        id={`${idPrefix}-source`}
                                        rows={3}
                                        required={isArtikel}
                                        placeholder={
                                            isPeraturan
                                                ? 'Misal: LN Tahun 2025 No. 12, TLN No. 6980'
                                                : isArtikel
                                                  ? 'Misal: Jurnal Legislasi Indonesia Vol. 21 No. 2'
                                                  : undefined
                                        }
                                        value={data.source}
                                        onChange={(e) => onChange({ source: e.target.value })}
                                        aria-invalid={errors.source ? true : undefined}
                                    />
                                    {errors.source ? <FieldError>{errors.source}</FieldError> : null}
                                </Field>
                            ) : null}

                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                <Field data-invalid={errors.language_id ? true : undefined}>
                                    <FieldLabel htmlFor={`${idPrefix}-language_id`}>
                                        Bahasa
                                        {isArtikel || isPutusan ? <RequiredMark /> : null}
                                    </FieldLabel>
                                    <OptionSelect
                                        id={`${idPrefix}-language_id`}
                                        value={data.language_id ? String(data.language_id) : ''}
                                        placeholder="Pilih Bahasa"
                                        items={languageItems}
                                        invalid={Boolean(errors.language_id)}
                                        onChange={(value) => onChange({ language_id: Number(value || 0) })}
                                    />
                                    {errors.language_id ? <FieldError>{errors.language_id}</FieldError> : null}
                                </Field>

                                <Field>
                                    <FieldLabel htmlFor={`${idPrefix}-legal_field_id`}>Bidang Hukum</FieldLabel>
                                    <OptionSelect
                                        id={`${idPrefix}-legal_field_id`}
                                        value={data.legal_field_id ? String(data.legal_field_id) : ''}
                                        placeholder="Pilih Bidang Hukum"
                                        items={legalFieldItems}
                                        onChange={(value) => onChange({ legal_field_id: Number(value || 0) })}
                                    />
                                </Field>
                            </div>

                            {isPeraturan ? (
                                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                    <Field>
                                        <FieldLabel htmlFor={`${idPrefix}-government_affair_id`}>
                                            Urusan Pemerintahan
                                        </FieldLabel>
                                        <OptionSelect
                                            id={`${idPrefix}-government_affair_id`}
                                            value={data.government_affair_id ? String(data.government_affair_id) : ''}
                                            placeholder="Pilih Urusan Pemerintahan"
                                            items={affairItems}
                                            onChange={(value) => onChange({ government_affair_id: Number(value || 0) })}
                                        />
                                    </Field>
                                    <Field data-invalid={errors.legal_status ? true : undefined}>
                                        <FieldLabel htmlFor={`${idPrefix}-legal_status`}>
                                            Status Peraturan
                                            <RequiredMark />
                                        </FieldLabel>
                                        <OptionSelect
                                            id={`${idPrefix}-legal_status`}
                                            value={data.legal_status}
                                            placeholder="Pilih Status Peraturan"
                                            items={legalStatusItems}
                                            invalid={Boolean(errors.legal_status)}
                                            onChange={(value) => onChange({ legal_status: value })}
                                        />
                                        <FieldDescription>
                                            Diperbarui otomatis saat menambah relasi Mencabut/Dicabut Dengan.
                                        </FieldDescription>
                                        {errors.legal_status ? <FieldError>{errors.legal_status}</FieldError> : null}
                                    </Field>
                                </div>
                            ) : null}

                            <Field>
                                <FieldLabel htmlFor={`${idPrefix}-teu`}>
                                    TEU (Tajuk Entri Utama) Badan / Pengarang
                                </FieldLabel>
                                <Input
                                    id={`${idPrefix}-teu`}
                                    type="text"
                                    placeholder="Misal: Indonesia. Kementerian Hukum"
                                    value={data.teu}
                                    onChange={(e) => onChange({ teu: e.target.value })}
                                />
                            </Field>
                        </FieldGroup>
                    </FieldSet>
                </>
            ) : null}

            {showFiles ? (
                <>
                    {!isMonografi ? (
                        <Field>
                            <FieldLabel htmlFor={`${idPrefix}-attachment_title`}>
                                Judul Berkas Utama (opsional)
                            </FieldLabel>
                            <Input
                                id={`${idPrefix}-attachment_title`}
                                type="text"
                                placeholder="Kosongkan untuk menggunakan judul dokumen"
                                value={data.attachment_title}
                                onChange={(e) => onChange({ attachment_title: e.target.value })}
                            />
                        </Field>
                    ) : null}

                    <Field data-invalid={errors.file ? true : undefined}>
                        <FieldLabel htmlFor={`${idPrefix}-file`}>
                            Berkas Dokumen Hukum
                            {fileRequired ? <RequiredMark /> : null}
                        </FieldLabel>
                        <DocumentFileDrop
                            id={`${idPrefix}-file`}
                            accept="application/pdf,.pdf"
                            maxSize={16 * 1024 * 1024}
                            required={fileRequired}
                            invalid={Boolean(errors.file)}
                            existingFileName={existingFileName}
                            label="Berkas Dokumen Hukum"
                            hint="PDF wajib. Letakkan berkas di sini atau pilih berkas. Maks. 16 MB."
                            pickLabel="Pilih berkas dokumen"
                            onFile={(file) => onChange({ file })}
                        />
                        {errors.file ? <FieldError>{errors.file}</FieldError> : null}
                    </Field>

                    {isPeraturan || isMonografi || isPutusan ? (
                        <Field data-invalid={errors.abstract_file ? true : undefined}>
                            <FieldLabel htmlFor={`${idPrefix}-abstract_file`}>Berkas Abstrak</FieldLabel>
                            <DocumentFileDrop
                                id={`${idPrefix}-abstract_file`}
                                accept="application/pdf,.pdf"
                                maxSize={16 * 1024 * 1024}
                                invalid={Boolean(errors.abstract_file)}
                                label="Berkas Abstrak"
                                hint="PDF abstrak. Letakkan berkas di sini atau pilih berkas. Maks. 16 MB."
                                pickLabel="Pilih berkas abstrak"
                                onFile={(file) => onChange({ abstract_file: file })}
                            />
                            {errors.abstract_file ? <FieldError>{errors.abstract_file}</FieldError> : null}
                        </Field>
                    ) : null}

                    {isMonografi ? (
                        <Field data-invalid={errors.cover_file ? true : undefined}>
                            <FieldLabel htmlFor={`${idPrefix}-cover_file`}>Gambar Sampul</FieldLabel>
                            <DocumentFileDrop
                                id={`${idPrefix}-cover_file`}
                                accept="image/png,image/jpeg,image/bmp,.png,.jpg,.jpeg,.bmp"
                                maxSize={10 * 1024 * 1024}
                                invalid={Boolean(errors.cover_file)}
                                label="Gambar Sampul"
                                hint="PNG, JPG, atau BMP. Letakkan berkas di sini atau pilih berkas. Maks. 10 MB."
                                pickLabel="Pilih gambar sampul"
                                onFile={(file) => onChange({ cover_file: file })}
                            />
                            {errors.cover_file ? <FieldError>{errors.cover_file}</FieldError> : null}
                        </Field>
                    ) : null}
                </>
            ) : null}

            {showPublish ? (
                <>
                    <Field orientation="horizontal" className="items-start">
                        <Checkbox
                            id={`${idPrefix}-is_published`}
                            checked={data.is_published}
                            onCheckedChange={(checked) => {
                                if (checked === true && !data.is_published) {
                                    setPublishConfirmOpen(true);
                                    return;
                                }
                                onChange({
                                    is_published: checked === true,
                                    is_featured: checked === true ? data.is_featured : false,
                                });
                            }}
                        />
                        <div className="flex flex-col gap-1">
                            <FieldLabel htmlFor={`${idPrefix}-is_published`} className="font-medium">
                                Publikasikan dokumen
                            </FieldLabel>
                            <FieldDescription>
                                Draft tidak tampil di portal. Jika dipublikasikan, halaman katalog dan berkas dapat
                                diunduh publik.
                            </FieldDescription>
                        </div>
                    </Field>
                    <Field orientation="horizontal" className="items-start">
                        <Checkbox
                            id={`${idPrefix}-is_featured`}
                            checked={data.is_featured}
                            disabled={!data.is_published}
                            onCheckedChange={(checked) => onChange({ is_featured: checked === true })}
                        />
                        <div className="flex flex-col gap-1">
                            <FieldLabel htmlFor={`${idPrefix}-is_featured`} className="font-medium">
                                Promosikan ke beranda
                            </FieldLabel>
                            <FieldDescription>
                                Beranda hanya menampilkan dokumen yang sudah dipublikasikan.
                            </FieldDescription>
                        </div>
                    </Field>
                    <AlertDialog open={publishConfirmOpen} onOpenChange={setPublishConfirmOpen}>
                        <AlertDialogContent>
                            <AlertDialogHeader>
                                <AlertDialogTitle>Publikasikan dokumen?</AlertDialogTitle>
                                <AlertDialogDescription>
                                    Dokumen dan berkas akan tampil di portal publik dan dapat diunduh pengunjung. Klik
                                    Simpan untuk menerapkan perubahan ini.
                                </AlertDialogDescription>
                            </AlertDialogHeader>
                            <AlertDialogFooter>
                                <AlertDialogCancel>Batal</AlertDialogCancel>
                                <AlertDialogAction
                                    onClick={() => {
                                        onChange({ is_published: true });
                                        setPublishConfirmOpen(false);
                                    }}
                                >
                                    Ya, tandai untuk dipublikasikan
                                </AlertDialogAction>
                            </AlertDialogFooter>
                        </AlertDialogContent>
                    </AlertDialog>
                </>
            ) : null}
        </FieldGroup>
    );
}
