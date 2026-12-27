import { CaretUpDownIcon, CheckIcon, MagnifyingGlassIcon } from '@phosphor-icons/react';
import { cn } from 'cn';
import { useEffect, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Spinner } from '@/components/ui/spinner';

export interface RelationTargetOption {
    id: number;
    title: string;
    is_published: boolean;
}

export function PublishedDocumentCombobox({
    id,
    documentId,
    relationsBaseUrl,
    value,
    initialLabel = '',
    onChange,
    placeholder = 'Pilih dokumen tujuan...',
    invalid = false,
}: {
    id?: string;
    documentId: number;
    relationsBaseUrl: string;
    value: number;
    initialLabel?: string;
    onChange: (targetId: number, title: string) => void;
    placeholder?: string;
    invalid?: boolean;
}) {
    const [open, setOpen] = useState(false);
    const [query, setQuery] = useState('');
    const [items, setItems] = useState<RelationTargetOption[]>([]);
    const [loading, setLoading] = useState(false);
    const [selectedLabel, setSelectedLabel] = useState(initialLabel);

    useEffect(() => {
        setSelectedLabel(initialLabel);
    }, [initialLabel, value]);

    useEffect(() => {
        if (!open) return;

        setLoading(true);
        const controller = new AbortController();
        const timer = window.setTimeout(async () => {
            try {
                const url = `${relationsBaseUrl}/${documentId}/relation-targets?q=${encodeURIComponent(query)}`;
                const res = await fetch(url, {
                    headers: { Accept: 'application/json' },
                    credentials: 'same-origin',
                    signal: controller.signal,
                });
                if (!res.ok) {
                    setItems([]);
                    return;
                }
                const payload = (await res.json()) as { items?: RelationTargetOption[] } | RelationTargetOption[];
                const nextItems = Array.isArray(payload) ? payload : (payload.items ?? []);
                setItems(nextItems.filter((item) => item.id !== documentId));
            } catch (err) {
                if ((err as Error).name !== 'AbortError') {
                    setItems([]);
                }
            } finally {
                if (!controller.signal.aborted) {
                    setLoading(false);
                }
            }
        }, 250);

        return () => {
            window.clearTimeout(timer);
            controller.abort();
        };
    }, [open, query, documentId, relationsBaseUrl]);

    const displayLabel = value > 0 && selectedLabel ? `[✅][${value}] - ${selectedLabel}` : '';

    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger
                render={
                    <Button
                        id={id}
                        type="button"
                        variant="outline"
                        role="combobox"
                        aria-expanded={open}
                        aria-invalid={invalid || undefined}
                        className={cn(
                            'h-8 w-full justify-between px-2.5 text-xs font-normal',
                            !displayLabel && 'text-muted-foreground',
                            invalid && 'border-destructive ring-1 ring-destructive/20',
                        )}
                    />
                }
            >
                <span className="truncate text-left">{displayLabel || placeholder}</span>
                <CaretUpDownIcon className="size-3.5 shrink-0 text-muted-foreground" />
            </PopoverTrigger>
            <PopoverContent align="start" className="w-(--anchor-width) min-w-72 p-0">
                <div className="flex items-center gap-2 border-b border-border px-2.5 py-2">
                    <MagnifyingGlassIcon className="size-3.5 shrink-0 text-muted-foreground" />
                    <Input
                        type="text"
                        value={query}
                        onChange={(e) => setQuery(e.target.value)}
                        placeholder="Cari judul atau ID dokumen..."
                        className="h-6 border-0 bg-transparent px-0 text-xs shadow-none focus-visible:ring-0"
                        autoFocus
                    />
                </div>
                <div className="max-h-60 overflow-y-auto p-1">
                    {loading ? (
                        <div className="flex items-center justify-center gap-2 py-4 text-xs text-muted-foreground">
                            <Spinner />
                            <span>Memuat dokumen...</span>
                        </div>
                    ) : items.length === 0 ? (
                        <p className="px-2 py-4 text-center text-xs text-muted-foreground">
                            Tidak ada dokumen terbit ditemukan.
                        </p>
                    ) : (
                        <ul className="flex flex-col gap-0.5">
                            {items.map((item) => {
                                const isSelected = item.id === value;
                                return (
                                    <li key={item.id}>
                                        <button
                                            type="button"
                                            onClick={() => {
                                                setSelectedLabel(item.title);
                                                onChange(item.id, item.title);
                                                setOpen(false);
                                            }}
                                            className={cn(
                                                'flex w-full items-start gap-2 px-2 py-1.5 text-left text-xs transition-colors hover:bg-accent hover:text-accent-foreground',
                                                isSelected && 'bg-accent/60 font-medium',
                                            )}
                                        >
                                            <CheckIcon
                                                className={cn(
                                                    'mt-0.5 size-3.5 shrink-0',
                                                    isSelected ? 'opacity-100' : 'opacity-0',
                                                )}
                                            />
                                            <span className="line-clamp-2 break-words">
                                                [✅][{item.id}] - {item.title}
                                            </span>
                                        </button>
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                </div>
            </PopoverContent>
        </Popover>
    );
}
