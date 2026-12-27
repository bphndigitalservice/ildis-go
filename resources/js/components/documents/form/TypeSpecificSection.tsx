import { OptionSelect, RequiredMark, type SelectOptionItem } from '@/components/documents/form/FormControls';
import {
    acquisitionItems,
    cassationItems,
    yearItems,
    type DocumentFormData,
    type DocumentFormErrors,
} from '@/components/documents/form/types';
import { DatePicker } from '@/components/ui/date-picker';
import { Field, FieldError, FieldGroup, FieldLabel, FieldLegend, FieldSet } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';

interface SectionProps {
    data: DocumentFormData;
    errors: DocumentFormErrors;
    idPrefix: string;
    regionItems: SelectOptionItem[];
    onChange: (patch: Partial<DocumentFormData>) => void;
}

function RegulationDetailsFields({ data, errors, idPrefix, regionItems, onChange }: SectionProps) {
    return (
        <>
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <Field data-invalid={errors.enacted_date ? true : undefined}>
                    <FieldLabel htmlFor={`${idPrefix}-enacted_date`}>
                        Tanggal Penetapan
                        <RequiredMark />
                    </FieldLabel>
                    <DatePicker
                        id={`${idPrefix}-enacted_date`}
                        required
                        value={data.enacted_date}
                        placeholder="Pilih tanggal penetapan"
                        invalid={Boolean(errors.enacted_date)}
                        onChange={(value) => onChange({ enacted_date: value })}
                    />
                    {errors.enacted_date ? <FieldError>{errors.enacted_date}</FieldError> : null}
                </Field>
                <Field>
                    <FieldLabel htmlFor={`${idPrefix}-promulgated_date`}>Tanggal Pengundangan</FieldLabel>
                    <DatePicker
                        id={`${idPrefix}-promulgated_date`}
                        value={data.promulgated_date}
                        placeholder="Pilih tanggal pengundangan"
                        onChange={(value) => onChange({ promulgated_date: value })}
                    />
                </Field>
            </div>
            <Field data-invalid={errors.publication_place ? true : undefined}>
                <FieldLabel htmlFor={`${idPrefix}-publication_place`}>Tempat Penetapan</FieldLabel>
                <OptionSelect
                    id={`${idPrefix}-publication_place`}
                    value={data.publication_place}
                    placeholder="Pilih Tempat Penetapan"
                    items={regionItems}
                    invalid={Boolean(errors.publication_place)}
                    onChange={(value) => onChange({ publication_place: value })}
                />
                {errors.publication_place ? <FieldError>{errors.publication_place}</FieldError> : null}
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
                        placeholder="Nama instansi pemrakarsa"
                        value={data.initiative}
                        onChange={(e) => onChange({ initiative: e.target.value })}
                    />
                </Field>
            </div>
        </>
    );
}

function CourtDecisionDetailsFields({ data, errors, idPrefix, regionItems, onChange }: SectionProps) {
    return (
        <>
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <Field>
                    <FieldLabel htmlFor={`${idPrefix}-court_institution`}>Lembaga Peradilan</FieldLabel>
                    <Input
                        id={`${idPrefix}-court_institution`}
                        type="text"
                        placeholder="Misal: Mahkamah Konstitusi"
                        value={data.court_institution}
                        onChange={(e) => onChange({ court_institution: e.target.value })}
                    />
                </Field>
                <Field data-invalid={errors.publication_place ? true : undefined}>
                    <FieldLabel htmlFor={`${idPrefix}-publication_place`}>Kota Pengadilan</FieldLabel>
                    <OptionSelect
                        id={`${idPrefix}-publication_place`}
                        value={data.publication_place}
                        placeholder="Pilih Kota Pengadilan"
                        items={regionItems}
                        invalid={Boolean(errors.publication_place)}
                        onChange={(value) => onChange({ publication_place: value })}
                    />
                    {errors.publication_place ? <FieldError>{errors.publication_place}</FieldError> : null}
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
                    <DatePicker
                        id={`${idPrefix}-enacted_date`}
                        required
                        value={data.enacted_date}
                        placeholder="Pilih tanggal putusan"
                        invalid={Boolean(errors.enacted_date)}
                        onChange={(value) => onChange({ enacted_date: value })}
                    />
                    {errors.enacted_date ? <FieldError>{errors.enacted_date}</FieldError> : null}
                </Field>
                <Field>
                    <FieldLabel htmlFor={`${idPrefix}-sub_classification`}>Tingkat Kasasi</FieldLabel>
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
                    <FieldLabel htmlFor={`${idPrefix}-signatory`}>Hakim / Panitera Penandatangan</FieldLabel>
                    <Input
                        id={`${idPrefix}-signatory`}
                        type="text"
                        value={data.signatory}
                        onChange={(e) => onChange({ signatory: e.target.value })}
                    />
                </Field>
            </div>
            <Field>
                <FieldLabel htmlFor={`${idPrefix}-case_classification`}>Klasifikasi Perkara</FieldLabel>
                <Textarea
                    id={`${idPrefix}-case_classification`}
                    rows={3}
                    value={data.case_classification}
                    onChange={(e) => onChange({ case_classification: e.target.value })}
                />
            </Field>
        </>
    );
}

function MonographDetailsFields({ data, errors, idPrefix, regionItems, onChange }: SectionProps) {
    return (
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
                    {errors.publication_year ? <FieldError>{errors.publication_year}</FieldError> : null}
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
                    {errors.publication_place ? <FieldError>{errors.publication_place}</FieldError> : null}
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
                    {errors.acquisition_source ? <FieldError>{errors.acquisition_source}</FieldError> : null}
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
                    <FieldLabel htmlFor={`${idPrefix}-physical_description`}>Deskripsi Fisik</FieldLabel>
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
    );
}

function ArticleDetailsFields({ data, errors, idPrefix, onChange }: Omit<SectionProps, 'regionItems'>) {
    return (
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
                {errors.publication_year ? <FieldError>{errors.publication_year}</FieldError> : null}
            </Field>
            <Field>
                <FieldLabel htmlFor={`${idPrefix}-enacted_date`}>Tanggal Artikel</FieldLabel>
                <DatePicker
                    id={`${idPrefix}-enacted_date`}
                    value={data.enacted_date}
                    placeholder="Pilih tanggal artikel"
                    onChange={(value) => onChange({ enacted_date: value })}
                />
            </Field>
        </div>
    );
}

export function TypeSpecificSection(props: SectionProps) {
    const { document_type_code } = props.data;
    const legend =
        document_type_code === 4
            ? 'Identitas Peradilan'
            : document_type_code === 1
              ? 'Penetapan & Pengundangan'
              : 'Detail Penerbitan';

    return (
        <FieldSet>
            <FieldLegend>{legend}</FieldLegend>
            <FieldGroup>
                {document_type_code === 1 ? <RegulationDetailsFields {...props} /> : null}
                {document_type_code === 2 ? <MonographDetailsFields {...props} /> : null}
                {document_type_code === 3 ? <ArticleDetailsFields {...props} /> : null}
                {document_type_code === 4 ? <CourtDecisionDetailsFields {...props} /> : null}
            </FieldGroup>
        </FieldSet>
    );
}
