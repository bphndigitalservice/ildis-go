import { CaretUpDownIcon, CheckIcon, MagnifyingGlassIcon } from '@phosphor-icons/react';
import { type KeyboardEvent, useCallback, useEffect, useId, useState } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Spinner } from '@/components/ui/spinner';
import { DOCUMENT_TYPES } from '@/lib/document-types';
import { cn } from '@/lib/utils';

export interface RelationTargetOption {
    id: number;
    title: string;
    is_published: boolean;
    document_type_code?: number;
    publication_year?: string | null;
    regulation_number?: string | null;
}

function formatMeta(item: RelationTargetOption): string {
    const parts: string[] = [];
    const typeLabel = DOCUMENT_TYPES.find((t) => t.code === item.document_type_code)?.label;
    if (typeLabel) parts.push(typeLabel);
    if (item.regulation_number) parts.push(`No. ${item.regulation_number}`);
    if (item.publication_year) parts.push(`Tahun ${item.publication_year}`);
    parts.push(`ID ${item.id}`);
    return parts.join(' · ');
}

export function PublishedDocumentCombobox({
    id,
    documentId,
    relationsBaseUrl,
    value,
    initialLabel = '',
    placeholder = 'Cari dokumen terbit...',
    invalid = false,
    onSelect,
}: {
    id?: string;
    documentId: number;
    relationsBaseUrl: string;
    value: number;
    initialLabel?: string;
    placeholder?: string;
    invalid?: boolean;
    onSelect: (id: number, title: string) => void;
}) {
    const listboxId = useId();
    const [open, setOpen] = useState(false);
    const [query, setQuery] = useState('');
    const [items, setItems] = useState<RelationTargetOption[]>([]);
    const [loading, setLoading] = useState(false);
    const [fetchError, setFetchError] = useState<string | null>(null);
    const [activeIndex, setActiveIndex] = useState(-1);
    const [retryTick, setRetryTick] = useState(0);
    const [selectedLabel, setSelectedLabel] = useState(initialLabel);

    useEffect(() => {
        setSelectedLabel(initialLabel);
    }, [initialLabel, value]);

    useEffect(() => {
        if (!open) return;

        setLoading(true);
        setFetchError(null);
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
                    setFetchError('Gagal memuat daftar dokumen.');
                    return;
                }
                const payload = (await res.json()) as { items?: RelationTargetOption[] } | RelationTargetOption[];
                const nextItems = Array.isArray(payload) ? payload : (payload.items ?? []);
                const filtered = nextItems.filter((item) => item.id !== documentId);
                setItems(filtered);
                setActiveIndex(filtered.length > 0 ? 0 : -1);
            } catch (err) {
                if ((err as Error).name !== 'AbortError') {
                    setItems([]);
                    setFetchError('Tidak dapat terhubung ke server.');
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
    }, [open, query, documentId, relationsBaseUrl, retryTick]);

    const chooseItem = useCallback(
        (item: RelationTargetOption) => {
            setSelectedLabel(item.title);
            onSelect(item.id, item.title);
            setOpen(false);
        },
        [onSelect],
    );

    function handleSearchKeyDown(e: KeyboardEvent<HTMLInputElement>) {
        if (e.key === 'ArrowDown') {
            e.preventDefault();
            if (items.length === 0) return;
            setActiveIndex((prev) => (prev + 1) % items.length);
        } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            if (items.length === 0) return;
            setActiveIndex((prev) => (prev <= 0 ? items.length - 1 : prev - 1));
        } else if (e.key === 'Enter' && activeIndex >= 0 && items[activeIndex]) {
            e.preventDefault();
            chooseItem(items[activeIndex]);
        } else if (e.key === 'Escape') {
            e.preventDefault();
            setOpen(false);
        }
    }

    const activeOptionId =
        activeIndex >= 0 && items[activeIndex] ? `${listboxId}-opt-${items[activeIndex].id}` : undefined;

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
                        aria-controls={listboxId}
                        aria-invalid={invalid || undefined}
                        className={cn(
                            'h-auto min-h-8 w-full justify-between gap-2 py-1.5 text-left font-normal',
                            !selectedLabel && 'text-muted-foreground',
                            invalid && 'border-destructive text-destructive',
                        )}
                    />
                }
            >
                <span className="line-clamp-2 min-w-0 flex-1">
                    {value > 0 && selectedLabel ? selectedLabel : placeholder}
                </span>
                <CaretUpDownIcon className="size-3.5 shrink-0 opacity-60" aria-hidden />
            </PopoverTrigger>
            <PopoverContent align="start" className="w-[min(36rem,calc(100vw-2rem))] p-0">
                <div className="flex items-center gap-2 border-b px-3 py-2">
                    <MagnifyingGlassIcon className="size-3.5 shrink-0 text-muted-foreground" aria-hidden />
                    <Input
                        value={query}
                        onChange={(e) => setQuery(e.target.value)}
                        onKeyDown={handleSearchKeyDown}
                        placeholder="Ketik judul, nomor peraturan, atau ID dokumen..."
                        aria-label="Cari dokumen terbit"
                        aria-controls={listboxId}
                        aria-activedescendant={activeOptionId}
                        className="h-7 border-0 bg-transparent px-0 shadow-none focus-visible:ring-0"
                        autoFocus
                    />
                    {loading ? <Spinner className="size-3.5 shrink-0" /> : null}
                </div>
                <div
                    id={listboxId}
                    role="listbox"
                    aria-label="Hasil pencarian dokumen"
                    className="max-h-72 overflow-y-auto p-1"
                >
                    {fetchError ? (
                        <div className="flex flex-col items-center gap-2 px-3 py-6 text-center text-xs">
                            <p className="text-destructive">{fetchError}</p>
                            <Button
                                type="button"
                                variant="outline"
                                size="sm"
                                onClick={() => setRetryTick((t) => t + 1)}
                            >
                                Coba lagi
                            </Button>
                        </div>
                    ) : loading && items.length === 0 ? (
                        <p className="px-3 py-6 text-center text-xs text-muted-foreground">Mencari dokumen...</p>
                    ) : items.length === 0 ? (
                        <p className="px-3 py-6 text-center text-xs text-muted-foreground">
                            Tidak ada dokumen terbit ditemukan.
                        </p>
                    ) : (
                        <div className="flex flex-col gap-0.5">
                            {items.map((item, idx) => {
                                const isSelected = item.id === value;
                                const isActive = idx === activeIndex;
                                return (
                                    <button
                                        key={item.id}
                                        id={`${listboxId}-opt-${item.id}`}
                                        type="button"
                                        role="option"
                                        aria-selected={isSelected}
                                        onMouseEnter={() => setActiveIndex(idx)}
                                        onClick={() => chooseItem(item)}
                                        className={cn(
                                            'flex w-full items-start gap-2 rounded-sm px-2.5 py-2 text-left text-xs transition-colors',
                                            isActive ? 'bg-accent text-accent-foreground' : 'hover:bg-accent/60',
                                            isSelected && 'font-medium',
                                        )}
                                    >
                                        <CheckIcon
                                            className={cn(
                                                'mt-0.5 size-3.5 shrink-0',
                                                isSelected ? 'opacity-100' : 'opacity-0',
                                            )}
                                            aria-hidden
                                        />
                                        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                                            <span className="line-clamp-2 leading-snug">{item.title}</span>
                                            <div className="flex flex-wrap items-center gap-1.5 text-[11px] font-normal text-muted-foreground">
                                                <span>{formatMeta(item)}</span>
                                                {item.is_published ? (
                                                    <Badge variant="outline" className="h-4 px-1 text-[10px]">
                                                        Terbit
                                                    </Badge>
                                                ) : null}
                                            </div>
                                        </div>
                                    </button>
                                );
                            })}
                        </div>
                    )}
                </div>
            </PopoverContent>
        </Popover>
    );
}
