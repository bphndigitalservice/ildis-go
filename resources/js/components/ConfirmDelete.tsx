import { type ReactNode } from 'react';

import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Spinner } from '@/components/ui/spinner';

export function ConfirmDelete({
    open,
    title,
    description,
    pending = false,
    confirmDisabled = false,
    confirmLabel = 'Hapus',
    pendingLabel = 'Menghapus...',
    onOpenChange,
    onConfirm,
}: {
    open: boolean;
    title: string;
    description: ReactNode;
    pending?: boolean;
    confirmDisabled?: boolean;
    confirmLabel?: string;
    pendingLabel?: string;
    onOpenChange: (open: boolean) => void;
    onConfirm: () => void;
}) {
    return (
        <AlertDialog
            open={open}
            onOpenChange={(next) => {
                if (pending && !next) return;
                onOpenChange(next);
            }}
        >
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>{title}</AlertDialogTitle>
                    <AlertDialogDescription>{description}</AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel disabled={pending}>Batal</AlertDialogCancel>
                    <AlertDialogAction
                        variant="destructive"
                        disabled={pending || confirmDisabled}
                        onClick={onConfirm}
                    >
                        {pending ? <Spinner data-icon="inline-start" /> : null}
                        {pending ? pendingLabel : confirmLabel}
                    </AlertDialogAction>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    );
}
