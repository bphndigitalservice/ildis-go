import { MoonIcon, SunIcon } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { useTheme } from '@/hooks/use-theme';
import { cn } from '@/lib/utils';

const iconClass =
    'absolute size-4.5 transition-[opacity,rotate,scale] duration-300 ease-out motion-reduce:transition-none';

export function ThemeToggle({ className }: { className?: string }) {
    const { setTheme } = useTheme();

    function toggle() {
        const next = document.documentElement.classList.contains('dark') ? 'light' : 'dark';
        const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

        if (reduceMotion || !('startViewTransition' in document)) {
            setTheme(next);
            return;
        }
        document.startViewTransition(() => setTheme(next));
    }

    return (
        <Button
            type="button"
            variant="ghost"
            size="icon"
            aria-label="Ganti tema terang atau gelap"
            title="Ganti tema"
            onClick={toggle}
            className={cn(
                'relative size-11 text-muted-foreground hover:bg-transparent hover:text-foreground dark:hover:bg-transparent',
                className,
            )}
        >
            <SunIcon className={cn(iconClass, 'dark:scale-50 dark:-rotate-90 dark:opacity-0')} aria-hidden="true" />
            <MoonIcon
                className={cn(iconClass, 'scale-50 rotate-90 opacity-0 dark:scale-100 dark:rotate-0 dark:opacity-100')}
                aria-hidden="true"
            />
        </Button>
    );
}
