import { router } from '@inertiajs/react';
import {
    useTable,
    type ColumnDef,
    type ColumnPinningState,
    type PaginationState,
    type SortingState,
} from '@tanstack/react-table';
import { type ReactNode, useEffect, useMemo, useState } from 'react';

import {
    DataGrid,
    DataGridContainer,
    dataGridFeatures,
    type DataGridFeatures,
} from '@/components/reui/data-grid/data-grid';
import { DataGridCellSelection } from '@/components/reui/data-grid/data-grid-cell-selection';
import { DataGridPagination } from '@/components/reui/data-grid/data-grid-pagination';
import { DataGridScrollArea } from '@/components/reui/data-grid/data-grid-scroll-area';
import { DataGridTable } from '@/components/reui/data-grid/data-grid-table';
import { Button } from '@/components/ui/button';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { toast } from '@/components/ui/toast';

const gridI18n = {
    labels: {
        rowsPerPage: 'Baris per halaman',
        paginationInfo: ({ from, to, count }: { from: number; to: number; count: number }) =>
            `${from} - ${to} dari ${count}`,
        goToPage: (page: number) => `Halaman ${page}`,
        previousPage: 'Halaman sebelumnya',
        nextPage: 'Halaman berikutnya',
        loading: 'Memuat...',
    },
};

export function useInertiaLoading() {
    const [loading, setLoading] = useState(false);

    useEffect(() => {
        const stopStart = router.on('start', () => setLoading(true));
        const stopFinish = router.on('finish', () => setLoading(false));
        return () => {
            stopStart();
            stopFinish();
        };
    }, []);

    return loading;
}

export function useInertiaLoadError() {
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        const clear = () => setError(null);
        const fail = () => setError('Gagal memuat data.');
        const stopStart = router.on('start', clear);
        const stopError = router.on('error', fail);
        const stopNetwork = router.on('networkError', fail);
        const stopHttp = router.on('httpException', fail);
        return () => {
            stopStart();
            stopError();
            stopNetwork();
            stopHttp();
        };
    }, []);

    return error;
}

export function GridEmpty({ title, description, action }: { title: string; description: string; action?: ReactNode }) {
    return (
        <Empty>
            <EmptyHeader>
                <EmptyTitle>{title}</EmptyTitle>
                <EmptyDescription>{description}</EmptyDescription>
            </EmptyHeader>
            {action ? <EmptyContent>{action}</EmptyContent> : null}
        </Empty>
    );
}

export function GridError({ message, onRetry }: { message: string; onRetry: () => void }) {
    return (
        <div className="flex flex-col items-center gap-3 py-6" role="status">
            <p className="text-sm text-destructive">{message}</p>
            <Button type="button" variant="outline" size="sm" onClick={onRetry}>
                Coba lagi
            </Button>
        </div>
    );
}

export function RecordsGrid<T extends object>({
    data,
    columns,
    getRowId,
    recordCount,
    emptyMessage,
    isLoading = false,
    error,
    onRetry,
    manualPagination = false,
    pageIndex = 0,
    pageSize = 20,
    onPaginationChange,
    cellSelection = true,
}: {
    data: T[];
    columns: ColumnDef<DataGridFeatures, T>[];
    getRowId: (row: T) => string;
    recordCount: number;
    emptyMessage: ReactNode;
    isLoading?: boolean;
    error?: string | null;
    onRetry?: () => void;
    manualPagination?: boolean;
    pageIndex?: number;
    pageSize?: number;
    onPaginationChange?: (next: PaginationState) => void;
    cellSelection?: boolean;
}) {
    const [sorting, setSorting] = useState<SortingState>([]);
    const [pagination, setPagination] = useState<PaginationState>({
        pageIndex,
        pageSize,
    });
    const hasActions = columns.some((column) => column.id === 'actions');
    const [columnPinning, setColumnPinning] = useState<ColumnPinningState>({
        start: [],
        end: hasActions ? ['actions'] : [],
    });
    const loadError = useInertiaLoadError();
    const resolvedError = error ?? loadError;
    const retry = onRetry ?? (() => router.reload());

    useEffect(() => {
        setPagination({ pageIndex, pageSize });
    }, [pageIndex, pageSize]);

    const table = useTable({
        features: dataGridFeatures,
        data,
        columns,
        getRowId: (row: T) => getRowId(row),
        state: {
            pagination: manualPagination ? { pageIndex, pageSize } : pagination,
            sorting,
            columnPinning,
        },
        manualPagination,
        rowCount: manualPagination ? recordCount : undefined,
        autoResetPageIndex: false,
        onSortingChange: setSorting,
        onColumnPinningChange: setColumnPinning,
        onPaginationChange: (updater) => {
            const current = manualPagination ? { pageIndex, pageSize } : pagination;
            const next = typeof updater === 'function' ? updater(current) : updater;
            if (manualPagination) {
                onPaginationChange?.(next);
                return;
            }
            setPagination(next);
        },
    });

    const message = useMemo(() => {
        if (resolvedError) {
            return <GridError message={resolvedError} onRetry={retry} />;
        }
        return emptyMessage;
    }, [emptyMessage, resolvedError, retry]);

    return (
        <DataGrid
            table={table}
            recordCount={recordCount}
            isLoading={isLoading}
            emptyMessage={message}
            i18n={gridI18n}
            onCellsCopy={({ grid, cut }) => {
                const count = grid.reduce((total, line) => total + line.length, 0);
                toast.add({
                    description: `${cut ? 'Dipotong' : 'Disalin'} ${count} sel`,
                    timeout: 1500,
                });
            }}
            tableLayout={{
                dense: true,
                cellSelection,
                cellBorder: true,
                columnsResizable: true,
                columnsPinnable: true,
                headerSticky: true,
            }}
            tableClassNames={{
                base: 'min-w-[720px]',
                edgeCell:
                    'first:ps-4 last:pe-4 [&:has(+[data-slot=data-grid-table-fill-body-cell]:last-child)]:pe-4 [&:has(+[data-slot=data-grid-table-fill-head-cell]:last-child)]:pe-4',
            }}
        >
            <DataGridContainer className="min-w-0 border-y">
                <DataGridScrollArea>
                    <DataGridTable />
                </DataGridScrollArea>
                {cellSelection ? <DataGridCellSelection /> : null}
            </DataGridContainer>
            <div className="px-4 py-3">
                <DataGridPagination sizes={[10, 20, 50, 100]} />
            </div>
        </DataGrid>
    );
}
