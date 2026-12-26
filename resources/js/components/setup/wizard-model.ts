export type InstallMode = 'fresh' | 'migration';

export interface MemberTypeOption {
    key: string;
    label: string;
    display_prefix: string;
    example_placeholder: string;
    strip_prefixes: string[];
    preview_templates: string[];
}

export interface SetupFormData {
    install_mode: InstallMode | '';
    name: string;
    username: string;
    email: string;
    password: string;
    password_confirmation: string;
    member_type: string;
    institution_name: string;
    address: string;
    phone: string;
    institution_email: string;
    website: string;
    mysql_host: string;
    mysql_port: string;
    mysql_database: string;
    mysql_username: string;
    mysql_password: string;
    legacy_files_path: string;
    create_admin: boolean;
}

export type SetupFormErrors = Partial<Record<keyof SetupFormData, string>>;

export type WizardFieldChange = <K extends keyof SetupFormData>(key: K, value: SetupFormData[K]) => void;

export interface MySQLSummary {
    users_count: number;
    documents_count: number;
    detected_institution_name: string;
}

export const initialSetupForm: SetupFormData = {
    install_mode: '',
    name: '',
    username: '',
    email: '',
    password: '',
    password_confirmation: '',
    member_type: '',
    institution_name: '',
    address: '',
    phone: '',
    institution_email: '',
    website: '',
    mysql_host: '',
    mysql_port: '3306',
    mysql_database: '',
    mysql_username: '',
    mysql_password: '',
    legacy_files_path: '',
    create_admin: false,
};

export const freshSteps = [
    '1. Installation Mode',
    '2. Admin Account',
    '3. Member Type & Institution',
    '4. Contact & Address',
] as const;

export const migrationSteps = [
    '1. Installation Mode',
    '2. Legacy MySQL Source',
    '3. Member Type & Institution',
    '4. Admin & Review',
] as const;

const fieldSteps: Record<InstallMode, Record<string, number>> = {
    fresh: {
        install_mode: 1,
        name: 2,
        username: 2,
        email: 2,
        password: 2,
        password_confirmation: 2,
        member_type: 3,
        institution_name: 3,
        address: 4,
        phone: 4,
        institution_email: 4,
        website: 4,
    },
    migration: {
        install_mode: 1,
        mysql_host: 2,
        mysql_port: 2,
        mysql_database: 2,
        mysql_username: 2,
        mysql_password: 2,
        legacy_files_path: 2,
        member_type: 3,
        institution_name: 3,
        create_admin: 4,
        name: 4,
        username: 4,
        email: 4,
        password: 4,
        password_confirmation: 4,
    },
};

export const mysqlConnectionFields: ReadonlySet<keyof SetupFormData> = new Set([
    'mysql_host',
    'mysql_port',
    'mysql_database',
    'mysql_username',
    'mysql_password',
]);

export function plainText(value: string): string {
    return value.replace(/<[^>]*>/g, '').trim();
}

export function filled(value: string): boolean {
    return value.trim() !== '';
}

export function parseMysqlPort(value: string): number | null {
    const trimmed = value.trim();
    if (!/^\d+$/.test(trimmed)) {
        return null;
    }
    const port = Number(trimmed);
    if (port < 1 || port > 65535) {
        return null;
    }
    return port;
}

export function readXsrfToken(): string {
    const parts = document.cookie.split(';');
    for (const part of parts) {
        const [name, ...rest] = part.trim().split('=');
        if (name === 'XSRF-TOKEN') {
            return decodeURIComponent(rest.join('='));
        }
    }
    return '';
}

export function shortName(rawName: string, stripPrefixes: string[]): string {
    let clean = rawName.trim();
    if (clean === '') {
        return '';
    }

    let changed = true;
    while (changed) {
        changed = false;
        const lower = clean.toLowerCase();
        for (const prefix of stripPrefixes) {
            if (lower.startsWith(prefix.toLowerCase())) {
                clean = clean.slice(prefix.length).trim();
                changed = true;
                break;
            }
        }
    }

    return clean;
}

export function earliestErrorStep(mode: InstallMode | '', errors: Record<string, string | undefined>): number | null {
    const keys = Object.keys(errors).filter((key) => errors[key]);
    if (keys.length === 0) {
        return null;
    }
    if (mode !== 'fresh' && mode !== 'migration') {
        return 1;
    }

    let earliest = 4;
    for (const key of keys) {
        const step = fieldSteps[mode][key] ?? 1;
        if (step < earliest) {
            earliest = step;
        }
    }
    return earliest;
}

export function validateMysqlFields(data: SetupFormData): { errors: SetupFormErrors; port: number | null } {
    const errors: SetupFormErrors = {};
    if (!filled(data.mysql_host)) {
        errors.mysql_host = 'Host MySQL wajib diisi.';
    }
    if (!filled(data.mysql_database)) {
        errors.mysql_database = 'Nama database MySQL wajib diisi.';
    }
    if (!filled(data.mysql_username)) {
        errors.mysql_username = 'Username MySQL wajib diisi.';
    }
    const port = parseMysqlPort(data.mysql_port);
    if (port === null) {
        errors.mysql_port = filled(data.mysql_port)
            ? 'Port MySQL harus berupa angka 1–65535.'
            : 'Port MySQL wajib diisi.';
    }
    return { errors, port };
}

function validateAdmin(data: SetupFormData, nextErrors: SetupFormErrors) {
    if (!filled(data.name)) {
        nextErrors.name = 'Nama lengkap wajib diisi.';
    }
    if (!filled(data.username)) {
        nextErrors.username = 'Username wajib diisi.';
    } else if (!/^[A-Za-z0-9_-]+$/.test(data.username.trim()) || data.username.trim().length > 100) {
        nextErrors.username = 'Username hanya boleh berisi huruf, angka, garis bawah, atau tanda hubung.';
    }
    if (!filled(data.email) || !data.email.includes('@')) {
        nextErrors.email = 'Alamat email yang valid wajib diisi.';
    }
    if (data.password.length < 8) {
        nextErrors.password = 'Kata sandi minimal 8 karakter.';
    }
    if (data.password !== data.password_confirmation) {
        nextErrors.password_confirmation = 'Konfirmasi kata sandi tidak cocok.';
    }
}

export function validateWizardStep(
    step: number,
    data: SetupFormData,
    mysqlSummary: MySQLSummary | null,
    forceAdmin: boolean,
): SetupFormErrors {
    const mode = data.install_mode;
    const nextErrors: SetupFormErrors = {};

    if (step === 1 && mode !== 'fresh' && mode !== 'migration') {
        nextErrors.install_mode = 'Pilih mode instalasi.';
    }

    if (step === 2 && mode === 'fresh') {
        validateAdmin(data, nextErrors);
    }

    if (step === 2 && mode === 'migration') {
        Object.assign(nextErrors, validateMysqlFields(data).errors);
        if (mysqlSummary === null) {
            nextErrors.mysql_host = nextErrors.mysql_host ?? 'Uji koneksi MySQL terlebih dahulu.';
        }
    }

    if (step === 3) {
        if (!filled(data.member_type)) {
            nextErrors.member_type = 'Pilih tipe anggota JDIH.';
        }
        if (!filled(data.institution_name)) {
            nextErrors.institution_name = 'Nama instansi wajib diisi.';
        }
    }

    if (step === 4 && mode === 'fresh') {
        if (!filled(data.address)) {
            nextErrors.address = 'Alamat wajib diisi.';
        }
        if (data.phone.trim().length > 100) {
            nextErrors.phone = 'Telepon maksimal 100 karakter.';
        }
    }

    if (step === 4 && mode === 'migration' && (data.create_admin || forceAdmin)) {
        validateAdmin(data, nextErrors);
    }

    return nextErrors;
}

interface RawTestMysqlResponse {
    ok?: unknown;
    error?: unknown;
    errors?: Record<string, unknown>;
    summary?: Partial<MySQLSummary>;
}

export function parseTestMysqlResponse(
    okResponse: boolean,
    payload: unknown,
): { ok: true; summary: MySQLSummary } | { ok: false; error: string } {
    const record = payload && typeof payload === 'object' ? (payload as RawTestMysqlResponse) : null;
    if (!okResponse || !record || record.ok !== true) {
        return { ok: false, error: firstJsonError(record) || 'Koneksi MySQL gagal.' };
    }

    const summary = record.summary ?? {};
    return {
        ok: true,
        summary: {
            users_count: Number(summary.users_count ?? 0),
            documents_count: Number(summary.documents_count ?? 0),
            detected_institution_name: String(summary.detected_institution_name ?? ''),
        },
    };
}

function firstJsonError(record: RawTestMysqlResponse | null): string {
    if (!record) {
        return '';
    }
    if (typeof record.error === 'string' && record.error !== '') {
        return record.error;
    }
    if (record.errors) {
        for (const value of Object.values(record.errors)) {
            if (typeof value === 'string' && value !== '') {
                return value;
            }
            if (Array.isArray(value) && typeof value[0] === 'string') {
                return value[0];
            }
        }
    }
    return '';
}
