import { useState } from 'react';

import { OptionSelect, RequiredMark } from '@/components/documents/form/FormControls';
import { TypeSpecificSection } from '@/components/documents/form/TypeSpecificSection';
import {
    childrenOf,
    composeRegulationTitle,
    documentTypeItems,
    duplicateJenisNames,
    emptyLookups,
    emptyRegulationNaming,
    jenisOptionLabel,
    jenisOptionsForCode,
    legalStatusItems,
    namedItems,
    pinnedJenis,
    selectionFromTypeId,
    subtypeLabels,
    yearItems,
    type DocumentFormData,
    type DocumentFormErrors,
    type DocumentLookups,
    type DocumentTypeOption,
    type RegulationNaming,
} from '@/components/documents/form/types';
import { Button } from '@/components/ui/button';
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

export function DocumentMetaFields({
    data,
    errors,
    documentTypes,
    lookups = emptyLookups,
    regulationNaming = emptyRegulationNaming,
    autoTitle = false,
    idPrefix,
    onChange,
}: {
    data: DocumentFormData;
    errors: DocumentFormErrors;
    documentTypes: DocumentTypeOption[];
    lookups?: DocumentLookups;
    regulationNaming?: RegulationNaming;
    autoTitle?: boolean;
    idPrefix: string;
    onChange: (patch: Partial<DocumentFormData>) => void;
}) {
    const jenisOptions = jenisOptionsForCode(documentTypes, data.document_type_code);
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
    const duplicateNames = duplicateJenisNames(jenisOptions);
    const typeNameById = new Map(documentTypes.map((type) => [type.id, type.name]));
    const jenisItems = jenisOptions
        .map((type) => ({
            label: jenisOptionLabel(
                type.name,
                type.parent_id != null ? typeNameById.get(type.parent_id) : undefined,
                duplicateNames.has(type.name),
            ),
            value: String(type.id),
            name: type.name,
        }))
        .sort((left, right) => {
            const leftRank = rankJenis(left.name);
            const rightRank = rankJenis(right.name);
            return leftRank !== rightRank ? leftRank - rightRank : left.label.localeCompare(right.label, 'id');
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
        const prefix = jenis ? regulationNaming.title_prefixes?.[jenis.name] : undefined;
        return prefix ? { title: composeRegulationTitle(prefix, nextNumber, nextYear) } : {};
    }

    function resetAutoTitle() {
        if (!activeTitlePrefix) return;
        setTitleDirty(false);
        onChange({ title: composeRegulationTitle(activeTitlePrefix, data.regulation_number, data.publication_year) });
    }

    return (
        <FieldGroup>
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
                                onValueChange={(value) =>
                                    onChange({ document_type_code: Number(value ?? 1), document_type_id: 0 })
                                }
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
                            {errors.document_type_code ? <FieldError>{errors.document_type_code}</FieldError> : null}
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
                                    onChange={(value) => {
                                        const nextId = Number(value || 0);
                                        onChange({
                                            document_type_id: nextId,
                                            ...autoTitlePatch(nextId, data.regulation_number, data.publication_year),
                                        });
                                    }}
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
                            {errors.document_type_id ? <FieldError>{errors.document_type_id}</FieldError> : null}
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
                                {errors.regulation_number ? <FieldError>{errors.regulation_number}</FieldError> : null}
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
                                {errors.publication_year ? <FieldError>{errors.publication_year}</FieldError> : null}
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

            <TypeSpecificSection
                data={data}
                errors={errors}
                idPrefix={idPrefix}
                regionItems={regionItems}
                onChange={onChange}
            />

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
                        <FieldLabel htmlFor={`${idPrefix}-teu`}>TEU (Tajuk Entri Utama) Badan / Pengarang</FieldLabel>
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
        </FieldGroup>
    );
}
