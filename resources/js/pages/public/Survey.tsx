import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

import PublicLayout from '@/components/PublicLayout';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel, FieldLegend, FieldSet } from '@/components/ui/field';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Spinner } from '@/components/ui/spinner';
import { Textarea } from '@/components/ui/textarea';

interface Option {
    id: number;
    label: string;
}

interface SharedProps {
    status?: unknown;
    [key: string]: unknown;
}

export default function Survey({ options = [] }: { options: Option[] }) {
    const { props } = usePage<SharedProps>();
    const status = typeof props.status === 'string' ? props.status : null;
    const form = useForm({
        satisfaction_option_id: options[0]?.id ?? 0,
        comment: '',
    });

    function handleSubmit(e: FormEvent) {
        e.preventDefault();
        form.post('/survey-kepuasan');
    }

    return (
        <PublicLayout>
            <Head title="Survei Kepuasan" />
            <div className="mx-auto flex w-full max-w-xl flex-col gap-4">
                {status ? (
                    <Alert>
                        <AlertDescription>{status}</AlertDescription>
                    </Alert>
                ) : null}
                <Card>
                    <CardHeader>
                        <h1 className="text-2xl font-semibold tracking-tight">Survei Kepuasan Layanan</h1>
                    </CardHeader>
                    <CardContent>
                        <form onSubmit={handleSubmit}>
                            <FieldGroup>
                                <FieldSet>
                                    <FieldLegend variant="label">Tingkat kepuasan</FieldLegend>
                                    <RadioGroup
                                        name="satisfaction_option_id"
                                        value={String(form.data.satisfaction_option_id)}
                                        onValueChange={(value) => form.setData('satisfaction_option_id', Number(value))}
                                    >
                                        {options.map((opt) => (
                                            <Field key={opt.id} orientation="horizontal">
                                                <RadioGroupItem value={String(opt.id)} id={`satisfaction-${opt.id}`} />
                                                <FieldLabel htmlFor={`satisfaction-${opt.id}`} className="font-normal">
                                                    {opt.label}
                                                </FieldLabel>
                                            </Field>
                                        ))}
                                    </RadioGroup>
                                    {form.errors.satisfaction_option_id ? (
                                        <FieldError>{form.errors.satisfaction_option_id}</FieldError>
                                    ) : null}
                                </FieldSet>
                                <Field data-invalid={form.errors.comment ? true : undefined}>
                                    <FieldLabel htmlFor="survey-comment">Saran tambahan</FieldLabel>
                                    <Textarea
                                        id="survey-comment"
                                        name="comment"
                                        placeholder="Saran tambahan (opsional)"
                                        rows={3}
                                        value={form.data.comment}
                                        onChange={(e) => form.setData('comment', e.target.value)}
                                        aria-invalid={form.errors.comment ? true : undefined}
                                    />
                                    {form.errors.comment ? <FieldError>{form.errors.comment}</FieldError> : null}
                                </Field>
                                <Button type="submit" disabled={form.processing}>
                                    {form.processing ? <Spinner data-icon="inline-start" /> : null}
                                    Kirim Survei
                                </Button>
                            </FieldGroup>
                        </form>
                    </CardContent>
                </Card>
            </div>
        </PublicLayout>
    );
}
