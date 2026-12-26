import type { ComponentProps } from 'react';

import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

import type { SetupFormData, SetupFormErrors, WizardFieldChange } from './wizard-model';

type StringFieldKey = {
    [K in keyof SetupFormData]: SetupFormData[K] extends string ? K : never;
}[keyof SetupFormData];

export function WizardTextField({
    name,
    label,
    value,
    error,
    description,
    onChange,
    ...inputProps
}: {
    name: StringFieldKey;
    label: string;
    value: string;
    error?: string;
    description?: string;
    onChange: WizardFieldChange;
} & Omit<ComponentProps<typeof Input>, 'id' | 'name' | 'value' | 'onChange' | 'aria-invalid'>) {
    return (
        <Field data-invalid={error ? true : undefined}>
            <FieldLabel htmlFor={name}>{label}</FieldLabel>
            <Input
                {...inputProps}
                id={name}
                name={name}
                value={value}
                onChange={(e) => onChange(name, e.target.value)}
                aria-invalid={error ? true : undefined}
            />
            {description ? <FieldDescription>{description}</FieldDescription> : null}
            {error ? <FieldError>{error}</FieldError> : null}
        </Field>
    );
}

export function AdminAccountFields({
    data,
    errors,
    onChange,
}: {
    data: SetupFormData;
    errors: SetupFormErrors;
    onChange: WizardFieldChange;
}) {
    return (
        <>
            <WizardTextField
                name="name"
                label="Nama lengkap"
                autoComplete="name"
                value={data.name}
                error={errors.name}
                onChange={onChange}
            />
            <WizardTextField
                name="username"
                label="Username"
                autoComplete="username"
                value={data.username}
                error={errors.username}
                onChange={onChange}
            />
            <WizardTextField
                name="email"
                label="Email"
                type="email"
                autoComplete="email"
                value={data.email}
                error={errors.email}
                onChange={onChange}
            />
            <WizardTextField
                name="password"
                label="Kata sandi"
                type="password"
                autoComplete="new-password"
                value={data.password}
                error={errors.password}
                onChange={onChange}
            />
            <WizardTextField
                name="password_confirmation"
                label="Konfirmasi kata sandi"
                type="password"
                autoComplete="new-password"
                value={data.password_confirmation}
                error={errors.password_confirmation}
                onChange={onChange}
            />
        </>
    );
}
