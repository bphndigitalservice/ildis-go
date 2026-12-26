import { Head, useForm, usePage } from '@inertiajs/react';
import { type FormEvent, useEffect, useState } from 'react';

import { BrandLogo, CustomLogo } from '@/components/BrandLogo';
import {
    earliestErrorStep,
    filled,
    freshSteps,
    initialSetupForm,
    migrationSteps,
    mysqlConnectionFields,
    parseMysqlPort,
    parseTestMysqlResponse,
    plainText,
    readXsrfToken,
    validateMysqlFields,
    validateWizardStep,
    type MemberTypeOption,
    type MySQLSummary,
    type SetupFormData,
    type SetupFormErrors,
} from '@/components/setup/wizard-model';
import { AdminAccountFields } from '@/components/setup/WizardFields';
import {
    ContactStep,
    InstitutionStep,
    MigrationReviewStep,
    ModeStep,
    MySQLSourceStep,
} from '@/components/setup/WizardSteps';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { FieldGroup } from '@/components/ui/field';
import { Spinner } from '@/components/ui/spinner';
import type { SharedProps } from '@/types/inertia';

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
    const form = useForm<SetupFormData>(initialSetupForm);
    const [step, setStep] = useState(1);
    const [clientErrors, setClientErrors] = useState<SetupFormErrors>({});
    const [testing, setTesting] = useState(false);
    const [testError, setTestError] = useState('');
    const [mysqlSummary, setMysqlSummary] = useState<MySQLSummary | null>(null);

    const mode = form.data.install_mode;
    const steps = mode === 'migration' ? migrationSteps : freshSteps;
    const selectedType = member_types.find((option) => option.key === form.data.member_type);
    const forceAdmin = mode === 'migration' && mysqlSummary !== null && mysqlSummary.users_count === 0;
    const errors: SetupFormErrors = { ...clientErrors, ...form.errors };

    useEffect(() => {
        const next = earliestErrorStep(form.data.install_mode, form.errors);
        if (next !== null) {
            setStep(next);
        }
    }, [form.data.install_mode, form.errors]);

    function clearMysqlTest() {
        setMysqlSummary(null);
        setTestError('');
    }

    function change<K extends keyof SetupFormData>(key: K, value: SetupFormData[K]) {
        form.setData((current) => ({ ...current, [key]: value }));
        form.clearErrors(key);
        setClientErrors((current) => {
            if (!current[key]) {
                return current;
            }
            const next = { ...current };
            delete next[key];
            return next;
        });
        if (mysqlConnectionFields.has(key)) {
            clearMysqlTest();
        }
    }

    function validateStep(current: number) {
        const nextErrors = validateWizardStep(current, form.data, mysqlSummary, forceAdmin);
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
        const { errors: nextErrors, port } = validateMysqlFields(form.data);
        if (Object.keys(nextErrors).length > 0 || port === null) {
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
                    mysql_port: port,
                    mysql_database: form.data.mysql_database,
                    mysql_username: form.data.mysql_username,
                    mysql_password: form.data.mysql_password,
                }),
            });
            const payload: unknown = await response.json().catch(() => null);
            const result = parseTestMysqlResponse(response.ok, payload);
            if (!result.ok) {
                setMysqlSummary(null);
                setTestError(result.error);
                return;
            }

            setMysqlSummary(result.summary);
            form.setData((current) => ({
                ...current,
                institution_name:
                    result.summary.detected_institution_name !== '' && !filled(current.institution_name)
                        ? result.summary.detected_institution_name
                        : current.institution_name,
                create_admin: result.summary.users_count === 0 ? true : current.create_admin,
            }));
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
                                    const current = index + 1 === step;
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
                                    <ModeStep
                                        mode={mode}
                                        error={errors.install_mode}
                                        onSelectMode={(value) => {
                                            change('install_mode', value);
                                            clearMysqlTest();
                                        }}
                                    />
                                ) : null}

                                {step === 2 && mode === 'fresh' ? (
                                    <FieldGroup>
                                        <AdminAccountFields data={form.data} errors={errors} onChange={change} />
                                    </FieldGroup>
                                ) : null}

                                {step === 2 && mode === 'migration' ? (
                                    <MySQLSourceStep
                                        data={form.data}
                                        errors={errors}
                                        testing={testing}
                                        testError={testError}
                                        mysqlSummary={mysqlSummary}
                                        onChange={change}
                                        onTestMysql={() => void testMysql()}
                                    />
                                ) : null}

                                {step === 3 ? (
                                    <InstitutionStep
                                        data={form.data}
                                        errors={errors}
                                        memberTypes={member_types}
                                        selectedType={selectedType}
                                        onChange={change}
                                    />
                                ) : null}

                                {step === 4 && mode === 'fresh' ? (
                                    <ContactStep data={form.data} errors={errors} onChange={change} />
                                ) : null}

                                {step === 4 && mode === 'migration' ? (
                                    <MigrationReviewStep
                                        data={form.data}
                                        errors={errors}
                                        selectedType={selectedType}
                                        mysqlSummary={mysqlSummary}
                                        forceAdmin={forceAdmin}
                                        onChange={change}
                                    />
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
