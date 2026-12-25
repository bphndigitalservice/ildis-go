import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';

interface SiteProps {
    instansi?: string;
    logo?: string;
}

interface SharedProps {
    name?: string;
    site?: SiteProps;
    [key: string]: unknown;
}

export default function Login() {
    const { props } = usePage<SharedProps>();
    const logoUrl = props.site?.logo?.trim() ?? '';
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
            <div className="flex min-h-screen items-center justify-center bg-background px-4">
                <Card className="w-full max-w-md">
                    <CardHeader>
                        <div className="flex items-center gap-2">
                            {logoUrl ? <img src={logoUrl} alt="" className="h-8 w-auto shrink-0" /> : null}
                            <h1 className="font-heading text-base leading-snug font-medium">ILDIS Admin</h1>
                        </div>
                        <CardDescription>Sign in with your staff username and password.</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <form onSubmit={handleSubmit}>
                            <FieldGroup>
                                <Field data-invalid={form.errors.username ? true : undefined}>
                                    <FieldLabel htmlFor="username">Username</FieldLabel>
                                    <Input
                                        id="username"
                                        name="username"
                                        type="text"
                                        autoComplete="username"
                                        value={form.data.username}
                                        onChange={(e) => form.setData('username', e.target.value)}
                                        required
                                        aria-invalid={form.errors.username ? true : undefined}
                                    />
                                    {form.errors.username ? <FieldError>{form.errors.username}</FieldError> : null}
                                </Field>
                                <Field data-invalid={form.errors.password ? true : undefined}>
                                    <FieldLabel htmlFor="password">Password</FieldLabel>
                                    <Input
                                        id="password"
                                        name="password"
                                        type="password"
                                        autoComplete="current-password"
                                        value={form.data.password}
                                        onChange={(e) => form.setData('password', e.target.value)}
                                        required
                                        aria-invalid={form.errors.password ? true : undefined}
                                    />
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
                                    {form.processing ? 'Signing in...' : 'Sign In'}
                                </Button>
                            </FieldGroup>
                        </form>
                    </CardContent>
                </Card>
            </div>
        </>
    );
}
