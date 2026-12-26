import { router } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';

type PendingLeave = () => void;

/**
 * Holds visits that would discard unsaved edits until the user confirms them.
 * `staysOnPage` names the non-GET paths that redirect back here without losing form state.
 */
export function useUnsavedChanges(dirty: boolean, staysOnPage: (pathname: string) => boolean) {
    const [pending, setPending] = useState<PendingLeave | null>(null);
    const confirmed = useRef(false);

    useEffect(() => {
        if (!dirty) {
            return;
        }

        const stopBefore = router.on('before', ({ detail: { visit } }) => {
            const keepsState = visit.method === 'get' ? visit.preserveState === true : staysOnPage(visit.url.pathname);
            if (confirmed.current || visit.prefetch || keepsState) {
                return;
            }
            const { url, method, data, replace } = visit;
            setPending(() => () => router.visit(url, { method, data, replace }));
            return false;
        });

        function warnBeforeUnload(event: BeforeUnloadEvent) {
            if (!confirmed.current) {
                event.preventDefault();
            }
        }
        window.addEventListener('beforeunload', warnBeforeUnload);

        return () => {
            stopBefore();
            window.removeEventListener('beforeunload', warnBeforeUnload);
        };
    }, [dirty, staysOnPage]);

    const stay = useCallback(() => setPending(null), []);

    const leave = useCallback(() => {
        confirmed.current = true;
        pending?.();
        setPending(null);
    }, [pending]);

    return { leaving: pending !== null, stay, leave };
}
