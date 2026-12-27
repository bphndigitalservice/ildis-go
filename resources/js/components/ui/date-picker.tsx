import { CalendarIcon, XIcon } from '@phosphor-icons/react';
import { format } from 'date-fns';
import { id as idLocale } from 'date-fns/locale';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Calendar } from '@/components/ui/calendar';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { cn } from '@/lib/utils';

function parseISODate(value: string): Date | undefined {
    const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value.trim());
    if (!match) return undefined;
    const year = Number(match[1]);
    const month = Number(match[2]) - 1;
    const day = Number(match[3]);
    const date = new Date(year, month, day);
    if (date.getFullYear() !== year || date.getMonth() !== month || date.getDate() !== day) {
        return undefined;
    }
    return date;
}

function toISODate(date: Date): string {
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    return `${year}-${month}-${day}`;
}

export function DatePicker({
    id,
    value,
    placeholder = 'Pilih tanggal',
    required = false,
    invalid = false,
    onChange,
}: {
    id?: string;
    value: string;
    placeholder?: string;
    required?: boolean;
    invalid?: boolean;
    onChange: (value: string) => void;
}) {
    const [open, setOpen] = useState(false);
    const selected = parseISODate(value);
    const currentYear = new Date().getFullYear();

    return (
        <div className="relative flex w-full items-center">
            <Popover open={open} onOpenChange={setOpen}>
                <PopoverTrigger
                    render={
                        <Button
                            id={id}
                            type="button"
                            variant="outline"
                            aria-invalid={invalid || undefined}
                            className={cn(
                                'h-8 w-full justify-start gap-2 text-left font-normal',
                                !selected && 'text-muted-foreground',
                                !required && selected && 'pr-8',
                                invalid && 'border-destructive text-destructive',
                            )}
                        />
                    }
                >
                    <CalendarIcon className="size-3.5 shrink-0 opacity-70" aria-hidden />
                    <span className="truncate">
                        {selected ? format(selected, 'd MMMM yyyy', { locale: idLocale }) : placeholder}
                    </span>
                </PopoverTrigger>
                <PopoverContent align="start" className="w-auto p-0">
                    <Calendar
                        mode="single"
                        selected={selected}
                        defaultMonth={selected ?? new Date()}
                        captionLayout="dropdown"
                        startMonth={new Date(1945, 0)}
                        endMonth={new Date(currentYear + 5, 11)}
                        locale={idLocale}
                        onSelect={(date) => {
                            onChange(date ? toISODate(date) : '');
                            setOpen(false);
                        }}
                    />
                </PopoverContent>
            </Popover>
            {!required && selected ? (
                <button
                    type="button"
                    aria-label="Hapus tanggal"
                    onClick={() => onChange('')}
                    className="absolute right-2 flex size-5 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground"
                >
                    <XIcon className="size-3" aria-hidden />
                </button>
            ) : null}
        </div>
    );
}
