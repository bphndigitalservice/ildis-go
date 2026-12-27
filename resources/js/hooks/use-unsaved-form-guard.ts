import { router } from '@inertiajs/react';
import { type RefObject, useCallback, useEffect, useState } from 'react';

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
    const [pendingUrl, setPendingUrl] = useState<string | null>(null);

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
            event.preventDefault();
            setPendingUrl(event.detail.visit.url.href);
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

    const cancelNavigation = useCallback(() => {
        setPendingUrl(null);
    }, []);

    const confirmNavigation = useCallback(() => {
        if (!pendingUrl) return;
        const target = pendingUrl;
        submittingRef.current = true;
        setPendingUrl(null);
        router.visit(target, {
            onFinish: () => {
                submittingRef.current = false;
            },
        });
    }, [pendingUrl, submittingRef]);

    return {
        leaveDialogOpen: pendingUrl !== null,
        cancelNavigation,
        confirmNavigation,
    };
}
