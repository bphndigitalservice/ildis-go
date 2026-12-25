import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

import PublicLayout from '@/components/PublicLayout';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Textarea } from '@/components/ui/textarea';

interface SharedProps {
    status?: unknown;
    [key: string]: unknown;
}

export default function Feedback() {
    const { props } = usePage<SharedProps>();
    const status = typeof props.status === 'string' ? props.status : null;
    const form = useForm({
        sender_name: '',
        sender_email: '',
        institution: '',
        comment: '',
    });

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.post('/masukan-masyarakat');
    }

    return (
        <PublicLayout>
            <Head title="Masukan Masyarakat" />
            <div className="mx-auto flex w-full max-w-xl flex-col gap-4">
                {status ? (
                    <Alert>
                        <AlertDescription>{status}</AlertDescription>
                    </Alert>
                ) : null}
                <Card>
                    <CardHeader>
                        <h1 className="text-2xl font-semibold tracking-tight">Masukan Masyarakat</h1>
                    </CardHeader>
                    <CardContent>
                        <form onSubmit={handleSubmit}>
                            <FieldGroup>
                                <Field data-invalid={form.errors.sender_name ? true : undefined}>
                                    <FieldLabel htmlFor="sender_name">Nama Pengirim</FieldLabel>
                                    <Input
                                        id="sender_name"
                                        name="sender_name"
                                        placeholder="Nama Pengirim"
                                        value={form.data.sender_name}
                                        onChange={(e) => form.setData('sender_name', e.target.value)}
                                        required
                                        aria-invalid={form.errors.sender_name ? true : undefined}
                                    />
                                    {form.errors.sender_name ? (
                                        <FieldError>{form.errors.sender_name}</FieldError>
                                    ) : null}
                                </Field>
                                <Field data-invalid={form.errors.sender_email ? true : undefined}>
                                    <FieldLabel htmlFor="sender_email">Email</FieldLabel>
                                    <Input
                                        id="sender_email"
                                        name="sender_email"
                                        type="email"
                                        placeholder="Email"
                                        value={form.data.sender_email}
                                        onChange={(e) => form.setData('sender_email', e.target.value)}
                                        aria-invalid={form.errors.sender_email ? true : undefined}
                                    />
                                    {form.errors.sender_email ? (
                                        <FieldError>{form.errors.sender_email}</FieldError>
                                    ) : null}
                                </Field>
                                <Field data-invalid={form.errors.comment ? true : undefined}>
                                    <FieldLabel htmlFor="comment">Masukan atau komentar</FieldLabel>
                                    <Textarea
                                        id="comment"
                                        name="comment"
                                        placeholder="Masukan atau komentar..."
                                        rows={4}
                                        value={form.data.comment}
                                        onChange={(e) => form.setData('comment', e.target.value)}
                                        required
                                        aria-invalid={form.errors.comment ? true : undefined}
                                    />
                                    {form.errors.comment ? <FieldError>{form.errors.comment}</FieldError> : null}
                                </Field>
                                <Button type="submit" disabled={form.processing}>
                                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                    Kirim Masukan
                                </Button>
                            </FieldGroup>
                        </form>
                    </CardContent>
                </Card>
            </div>
        </PublicLayout>
    );
}
