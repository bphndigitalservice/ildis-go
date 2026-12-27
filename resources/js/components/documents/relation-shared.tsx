import { TrashIcon } from '@phosphor-icons/react';
import { useMemo, useState } from 'react';

import { Button } from '@/components/ui/button';

export const RELATION_BADGE_CLASSES: Record<string, string> = {
    success: 'border-emerald-200 bg-emerald-50 text-emerald-700',
    info: 'border-sky-200 bg-sky-50 text-sky-700',
    warning: 'border-amber-200 bg-amber-50 text-amber-700',
    primary: 'border-indigo-200 bg-indigo-50 text-indigo-700',
    danger: 'border-rose-200 bg-rose-50 text-rose-700',
    secondary: 'border-slate-200 bg-slate-100 text-slate-700',
    dark: 'border-zinc-300 bg-zinc-100 text-zinc-800',
    gray: 'border-border bg-muted text-muted-foreground',
};

export function useBulkSelection(visibleIds: number[]) {
    const [selectedIds, setSelectedIds] = useState<number[]>([]);

    const validSelectedIds = useMemo(() => {
        const allowed = new Set(visibleIds);
        return selectedIds.filter((id) => allowed.has(id));
    }, [selectedIds, visibleIds]);

    const allSelected = visibleIds.length > 0 && validSelectedIds.length === visibleIds.length;

    function toggleAll(checked: boolean) {
        setSelectedIds(checked ? visibleIds : []);
    }

    function toggleOne(id: number, checked: boolean) {
        setSelectedIds((prev) => (checked ? [...prev, id] : prev.filter((item) => item !== id)));
    }

    function clearSelection() {
        setSelectedIds([]);
    }

    return {
        validSelectedIds,
        allSelected,
        toggleAll,
        toggleOne,
        clearSelection,
    };
}

export function BulkSelectionBar({ count, label, onDelete }: { count: number; label: string; onDelete: () => void }) {
    if (count === 0) return null;

    return (
        <div className="mb-3 flex items-center justify-between gap-2 rounded-md border bg-muted/40 px-3 py-2 text-xs">
            <span>
                {count} {label} dipilih
            </span>
            <Button type="button" variant="destructive" size="sm" onClick={onDelete}>
                <TrashIcon data-icon="inline-start" />
                Hapus Terpilih
            </Button>
        </div>
    );
}
