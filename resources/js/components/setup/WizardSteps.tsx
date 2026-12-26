import { useMemo } from 'react';

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import {
    Field,
    FieldDescription,
    FieldError,
    FieldGroup,
    FieldLabel,
    FieldLegend,
    FieldSet,
} from '@/components/ui/field';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Textarea } from '@/components/ui/textarea';

import {
    filled,
    shortName,
    type InstallMode,
    type MemberTypeOption,
    type MySQLSummary,
    type SetupFormData,
    type SetupFormErrors,
    type WizardFieldChange,
} from './wizard-model';
import { AdminAccountFields, WizardTextField } from './WizardFields';

export function ModeStep({
    mode,
    error,
    onSelectMode,
}: {
    mode: InstallMode | '';
    error?: string;
    onSelectMode: (mode: InstallMode) => void;
}) {
    return (
        <FieldSet>
            <FieldLegend>Mode instalasi</FieldLegend>
            <RadioGroup
                name="install_mode"
                value={mode}
                onValueChange={(value) => {
                    if (value === 'fresh' || value === 'migration') {
                        onSelectMode(value);
                    }
                }}
            >
                <Field orientation="horizontal">
                    <RadioGroupItem value="fresh" id="install-mode-fresh" />
                    <FieldLabel htmlFor="install-mode-fresh" className="font-normal">
                        Instalasi baru — mulai portal JDIH dari awal
                    </FieldLabel>
                </Field>
                <Field orientation="horizontal">
                    <RadioGroupItem value="migration" id="install-mode-migration" />
                    <FieldLabel htmlFor="install-mode-migration" className="font-normal">
                        Migrasi — impor data dari ILDIS Yii 2 / MySQL
                    </FieldLabel>
                </Field>
            </RadioGroup>
            {error ? <FieldError>{error}</FieldError> : null}
        </FieldSet>
    );
}

export function MySQLSourceStep({
    data,
    errors,
    testing,
    testError,
    mysqlSummary,
    onChange,
    onTestMysql,
}: {
    data: SetupFormData;
    errors: SetupFormErrors;
    testing: boolean;
    testError: string;
    mysqlSummary: MySQLSummary | null;
    onChange: WizardFieldChange;
    onTestMysql: () => void;
}) {
    return (
        <FieldGroup>
            <WizardTextField
                name="mysql_host"
                label="Host MySQL"
                placeholder="127.0.0.1"
                value={data.mysql_host}
                error={errors.mysql_host}
                onChange={onChange}
            />
            <WizardTextField
                name="mysql_port"
                label="Port MySQL"
                inputMode="numeric"
                value={data.mysql_port}
                error={errors.mysql_port}
                onChange={onChange}
            />
            <WizardTextField
                name="mysql_database"
                label="Database MySQL"
                value={data.mysql_database}
                error={errors.mysql_database}
                onChange={onChange}
            />
            <WizardTextField
                name="mysql_username"
                label="Username MySQL"
                autoComplete="off"
                value={data.mysql_username}
                error={errors.mysql_username}
                onChange={onChange}
            />
            <WizardTextField
                name="mysql_password"
                label="Kata sandi MySQL"
                type="password"
                autoComplete="new-password"
                description="Opsional jika akun MySQL tidak memakai kata sandi."
                value={data.mysql_password}
                error={errors.mysql_password}
                onChange={onChange}
            />
            <WizardTextField
                name="legacy_files_path"
                label="Path berkas legacy"
                description="Opsional. Path root repositori Yii 2 untuk menyalin dokumen dan gambar."
                value={data.legacy_files_path}
                error={errors.legacy_files_path}
                onChange={onChange}
            />
            <div className="flex flex-col gap-3">
                <Button type="button" variant="outline" onClick={onTestMysql} disabled={testing}>
                    {testing ? <Spinner data-icon="inline-start" /> : null}
                    {testing ? 'Menguji koneksi...' : 'Uji koneksi'}
                </Button>
                {testError ? (
                    <Alert variant="destructive">
                        <AlertTitle>Koneksi gagal</AlertTitle>
                        <AlertDescription>{testError}</AlertDescription>
                    </Alert>
                ) : null}
                {mysqlSummary ? (
                    <Alert>
                        <AlertTitle>Koneksi berhasil</AlertTitle>
                        <AlertDescription>
                            Ditemukan {mysqlSummary.users_count} pengguna dan {mysqlSummary.documents_count} dokumen.
                            {mysqlSummary.detected_institution_name
                                ? ` Nama instansi terdeteksi: ${mysqlSummary.detected_institution_name}.`
                                : ''}
                        </AlertDescription>
                    </Alert>
                ) : null}
            </div>
        </FieldGroup>
    );
}

export function InstitutionStep({
    data,
    errors,
    memberTypes,
    selectedType,
    onChange,
}: {
    data: SetupFormData;
    errors: SetupFormErrors;
    memberTypes: MemberTypeOption[];
    selectedType?: MemberTypeOption;
    onChange: WizardFieldChange;
}) {
    const memberTypeItems = useMemo(
        () => [
            { label: '— Pilih tipe anggota —', value: '' },
            ...memberTypes.map((option) => ({ label: option.label, value: option.key })),
        ],
        [memberTypes],
    );
    const previewShort = selectedType ? shortName(data.institution_name, selectedType.strip_prefixes) : '';
    const previewTitles = useMemo(() => {
        if (!selectedType || previewShort === '') {
            return [];
        }
        return selectedType.preview_templates.map(
            (template) => `${template.replaceAll('{{short}}', previewShort)} Nomor 1 Tahun 2026 tentang ...`,
        );
    }, [previewShort, selectedType]);

    return (
        <FieldGroup>
            <Field data-invalid={errors.member_type ? true : undefined}>
                <FieldLabel htmlFor="member_type">Tipe anggota JDIH</FieldLabel>
                <Select
                    items={memberTypeItems}
                    value={data.member_type}
                    onValueChange={(value) => onChange('member_type', value ?? '')}
                >
                    <SelectTrigger
                        id="member_type"
                        className="w-full"
                        aria-invalid={errors.member_type ? true : undefined}
                    >
                        <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectGroup>
                            {memberTypeItems.map((item) => (
                                <SelectItem key={item.value || 'empty'} value={item.value}>
                                    {item.label}
                                </SelectItem>
                            ))}
                        </SelectGroup>
                    </SelectContent>
                </Select>
                {errors.member_type ? <FieldError>{errors.member_type}</FieldError> : null}
            </Field>
            <WizardTextField
                name="institution_name"
                label="Nama instansi"
                placeholder={selectedType?.example_placeholder ?? 'Nama instansi'}
                description={selectedType?.example_placeholder}
                value={data.institution_name}
                error={errors.institution_name}
                onChange={onChange}
            />
            {selectedType && previewShort !== '' ? (
                <Alert>
                    <AlertTitle>Pratinjau penamaan</AlertTitle>
                    <AlertDescription>
                        <p>
                            {selectedType.display_prefix} {previewShort}
                        </p>
                        <ul className="mt-2 flex flex-col gap-1">
                            {previewTitles.map((title) => (
                                <li key={title}>{title}</li>
                            ))}
                        </ul>
                    </AlertDescription>
                </Alert>
            ) : null}
        </FieldGroup>
    );
}

export function ContactStep({
    data,
    errors,
    onChange,
}: {
    data: SetupFormData;
    errors: SetupFormErrors;
    onChange: WizardFieldChange;
}) {
    return (
        <FieldGroup>
            <Field data-invalid={errors.address ? true : undefined}>
                <FieldLabel htmlFor="address">Alamat</FieldLabel>
                <Textarea
                    id="address"
                    name="address"
                    rows={3}
                    value={data.address}
                    onChange={(e) => onChange('address', e.target.value)}
                    aria-invalid={errors.address ? true : undefined}
                />
                {errors.address ? <FieldError>{errors.address}</FieldError> : null}
            </Field>
            <WizardTextField name="phone" label="Telepon" value={data.phone} error={errors.phone} onChange={onChange} />
            <WizardTextField
                name="institution_email"
                label="Email instansi"
                type="email"
                value={data.institution_email}
                error={errors.institution_email}
                onChange={onChange}
            />
            <WizardTextField
                name="website"
                label="Situs web"
                inputMode="url"
                placeholder="https://"
                value={data.website}
                error={errors.website}
                onChange={onChange}
            />
        </FieldGroup>
    );
}

export function MigrationReviewStep({
    data,
    errors,
    selectedType,
    mysqlSummary,
    forceAdmin,
    onChange,
}: {
    data: SetupFormData;
    errors: SetupFormErrors;
    selectedType?: MemberTypeOption;
    mysqlSummary: MySQLSummary | null;
    forceAdmin: boolean;
    onChange: WizardFieldChange;
}) {
    const showAdmin = data.create_admin || forceAdmin;

    return (
        <FieldGroup>
            <Alert>
                <AlertTitle>Ringkasan migrasi</AlertTitle>
                <AlertDescription>
                    <ul className="flex flex-col gap-1">
                        <li>
                            MySQL: {data.mysql_host}:{data.mysql_port} / {data.mysql_database}
                        </li>
                        <li>Path berkas: {filled(data.legacy_files_path) ? data.legacy_files_path : 'tidak diisi'}</li>
                        <li>Tipe anggota: {selectedType?.label ?? data.member_type}</li>
                        <li>Nama instansi: {data.institution_name}</li>
                        {mysqlSummary ? (
                            <li>
                                Sumber: {mysqlSummary.users_count} pengguna, {mysqlSummary.documents_count} dokumen
                            </li>
                        ) : null}
                    </ul>
                </AlertDescription>
            </Alert>
            <Field orientation="horizontal">
                <Checkbox
                    id="create_admin"
                    checked={showAdmin}
                    disabled={forceAdmin}
                    onCheckedChange={(checked) => onChange('create_admin', checked === true)}
                />
                <FieldLabel htmlFor="create_admin" className="font-normal">
                    Buat akun superadmin baru
                </FieldLabel>
            </Field>
            <FieldDescription>
                {forceAdmin
                    ? 'Database lama tidak memiliki pengguna, jadi akun superadmin wajib dibuat.'
                    : 'Jika tidak dicentang, masuk setelah migrasi dengan akun yang sudah ada.'}
            </FieldDescription>
            {showAdmin ? <AdminAccountFields data={data} errors={errors} onChange={onChange} /> : null}
        </FieldGroup>
    );
}
