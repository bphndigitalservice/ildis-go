import { router } from '@inertiajs/react';
import { type RefObject, useEffect } from 'react';

export function useUnsavedFormGuard({
    isDirty,
    submittingRef,
    shortcutEnabled,
    onSaveShortcut,
}: {
    isDirty: boolean;
    submittingRef: RefObject<boolean>;
    shortcutEnabled: boolean;
    onSaveShortcut: () => void;
}) {
    useEffect(() => {
        const handleBeforeUnload = (e: BeforeUnloadEvent) => {
            if (isDirty && !submittingRef.current) {
                e.preventDefault();
                e.returnValue = '';
            }
        };
        window.addEventListener('beforeunload', handleBeforeUnload);
        const removeRouterGuard = router.on('before', (event) => {
            if (submittingRef.current || !isDirty) return;
            if (event.detail.visit.method !== 'get') return;
            if (!window.confirm('Ada perubahan dokumen yang belum disimpan. Yakin ingin meninggalkan halaman ini?')) {
                event.preventDefault();
            }
        });
        return () => {
            window.removeEventListener('beforeunload', handleBeforeUnload);
            removeRouterGuard();
        };
    }, [isDirty, submittingRef]);

    useEffect(() => {
        const onKeyDown = (e: KeyboardEvent) => {
            if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
                if (!shortcutEnabled) return;
                if (window.document.querySelector('[role="dialog"], [role="alertdialog"]')) return;
                e.preventDefault();
                onSaveShortcut();
            }
        };
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [shortcutEnabled, onSaveShortcut]);
}
