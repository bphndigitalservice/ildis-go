import { Head, useForm, usePage } from '@inertiajs/react';
import { EyeIcon, EyeOffIcon } from 'lucide-react';
import { type FormEvent, useState } from 'react';

import { BrandLogo, CustomLogo } from '@/components/BrandLogo';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@/components/ui/input-group';
import { Spinner } from '@/components/ui/spinner';
import type { SharedProps } from '@/types/inertia';

function plainText(value: string) {
    return value.replace(/<[^>]*>/g, '').trim();
}

function LoginMark({ name, logo }: { name: string; logo?: string }) {
    return (
        <div className="flex items-center gap-2.5">
            <BrandLogo alt={name} width={32} height={32} className="h-8 w-auto" />
            <CustomLogo src={logo} alt="" width={32} height={32} className="h-8 w-auto" />
        </div>
    );
}

function LoginPanel() {
    return (
        <div aria-hidden="true" className="relative hidden min-h-svh p-4 lg:block">
            <div className="relative h-full overflow-hidden rounded-3xl bg-sky-50 dark:bg-sky-950">
                <svg className="absolute inset-0 size-full" viewBox="0 0 640 900" preserveAspectRatio="xMidYMid slice">
                    <rect width="640" height="900" className="fill-sky-50 dark:fill-sky-950" />
                    <polygon points="0,0 280,0 120,340" className="fill-sky-100 dark:fill-sky-900" />
                    <polygon points="280,0 640,0 640,220 390,180" className="fill-sky-200/80 dark:fill-sky-800" />
                    <polygon points="120,340 390,180 470,420 210,510" className="fill-white/70 dark:fill-sky-900" />
                    <polygon points="0,340 120,340 210,510 0,620" className="fill-sky-200 dark:fill-sky-800" />
                    <polygon points="390,180 640,220 640,520 470,420" className="fill-sky-100 dark:fill-sky-900" />
                    <polygon points="210,510 470,420 520,700 180,760" className="fill-sky-200/70 dark:fill-sky-800" />
                    <polygon points="0,620 210,510 180,760 0,900" className="fill-sky-100 dark:fill-sky-900" />
                    <polygon points="470,420 640,520 640,900 520,700" className="fill-white/60 dark:fill-sky-950" />
                    <polygon points="180,760 520,700 640,900 0,900" className="fill-sky-200 dark:fill-sky-800" />
                    <polygon points="80,40 250,90 160,250" className="fill-white/50 dark:fill-sky-800/60" />
                    <polygon points="430,60 600,40 560,200" className="fill-sky-50 dark:fill-sky-900" />
                    <polygon points="300,560 430,500 400,680" className="fill-white/40 dark:fill-sky-900/70" />
                </svg>
            </div>
        </div>
    );
}

export default function Login() {
    const { props } = usePage<SharedProps>();
    const siteName = plainText(props.site?.instansi ?? '') || 'ILDIS Admin';
    const [passwordVisible, setPasswordVisible] = useState(false);
    const form = useForm({
        username: '',
        password: '',
        remember: false,
    });

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.post('/login');
    }

    return (
        <>
            <Head title="Sign In" />
            <div className="grid min-h-svh bg-background lg:grid-cols-2">
                <div className="flex items-center justify-center px-6 py-10">
                    <div className="flex w-full max-w-sm flex-col gap-6">
                        <div className="flex flex-col items-center gap-3 text-center">
                            <LoginMark name={siteName} logo={props.site?.logo} />
                            <div className="flex flex-col gap-0.5">
                                <h1 className="font-heading text-xl font-semibold tracking-tight">
                                    Sign in to {siteName}
                                </h1>
                                <p className="text-sm text-muted-foreground">Welcome back.</p>
                            </div>
                        </div>
                        {typeof props.status === 'string' && props.status !== '' ? (
                            <p className="text-center text-sm text-muted-foreground">{props.status}</p>
                        ) : null}
                        <form onSubmit={handleSubmit}>
                            <FieldGroup>
                                <Field data-invalid={form.errors.username ? true : undefined}>
                                    <FieldLabel htmlFor="username">Username</FieldLabel>
                                    <Input
                                        id="username"
                                        name="username"
                                        type="text"
                                        autoComplete="username"
                                        placeholder="Enter your username"
                                        value={form.data.username}
                                        onChange={(e) => form.setData('username', e.target.value)}
                                        required
                                        aria-invalid={form.errors.username ? true : undefined}
                                    />
                                    {form.errors.username ? <FieldError>{form.errors.username}</FieldError> : null}
                                </Field>
                                <Field data-invalid={form.errors.password ? true : undefined}>
                                    <FieldLabel htmlFor="password">Password</FieldLabel>
                                    <InputGroup>
                                        <InputGroupInput
                                            id="password"
                                            name="password"
                                            autoComplete="current-password"
                                            placeholder="Enter your password"
                                            type={passwordVisible ? 'text' : 'password'}
                                            value={form.data.password}
                                            onChange={(e) => form.setData('password', e.target.value)}
                                            required
                                            aria-invalid={form.errors.password ? true : undefined}
                                        />
                                        <InputGroupAddon align="inline-end">
                                            <InputGroupButton
                                                size="icon-sm"
                                                aria-label={passwordVisible ? 'Hide password' : 'Show password'}
                                                aria-pressed={passwordVisible}
                                                onClick={() => setPasswordVisible((visible) => !visible)}
                                            >
                                                {passwordVisible ? (
                                                    <EyeOffIcon aria-hidden="true" />
                                                ) : (
                                                    <EyeIcon aria-hidden="true" />
                                                )}
                                            </InputGroupButton>
                                        </InputGroupAddon>
                                    </InputGroup>
                                    {form.errors.password ? <FieldError>{form.errors.password}</FieldError> : null}
                                </Field>
                                <Field orientation="horizontal">
                                    <Checkbox
                                        id="remember"
                                        checked={form.data.remember}
                                        onCheckedChange={(checked) => form.setData('remember', checked === true)}
                                    />
                                    <FieldLabel htmlFor="remember" className="font-normal">
                                        Remember me
                                    </FieldLabel>
                                </Field>
                                <Button type="submit" className="w-full" disabled={form.processing}>
                                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                    {form.processing ? 'Signing in...' : 'Sign in'}
                                </Button>
                            </FieldGroup>
                        </form>
                    </div>
                </div>
                <LoginPanel />
            </div>
        </>
    );
}
