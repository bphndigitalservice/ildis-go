import { Head, useForm, usePage } from '@inertiajs/react';
import { type FormEvent, useEffect, useMemo, useState } from 'react';

import { BrandLogo, CustomLogo } from '@/components/BrandLogo';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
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
import { Input } from '@/components/ui/input';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Textarea } from '@/components/ui/textarea';
import type { SharedProps } from '@/types/inertia';

type InstallMode = 'fresh' | 'migration';

interface MemberTypeOption {
    key: string;
    label: string;
    display_prefix: string;
    example_placeholder: string;
    strip_prefixes: string[];
    preview_templates: string[];
}

interface SetupFormData {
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

interface MySQLSummary {
    users_count: number;
    documents_count: number;
    detected_institution_name: string;
}

const freshSteps = [
    '1. Installation Mode',
    '2. Admin Account',
    '3. Member Type & Institution',
    '4. Contact & Address',
] as const;

const migrationSteps = [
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

function plainText(value: string) {
    return value.replace(/<[^>]*>/g, '').trim();
}

function filled(value: string) {
    return value.trim() !== '';
}

function parseMysqlPort(value: string): number | null {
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

function validUsername(value: string) {
    return /^[A-Za-z0-9_-]+$/.test(value.trim());
}

function readXsrfToken() {
    const parts = document.cookie.split(';');
    for (const part of parts) {
        const [name, ...rest] = part.trim().split('=');
        if (name === 'XSRF-TOKEN') {
            return decodeURIComponent(rest.join('='));
        }
    }
    return '';
}

function shortName(rawName: string, stripPrefixes: string[]) {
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

function earliestErrorStep(mode: InstallMode | '', errors: Record<string, string | undefined>) {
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

function firstJsonError(payload: unknown) {
    if (!payload || typeof payload !== 'object') {
        return '';
    }
    const record = payload as { error?: unknown; errors?: Record<string, unknown> };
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

function SetupMark({ name, logo }: { name: string; logo?: string }) {
    return (
        <div className="flex items-center gap-2.5">
            <BrandLogo alt={name} width={32} height={32} className="h-8 w-auto" />
            <CustomLogo src={logo} alt="" width={32} height={32} className="h-8 w-auto" />
        </div>
    );
}

export default function SetupWizard({ member_types = [] }: { member_types?: MemberTypeOption[] }) {
    const { props } = usePage<SharedProps>();
    const siteName = plainText(props.site?.instansi ?? '') || 'ILDIS';
    const form = useForm<SetupFormData>({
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
    });
    const [step, setStep] = useState(1);
    const [clientErrors, setClientErrors] = useState<Partial<Record<keyof SetupFormData, string>>>({});
    const [testing, setTesting] = useState(false);
    const [testError, setTestError] = useState('');
    const [mysqlSummary, setMysqlSummary] = useState<MySQLSummary | null>(null);

    const mode = form.data.install_mode;
    const steps = mode === 'migration' ? migrationSteps : freshSteps;
    const selectedType = member_types.find((option) => option.key === form.data.member_type);
    const memberTypeItems = [
        { label: '— Pilih tipe anggota —', value: '' },
        ...member_types.map((option) => ({ label: option.label, value: option.key })),
    ];
    const previewShort = selectedType ? shortName(form.data.institution_name, selectedType.strip_prefixes) : '';
    const forceAdmin = mode === 'migration' && mysqlSummary !== null && mysqlSummary.users_count === 0;
    const errors = { ...clientErrors, ...form.errors };

    const previewTitles = useMemo(() => {
        if (!selectedType || previewShort === '') {
            return [];
        }
        return selectedType.preview_templates.map(
            (template) => `${template.replaceAll('{{short}}', previewShort)} Nomor 1 Tahun 2026 tentang ...`,
        );
    }, [previewShort, selectedType]);

    useEffect(() => {
        const next = earliestErrorStep(form.data.install_mode, form.errors);
        if (next !== null) {
            setStep(next);
        }
    }, [form.data.install_mode, form.errors]);

    useEffect(() => {
        if (forceAdmin && !form.data.create_admin) {
            form.setData('create_admin', true);
        }
    }, [forceAdmin, form]);

    function fieldError(name: keyof SetupFormData) {
        return errors[name];
    }

    function clearMysqlTest() {
        setMysqlSummary(null);
        setTestError('');
    }

    function change<K extends keyof SetupFormData>(key: K, value: SetupFormData[K]) {
        form.setData(key, value as never);
        form.clearErrors(key);
        setClientErrors((current) => {
            if (!current[key]) {
                return current;
            }
            const next = { ...current };
            delete next[key];
            return next;
        });
        if (
            key === 'mysql_host' ||
            key === 'mysql_port' ||
            key === 'mysql_database' ||
            key === 'mysql_username' ||
            key === 'mysql_password'
        ) {
            clearMysqlTest();
        }
    }

    function validateAdmin(nextErrors: Partial<Record<keyof SetupFormData, string>>) {
        if (!filled(form.data.name)) {
            nextErrors.name = 'Nama lengkap wajib diisi.';
        }
        if (!filled(form.data.username)) {
            nextErrors.username = 'Username wajib diisi.';
        } else if (!validUsername(form.data.username) || form.data.username.trim().length > 100) {
            nextErrors.username = 'Username hanya boleh berisi huruf, angka, garis bawah, atau tanda hubung.';
        }
        if (!filled(form.data.email) || !form.data.email.includes('@')) {
            nextErrors.email = 'Alamat email yang valid wajib diisi.';
        }
        if (form.data.password.length < 8) {
            nextErrors.password = 'Kata sandi minimal 8 karakter.';
        }
        if (form.data.password !== form.data.password_confirmation) {
            nextErrors.password_confirmation = 'Konfirmasi kata sandi tidak cocok.';
        }
    }

    function validateStep(current: number) {
        const nextErrors: Partial<Record<keyof SetupFormData, string>> = {};

        if (current === 1 && mode !== 'fresh' && mode !== 'migration') {
            nextErrors.install_mode = 'Pilih mode instalasi.';
        }

        if (current === 2 && mode === 'fresh') {
            validateAdmin(nextErrors);
        }

        if (current === 2 && mode === 'migration') {
            if (!filled(form.data.mysql_host)) {
                nextErrors.mysql_host = 'Host MySQL wajib diisi.';
            }
            if (!filled(form.data.mysql_port)) {
                nextErrors.mysql_port = 'Port MySQL wajib diisi.';
            } else if (parseMysqlPort(form.data.mysql_port) === null) {
                nextErrors.mysql_port = 'Port MySQL harus berupa angka 1–65535.';
            }
            if (!filled(form.data.mysql_database)) {
                nextErrors.mysql_database = 'Nama database MySQL wajib diisi.';
            }
            if (!filled(form.data.mysql_username)) {
                nextErrors.mysql_username = 'Username MySQL wajib diisi.';
            }
            if (mysqlSummary === null) {
                nextErrors.mysql_host = nextErrors.mysql_host ?? 'Uji koneksi MySQL terlebih dahulu.';
            }
        }

        if (current === 3) {
            if (!filled(form.data.member_type)) {
                nextErrors.member_type = 'Pilih tipe anggota JDIH.';
            }
            if (!filled(form.data.institution_name)) {
                nextErrors.institution_name = 'Nama instansi wajib diisi.';
            }
        }

        if (current === 4 && mode === 'fresh' && !filled(form.data.address)) {
            nextErrors.address = 'Alamat wajib diisi.';
        }
        if (current === 4 && mode === 'fresh' && form.data.phone.trim().length > 100) {
            nextErrors.phone = 'Telepon maksimal 100 karakter.';
        }

        if (current === 4 && mode === 'migration' && (form.data.create_admin || forceAdmin)) {
            validateAdmin(nextErrors);
        }

        setClientErrors(nextErrors);
        return Object.keys(nextErrors).length === 0;
    }

    function goNext() {
        if (!validateStep(step)) {
            return;
        }
        setStep((current) => Math.min(4, current + 1));
    }

    function goBack() {
        setClientErrors({});
        setStep((current) => Math.max(1, current - 1));
    }

    async function testMysql() {
        const nextErrors: Partial<Record<keyof SetupFormData, string>> = {};
        if (!filled(form.data.mysql_host)) {
            nextErrors.mysql_host = 'Host MySQL wajib diisi.';
        }
        if (!filled(form.data.mysql_database)) {
            nextErrors.mysql_database = 'Nama database MySQL wajib diisi.';
        }
        if (!filled(form.data.mysql_username)) {
            nextErrors.mysql_username = 'Username MySQL wajib diisi.';
        }
        const mysqlPort = parseMysqlPort(form.data.mysql_port);
        if (mysqlPort === null) {
            nextErrors.mysql_port = filled(form.data.mysql_port)
                ? 'Port MySQL harus berupa angka 1–65535.'
                : 'Port MySQL wajib diisi.';
        }
        if (Object.keys(nextErrors).length > 0 || mysqlPort === null) {
            setClientErrors(nextErrors);
            return;
        }

        setTesting(true);
        setTestError('');
        try {
            const response = await fetch('/setup/test-mysql', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    Accept: 'application/json',
                    'X-XSRF-TOKEN': readXsrfToken(),
                },
                credentials: 'same-origin',
                body: JSON.stringify({
                    mysql_host: form.data.mysql_host,
                    mysql_port: mysqlPort,
                    mysql_database: form.data.mysql_database,
                    mysql_username: form.data.mysql_username,
                    mysql_password: form.data.mysql_password,
                }),
            });
            const payload: unknown = await response.json().catch(() => null);
            if (!response.ok || !payload || typeof payload !== 'object' || (payload as { ok?: boolean }).ok !== true) {
                setMysqlSummary(null);
                setTestError(firstJsonError(payload) || 'Koneksi MySQL gagal.');
                return;
            }

            const summary = (payload as { summary?: Partial<MySQLSummary> }).summary ?? {};
            const nextSummary: MySQLSummary = {
                users_count: Number(summary.users_count ?? 0),
                documents_count: Number(summary.documents_count ?? 0),
                detected_institution_name: String(summary.detected_institution_name ?? ''),
            };
            setMysqlSummary(nextSummary);
            if (nextSummary.detected_institution_name !== '' && !filled(form.data.institution_name)) {
                form.setData('institution_name', nextSummary.detected_institution_name);
            }
            if (nextSummary.users_count === 0) {
                form.setData('create_admin', true);
            }
        } catch {
            setMysqlSummary(null);
            setTestError('Koneksi MySQL gagal.');
        } finally {
            setTesting(false);
        }
    }

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        if (step < 4) {
            goNext();
            return;
        }
        if (!validateStep(4)) {
            return;
        }
        form.transform((data) => ({
            ...data,
            mysql_port: parseMysqlPort(data.mysql_port) ?? data.mysql_port,
            create_admin: data.create_admin || forceAdmin,
        }));
        form.post('/setup');
    }

    return (
        <>
            <Head title="Instalasi awal" />
            <div className="flex min-h-svh items-center justify-center bg-background px-6 py-10">
                <div className="flex w-full max-w-2xl flex-col gap-6">
                    <div className="flex flex-col items-center gap-3 text-center">
                        <SetupMark name={siteName} logo={props.site?.logo} />
                        <div className="flex flex-col gap-0.5">
                            <h1 className="font-heading text-xl font-semibold tracking-tight">Instalasi awal JDIH</h1>
                            <p className="text-sm text-muted-foreground">
                                Siapkan portal baru atau migrasikan data dari ILDIS lama.
                            </p>
                        </div>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>{steps[step - 1]}</CardTitle>
                            <CardDescription>
                                Langkah {step} dari {steps.length}
                            </CardDescription>
                            <ol className="mt-3 grid gap-2 sm:grid-cols-2">
                                {steps.map((label, index) => {
                                    const number = index + 1;
                                    const current = number === step;
                                    return (
                                        <li
                                            key={label}
                                            aria-current={current ? 'step' : undefined}
                                            className={
                                                current
                                                    ? 'text-xs font-medium text-foreground'
                                                    : 'text-xs text-muted-foreground'
                                            }
                                        >
                                            {label}
                                        </li>
                                    );
                                })}
                            </ol>
                        </CardHeader>
                        <CardContent>
                            <form onSubmit={handleSubmit} className="flex flex-col gap-5">
                                {Object.keys(form.errors).length > 0 ? (
                                    <Alert variant="destructive">
                                        <AlertTitle>Periksa kembali isian formulir</AlertTitle>
                                        <AlertDescription>
                                            Beberapa kolom belum valid. Perbaiki isian pada langkah yang ditandai.
                                        </AlertDescription>
                                    </Alert>
                                ) : null}

                                {step === 1 ? (
                                    <FieldSet>
                                        <FieldLegend>Mode instalasi</FieldLegend>
                                        <RadioGroup
                                            name="install_mode"
                                            value={mode}
                                            onValueChange={(value) => {
                                                if (value === 'fresh' || value === 'migration') {
                                                    change('install_mode', value);
                                                    clearMysqlTest();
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
                                        {fieldError('install_mode') ? (
                                            <FieldError>{fieldError('install_mode')}</FieldError>
                                        ) : null}
                                    </FieldSet>
                                ) : null}

                                {step === 2 && mode === 'fresh' ? (
                                    <FieldGroup>
                                        <Field data-invalid={fieldError('name') ? true : undefined}>
                                            <FieldLabel htmlFor="name">Nama lengkap</FieldLabel>
                                            <Input
                                                id="name"
                                                name="name"
                                                autoComplete="name"
                                                value={form.data.name}
                                                onChange={(e) => change('name', e.target.value)}
                                                aria-invalid={fieldError('name') ? true : undefined}
                                            />
                                            {fieldError('name') ? <FieldError>{fieldError('name')}</FieldError> : null}
                                        </Field>
                                        <Field data-invalid={fieldError('username') ? true : undefined}>
                                            <FieldLabel htmlFor="username">Username</FieldLabel>
                                            <Input
                                                id="username"
                                                name="username"
                                                autoComplete="username"
                                                value={form.data.username}
                                                onChange={(e) => change('username', e.target.value)}
                                                aria-invalid={fieldError('username') ? true : undefined}
                                            />
                                            {fieldError('username') ? (
                                                <FieldError>{fieldError('username')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('email') ? true : undefined}>
                                            <FieldLabel htmlFor="email">Email</FieldLabel>
                                            <Input
                                                id="email"
                                                name="email"
                                                type="email"
                                                autoComplete="email"
                                                value={form.data.email}
                                                onChange={(e) => change('email', e.target.value)}
                                                aria-invalid={fieldError('email') ? true : undefined}
                                            />
                                            {fieldError('email') ? (
                                                <FieldError>{fieldError('email')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('password') ? true : undefined}>
                                            <FieldLabel htmlFor="password">Kata sandi</FieldLabel>
                                            <Input
                                                id="password"
                                                name="password"
                                                type="password"
                                                autoComplete="new-password"
                                                value={form.data.password}
                                                onChange={(e) => change('password', e.target.value)}
                                                aria-invalid={fieldError('password') ? true : undefined}
                                            />
                                            {fieldError('password') ? (
                                                <FieldError>{fieldError('password')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('password_confirmation') ? true : undefined}>
                                            <FieldLabel htmlFor="password_confirmation">
                                                Konfirmasi kata sandi
                                            </FieldLabel>
                                            <Input
                                                id="password_confirmation"
                                                name="password_confirmation"
                                                type="password"
                                                autoComplete="new-password"
                                                value={form.data.password_confirmation}
                                                onChange={(e) => change('password_confirmation', e.target.value)}
                                                aria-invalid={fieldError('password_confirmation') ? true : undefined}
                                            />
                                            {fieldError('password_confirmation') ? (
                                                <FieldError>{fieldError('password_confirmation')}</FieldError>
                                            ) : null}
                                        </Field>
                                    </FieldGroup>
                                ) : null}

                                {step === 2 && mode === 'migration' ? (
                                    <FieldGroup>
                                        <Field data-invalid={fieldError('mysql_host') ? true : undefined}>
                                            <FieldLabel htmlFor="mysql_host">Host MySQL</FieldLabel>
                                            <Input
                                                id="mysql_host"
                                                name="mysql_host"
                                                placeholder="127.0.0.1"
                                                value={form.data.mysql_host}
                                                onChange={(e) => change('mysql_host', e.target.value)}
                                                aria-invalid={fieldError('mysql_host') ? true : undefined}
                                            />
                                            {fieldError('mysql_host') ? (
                                                <FieldError>{fieldError('mysql_host')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('mysql_port') ? true : undefined}>
                                            <FieldLabel htmlFor="mysql_port">Port MySQL</FieldLabel>
                                            <Input
                                                id="mysql_port"
                                                name="mysql_port"
                                                inputMode="numeric"
                                                value={form.data.mysql_port}
                                                onChange={(e) => change('mysql_port', e.target.value)}
                                                aria-invalid={fieldError('mysql_port') ? true : undefined}
                                            />
                                            {fieldError('mysql_port') ? (
                                                <FieldError>{fieldError('mysql_port')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('mysql_database') ? true : undefined}>
                                            <FieldLabel htmlFor="mysql_database">Database MySQL</FieldLabel>
                                            <Input
                                                id="mysql_database"
                                                name="mysql_database"
                                                value={form.data.mysql_database}
                                                onChange={(e) => change('mysql_database', e.target.value)}
                                                aria-invalid={fieldError('mysql_database') ? true : undefined}
                                            />
                                            {fieldError('mysql_database') ? (
                                                <FieldError>{fieldError('mysql_database')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('mysql_username') ? true : undefined}>
                                            <FieldLabel htmlFor="mysql_username">Username MySQL</FieldLabel>
                                            <Input
                                                id="mysql_username"
                                                name="mysql_username"
                                                autoComplete="off"
                                                value={form.data.mysql_username}
                                                onChange={(e) => change('mysql_username', e.target.value)}
                                                aria-invalid={fieldError('mysql_username') ? true : undefined}
                                            />
                                            {fieldError('mysql_username') ? (
                                                <FieldError>{fieldError('mysql_username')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('mysql_password') ? true : undefined}>
                                            <FieldLabel htmlFor="mysql_password">Kata sandi MySQL</FieldLabel>
                                            <Input
                                                id="mysql_password"
                                                name="mysql_password"
                                                type="password"
                                                autoComplete="new-password"
                                                value={form.data.mysql_password}
                                                onChange={(e) => change('mysql_password', e.target.value)}
                                                aria-invalid={fieldError('mysql_password') ? true : undefined}
                                            />
                                            <FieldDescription>
                                                Opsional jika akun MySQL tidak memakai kata sandi.
                                            </FieldDescription>
                                            {fieldError('mysql_password') ? (
                                                <FieldError>{fieldError('mysql_password')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('legacy_files_path') ? true : undefined}>
                                            <FieldLabel htmlFor="legacy_files_path">Path berkas legacy</FieldLabel>
                                            <Input
                                                id="legacy_files_path"
                                                name="legacy_files_path"
                                                value={form.data.legacy_files_path}
                                                onChange={(e) => change('legacy_files_path', e.target.value)}
                                                aria-invalid={fieldError('legacy_files_path') ? true : undefined}
                                            />
                                            <FieldDescription>
                                                Opsional. Path root repositori Yii 2 untuk menyalin dokumen dan gambar.
                                            </FieldDescription>
                                            {fieldError('legacy_files_path') ? (
                                                <FieldError>{fieldError('legacy_files_path')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <div className="flex flex-col gap-3">
                                            <Button
                                                type="button"
                                                variant="outline"
                                                onClick={() => void testMysql()}
                                                disabled={testing}
                                            >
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
                                                        Ditemukan {mysqlSummary.users_count} pengguna dan{' '}
                                                        {mysqlSummary.documents_count} dokumen.
                                                        {mysqlSummary.detected_institution_name
                                                            ? ` Nama instansi terdeteksi: ${mysqlSummary.detected_institution_name}.`
                                                            : ''}
                                                    </AlertDescription>
                                                </Alert>
                                            ) : null}
                                        </div>
                                    </FieldGroup>
                                ) : null}

                                {step === 3 ? (
                                    <FieldGroup>
                                        <Field data-invalid={fieldError('member_type') ? true : undefined}>
                                            <FieldLabel htmlFor="member_type">Tipe anggota JDIH</FieldLabel>
                                            <Select
                                                items={memberTypeItems}
                                                value={form.data.member_type}
                                                onValueChange={(value) => change('member_type', value ?? '')}
                                            >
                                                <SelectTrigger
                                                    id="member_type"
                                                    className="w-full"
                                                    aria-invalid={fieldError('member_type') ? true : undefined}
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
                                            {fieldError('member_type') ? (
                                                <FieldError>{fieldError('member_type')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('institution_name') ? true : undefined}>
                                            <FieldLabel htmlFor="institution_name">Nama instansi</FieldLabel>
                                            <Input
                                                id="institution_name"
                                                name="institution_name"
                                                placeholder={selectedType?.example_placeholder ?? 'Nama instansi'}
                                                value={form.data.institution_name}
                                                onChange={(e) => change('institution_name', e.target.value)}
                                                aria-invalid={fieldError('institution_name') ? true : undefined}
                                            />
                                            {selectedType ? (
                                                <FieldDescription>{selectedType.example_placeholder}</FieldDescription>
                                            ) : null}
                                            {fieldError('institution_name') ? (
                                                <FieldError>{fieldError('institution_name')}</FieldError>
                                            ) : null}
                                        </Field>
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
                                ) : null}

                                {step === 4 && mode === 'fresh' ? (
                                    <FieldGroup>
                                        <Field data-invalid={fieldError('address') ? true : undefined}>
                                            <FieldLabel htmlFor="address">Alamat</FieldLabel>
                                            <Textarea
                                                id="address"
                                                name="address"
                                                rows={3}
                                                value={form.data.address}
                                                onChange={(e) => change('address', e.target.value)}
                                                aria-invalid={fieldError('address') ? true : undefined}
                                            />
                                            {fieldError('address') ? (
                                                <FieldError>{fieldError('address')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('phone') ? true : undefined}>
                                            <FieldLabel htmlFor="phone">Telepon</FieldLabel>
                                            <Input
                                                id="phone"
                                                name="phone"
                                                value={form.data.phone}
                                                onChange={(e) => change('phone', e.target.value)}
                                                aria-invalid={fieldError('phone') ? true : undefined}
                                            />
                                            {fieldError('phone') ? (
                                                <FieldError>{fieldError('phone')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('institution_email') ? true : undefined}>
                                            <FieldLabel htmlFor="institution_email">Email instansi</FieldLabel>
                                            <Input
                                                id="institution_email"
                                                name="institution_email"
                                                type="email"
                                                value={form.data.institution_email}
                                                onChange={(e) => change('institution_email', e.target.value)}
                                                aria-invalid={fieldError('institution_email') ? true : undefined}
                                            />
                                            {fieldError('institution_email') ? (
                                                <FieldError>{fieldError('institution_email')}</FieldError>
                                            ) : null}
                                        </Field>
                                        <Field data-invalid={fieldError('website') ? true : undefined}>
                                            <FieldLabel htmlFor="website">Situs web</FieldLabel>
                                            <Input
                                                id="website"
                                                name="website"
                                                inputMode="url"
                                                placeholder="https://"
                                                value={form.data.website}
                                                onChange={(e) => change('website', e.target.value)}
                                                aria-invalid={fieldError('website') ? true : undefined}
                                            />
                                            {fieldError('website') ? (
                                                <FieldError>{fieldError('website')}</FieldError>
                                            ) : null}
                                        </Field>
                                    </FieldGroup>
                                ) : null}

                                {step === 4 && mode === 'migration' ? (
                                    <FieldGroup>
                                        <Alert>
                                            <AlertTitle>Ringkasan migrasi</AlertTitle>
                                            <AlertDescription>
                                                <ul className="flex flex-col gap-1">
                                                    <li>
                                                        MySQL: {form.data.mysql_host}:{form.data.mysql_port} /{' '}
                                                        {form.data.mysql_database}
                                                    </li>
                                                    <li>
                                                        Path berkas:{' '}
                                                        {filled(form.data.legacy_files_path)
                                                            ? form.data.legacy_files_path
                                                            : 'tidak diisi'}
                                                    </li>
                                                    <li>
                                                        Tipe anggota: {selectedType?.label ?? form.data.member_type}
                                                    </li>
                                                    <li>Nama instansi: {form.data.institution_name}</li>
                                                    {mysqlSummary ? (
                                                        <li>
                                                            Sumber: {mysqlSummary.users_count} pengguna,{' '}
                                                            {mysqlSummary.documents_count} dokumen
                                                        </li>
                                                    ) : null}
                                                </ul>
                                            </AlertDescription>
                                        </Alert>
                                        <Field orientation="horizontal">
                                            <Checkbox
                                                id="create_admin"
                                                checked={form.data.create_admin || forceAdmin}
                                                disabled={forceAdmin}
                                                onCheckedChange={(checked) => change('create_admin', checked === true)}
                                            />
                                            <FieldLabel htmlFor="create_admin" className="font-normal">
                                                Buat akun superadmin baru
                                            </FieldLabel>
                                        </Field>
                                        {forceAdmin ? (
                                            <FieldDescription>
                                                Database lama tidak memiliki pengguna, jadi akun superadmin wajib
                                                dibuat.
                                            </FieldDescription>
                                        ) : (
                                            <FieldDescription>
                                                Jika tidak dicentang, masuk setelah migrasi dengan akun yang sudah ada.
                                            </FieldDescription>
                                        )}
                                        {form.data.create_admin || forceAdmin ? (
                                            <>
                                                <Field data-invalid={fieldError('name') ? true : undefined}>
                                                    <FieldLabel htmlFor="name">Nama lengkap</FieldLabel>
                                                    <Input
                                                        id="name"
                                                        name="name"
                                                        autoComplete="name"
                                                        value={form.data.name}
                                                        onChange={(e) => change('name', e.target.value)}
                                                        aria-invalid={fieldError('name') ? true : undefined}
                                                    />
                                                    {fieldError('name') ? (
                                                        <FieldError>{fieldError('name')}</FieldError>
                                                    ) : null}
                                                </Field>
                                                <Field data-invalid={fieldError('username') ? true : undefined}>
                                                    <FieldLabel htmlFor="username">Username</FieldLabel>
                                                    <Input
                                                        id="username"
                                                        name="username"
                                                        autoComplete="username"
                                                        value={form.data.username}
                                                        onChange={(e) => change('username', e.target.value)}
                                                        aria-invalid={fieldError('username') ? true : undefined}
                                                    />
                                                    {fieldError('username') ? (
                                                        <FieldError>{fieldError('username')}</FieldError>
                                                    ) : null}
                                                </Field>
                                                <Field data-invalid={fieldError('email') ? true : undefined}>
                                                    <FieldLabel htmlFor="email">Email</FieldLabel>
                                                    <Input
                                                        id="email"
                                                        name="email"
                                                        type="email"
                                                        autoComplete="email"
                                                        value={form.data.email}
                                                        onChange={(e) => change('email', e.target.value)}
                                                        aria-invalid={fieldError('email') ? true : undefined}
                                                    />
                                                    {fieldError('email') ? (
                                                        <FieldError>{fieldError('email')}</FieldError>
                                                    ) : null}
                                                </Field>
                                                <Field data-invalid={fieldError('password') ? true : undefined}>
                                                    <FieldLabel htmlFor="password">Kata sandi</FieldLabel>
                                                    <Input
                                                        id="password"
                                                        name="password"
                                                        type="password"
                                                        autoComplete="new-password"
                                                        value={form.data.password}
                                                        onChange={(e) => change('password', e.target.value)}
                                                        aria-invalid={fieldError('password') ? true : undefined}
                                                    />
                                                    {fieldError('password') ? (
                                                        <FieldError>{fieldError('password')}</FieldError>
                                                    ) : null}
                                                </Field>
                                                <Field
                                                    data-invalid={
                                                        fieldError('password_confirmation') ? true : undefined
                                                    }
                                                >
                                                    <FieldLabel htmlFor="password_confirmation">
                                                        Konfirmasi kata sandi
                                                    </FieldLabel>
                                                    <Input
                                                        id="password_confirmation"
                                                        name="password_confirmation"
                                                        type="password"
                                                        autoComplete="new-password"
                                                        value={form.data.password_confirmation}
                                                        onChange={(e) =>
                                                            change('password_confirmation', e.target.value)
                                                        }
                                                        aria-invalid={
                                                            fieldError('password_confirmation') ? true : undefined
                                                        }
                                                    />
                                                    {fieldError('password_confirmation') ? (
                                                        <FieldError>{fieldError('password_confirmation')}</FieldError>
                                                    ) : null}
                                                </Field>
                                            </>
                                        ) : null}
                                    </FieldGroup>
                                ) : null}

                                <div className="flex flex-wrap gap-2">
                                    {step > 1 ? (
                                        <Button
                                            type="button"
                                            variant="outline"
                                            onClick={goBack}
                                            disabled={form.processing}
                                        >
                                            Kembali
                                        </Button>
                                    ) : null}
                                    {step < 4 ? (
                                        <Button type="submit">Lanjut</Button>
                                    ) : (
                                        <Button type="submit" disabled={form.processing}>
                                            {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                            {form.processing ? 'Menyimpan...' : 'Selesaikan instalasi'}
                                        </Button>
                                    )}
                                </div>
                            </form>
                        </CardContent>
                        <CardFooter>
                            <p className="text-xs text-muted-foreground">
                                Instalasi hanya dapat dijalankan sekali, sebelum akun pengguna pertama dibuat.
                            </p>
                        </CardFooter>
                    </Card>
                </div>
            </div>
        </>
    );
}
