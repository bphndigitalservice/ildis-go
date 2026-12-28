import { Badge } from '@/components/ui/badge';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

export interface DocumentTypeNode {
    id: number;
    code: string;
    parent_id?: number | null;
    parent_name: string;
    name: string;
    abbreviation: string;
    status?: string | null;
    depth: number;
    path?: string[] | null;
    children_count: number;
    descendants_count: number;
    documents_count: number;
}

export interface DocumentTypeSummary {
    total: number;
    root_count: number;
    sub_count: number;
    published: number;
    unpublished: number;
}

export interface ParentOption {
    id: number;
    parent_id?: number | null;
    code: string;
    name: string;
    depth?: number;
    path?: string;
}

export interface DocumentTypeFormValues {
    code: string;
    parent_id: number;
    name: string;
    abbreviation: string;
    status: string;
    return_to: string;
}

export type DocumentTypeFieldKey = 'code' | 'parent_id' | 'name' | 'abbreviation' | 'status';

export const DOCUMENT_TYPE_STATUS_OPTIONS = [
    { label: 'Publik (tampil di katalog)', value: 'Publish' },
    { label: 'Tidak Publik (disembunyikan)', value: 'Tidak Publish' },
] as const;

export function DocumentTypeStatusBadge({ status }: { status?: string | null }) {
    if (status === 'master') {
        return <Badge variant="secondary">Master</Badge>;
    }
    if (status === 'Publish') {
        return <Badge variant="default">Publik</Badge>;
    }
    if (status === 'Tidak Publish') {
        return <Badge variant="outline">Tidak Publik</Badge>;
    }
    return <span className="text-muted-foreground">—</span>;
}

export function computeExcludedParentIds(nodes: DocumentTypeNode[], selfId: number | null): Set<number> {
    const excluded = new Set<number>();
    if (!selfId) return excluded;

    const childrenByParent = new Map<number, number[]>();
    for (const node of nodes) {
        if (node.parent_id) {
            const list = childrenByParent.get(node.parent_id) ?? [];
            list.push(node.id);
            childrenByParent.set(node.parent_id, list);
        }
    }

    const queue = [selfId];
    while (queue.length > 0) {
        const current = queue.shift()!;
        if (excluded.has(current)) continue;
        excluded.add(current);
        for (const childId of childrenByParent.get(current) ?? []) {
            queue.push(childId);
        }
    }
    return excluded;
}

export function formatParentOptionLabel(option: ParentOption): string {
    const depth = option.depth ?? 0;
    if (depth <= 0) {
        return option.name;
    }
    return `${'— '.repeat(Math.min(depth, 4))}${option.name}`;
}

export function DocumentTypeFormFields({
    idPrefix,
    data,
    errors,
    parents,
    onChange,
}: {
    idPrefix: string;
    data: DocumentTypeFormValues;
    errors: Partial<Record<keyof DocumentTypeFormValues, string>>;
    parents: ParentOption[];
    onChange: (patch: Partial<DocumentTypeFormValues>) => void;
}) {
    const parentItems = [
        { label: 'Tidak ada (kategori utama)', value: '0' },
        ...parents.map((parent) => ({
            label: formatParentOptionLabel(parent),
            value: String(parent.id),
        })),
    ];

    const statusItems = DOCUMENT_TYPE_STATUS_OPTIONS.map((item) => ({
        label: item.label,
        value: item.value,
    }));

    return (
        <FieldGroup>
            <Field data-invalid={errors.parent_id ? true : undefined}>
                <FieldLabel htmlFor={`${idPrefix}-parent_id`}>Induk Kategori</FieldLabel>
                <Select
                    items={parentItems}
                    value={String(data.parent_id ?? 0)}
                    onValueChange={(value) => onChange({ parent_id: Number(value ?? 0) })}
                >
                    <SelectTrigger id={`${idPrefix}-parent_id`} className="w-full">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectGroup>
                            {parentItems.map((item) => (
                                <SelectItem key={item.value} value={item.value}>
                                    {item.label}
                                </SelectItem>
                            ))}
                        </SelectGroup>
                    </SelectContent>
                </Select>
                <FieldDescription>
                    Biarkan kosong untuk kategori utama, atau pilih induk untuk menjadikannya sub-tipe.
                </FieldDescription>
                {errors.parent_id ? <FieldError>{errors.parent_id}</FieldError> : null}
            </Field>

            <Field data-invalid={errors.name ? true : undefined}>
                <FieldLabel htmlFor={`${idPrefix}-name`}>
                    Nama Tipe Dokumen <span className="text-destructive">*</span>
                </FieldLabel>
                <Input
                    id={`${idPrefix}-name`}
                    type="text"
                    required
                    placeholder="Contoh: Undang-Undang"
                    value={data.name}
                    onChange={(e) => onChange({ name: e.target.value })}
                    aria-invalid={errors.name ? true : undefined}
                />
                {errors.name ? <FieldError>{errors.name}</FieldError> : null}
            </Field>

            <div className="grid gap-4 sm:grid-cols-2">
                <Field data-invalid={errors.code ? true : undefined}>
                    <FieldLabel htmlFor={`${idPrefix}-code`}>
                        Kode <span className="text-destructive">*</span>
                    </FieldLabel>
                    <Input
                        id={`${idPrefix}-code`}
                        type="text"
                        required
                        placeholder="Contoh: UU atau 01"
                        value={data.code}
                        onChange={(e) => onChange({ code: e.target.value })}
                        aria-invalid={errors.code ? true : undefined}
                    />
                    <FieldDescription>Kode unik referensi tipe dokumen.</FieldDescription>
                    {errors.code ? <FieldError>{errors.code}</FieldError> : null}
                </Field>

                <Field data-invalid={errors.abbreviation ? true : undefined}>
                    <FieldLabel htmlFor={`${idPrefix}-abbreviation`}>
                        Singkatan <span className="text-destructive">*</span>
                    </FieldLabel>
                    <Input
                        id={`${idPrefix}-abbreviation`}
                        type="text"
                        required
                        placeholder="Contoh: UU, Perda"
                        value={data.abbreviation}
                        onChange={(e) => onChange({ abbreviation: e.target.value })}
                        aria-invalid={errors.abbreviation ? true : undefined}
                    />
                    <FieldDescription>Label ringkas pada katalog dan laporan.</FieldDescription>
                    {errors.abbreviation ? <FieldError>{errors.abbreviation}</FieldError> : null}
                </Field>
            </div>

            <Field data-invalid={errors.status ? true : undefined}>
                <FieldLabel htmlFor={`${idPrefix}-status`}>
                    Status Publikasi <span className="text-destructive">*</span>
                </FieldLabel>
                <Select
                    items={statusItems}
                    value={data.status || 'Publish'}
                    onValueChange={(value) => onChange({ status: value ?? 'Publish' })}
                >
                    <SelectTrigger id={`${idPrefix}-status`} className="w-full">
                        <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                        <SelectGroup>
                            {statusItems.map((item) => (
                                <SelectItem key={item.value} value={item.value}>
                                    {item.label}
                                </SelectItem>
                            ))}
                        </SelectGroup>
                    </SelectContent>
                </Select>
                {errors.status ? <FieldError>{errors.status}</FieldError> : null}
            </Field>
        </FieldGroup>
    );
}
