import {
    Combobox,
    ComboboxContent,
    ComboboxEmpty,
    ComboboxInput,
    ComboboxItem,
    ComboboxList,
} from '@/components/ui/combobox';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

export interface SelectOptionItem {
    label: string;
    value: string;
}

export function OptionSelect({
    id,
    value,
    placeholder,
    items,
    invalid,
    onChange,
}: {
    id: string;
    value: string;
    placeholder: string;
    items: SelectOptionItem[];
    invalid?: boolean;
    onChange: (value: string) => void;
}) {
    if (items.length > 8) {
        return (
            <OptionCombobox
                id={id}
                value={value}
                placeholder={placeholder}
                items={items}
                invalid={invalid}
                onChange={onChange}
            />
        );
    }

    return (
        <Select items={items} value={value || null} onValueChange={(next) => onChange(next ?? '')}>
            <SelectTrigger id={id} size="sm" className="w-full" aria-invalid={invalid ? true : undefined}>
                <SelectValue placeholder={placeholder} />
            </SelectTrigger>
            <SelectContent>
                <SelectGroup>
                    {items.map((item) => (
                        <SelectItem key={item.value} value={item.value}>
                            {item.label}
                        </SelectItem>
                    ))}
                </SelectGroup>
            </SelectContent>
        </Select>
    );
}

function OptionCombobox({
    id,
    value,
    placeholder,
    items,
    invalid,
    onChange,
}: {
    id: string;
    value: string;
    placeholder: string;
    items: SelectOptionItem[];
    invalid?: boolean;
    onChange: (value: string) => void;
}) {
    const selected = items.find((item) => item.value === value) ?? null;

    return (
        <Combobox
            items={items}
            value={selected}
            onValueChange={(item) => onChange(item?.value ?? '')}
            itemToStringLabel={(item) => item?.label ?? ''}
            isItemEqualToValue={(item, current) => item?.value === current?.value}
        >
            <ComboboxInput
                id={id}
                placeholder={placeholder}
                aria-invalid={invalid ? true : undefined}
                showClear
                className="w-full"
            />
            <ComboboxContent>
                <ComboboxEmpty>Tidak ada yang cocok.</ComboboxEmpty>
                <ComboboxList>
                    {(item: SelectOptionItem) => (
                        <ComboboxItem key={item.value} value={item}>
                            {item.label}
                        </ComboboxItem>
                    )}
                </ComboboxList>
            </ComboboxContent>
        </Combobox>
    );
}

export function RequiredMark() {
    return <span className="text-muted-foreground"> (wajib)</span>;
}
