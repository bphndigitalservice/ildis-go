import { Link } from '@inertiajs/react';
import { ArrowLeftIcon, ArrowRightIcon, MenuIcon, XIcon } from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';

import { ThemeToggle } from '@/components/ThemeToggle';
import { Button } from '@/components/ui/button';
import { Sheet, SheetClose, SheetContent, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import { isCurrent, navEntries, type NavGroupItem } from '@/lib/public-nav';
import { cn } from '@/lib/utils';

const rowClass =
    'relative flex min-h-16 w-full items-center justify-between gap-4 border-b border-border bg-background px-5 text-left text-xl font-medium tracking-tight text-foreground transition-colors outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset';
const activeRowClass = 'before:absolute before:inset-y-0 before:left-0 before:w-0.5 before:bg-foreground';

function focusOnMount(node: HTMLElement | null) {
    node?.focus({ preventScroll: true });
}

export function PublicMobileMenu({ path, brand }: { path: string; brand: ReactNode }) {
    const [open, setOpen] = useState(false);
    const [group, setGroup] = useState<NavGroupItem | null>(null);
    const [closedGroup, setClosedGroup] = useState<string | null>(null);

    // The menu is hidden from lg up, where an open sheet would still lock the page.
    useEffect(() => {
        const desktop = window.matchMedia('(min-width: 64rem)');
        const closeOnDesktop = () => {
            if (desktop.matches) {
                setOpen(false);
            }
        };
        desktop.addEventListener('change', closeOnDesktop);
        return () => desktop.removeEventListener('change', closeOnDesktop);
    }, []);

    function handleOpenChange(next: boolean) {
        if (next) {
            setGroup(null);
            setClosedGroup(null);
        }
        setOpen(next);
    }

    const close = () => setOpen(false);

    return (
        <Sheet open={open} onOpenChange={handleOpenChange}>
            <SheetTrigger
                render={
                    <Button
                        variant="ghost"
                        size="icon"
                        className="size-11 hover:bg-transparent lg:hidden dark:hover:bg-transparent"
                        aria-label="Buka menu"
                    />
                }
            >
                <MenuIcon className="size-5" />
            </SheetTrigger>
            <SheetContent
                side="right"
                showCloseButton={false}
                className="bg-background text-foreground shadow-none data-[side=right]:w-full data-[side=right]:border-l-0 data-[side=right]:data-ending-style:translate-x-0 data-[side=right]:data-starting-style:translate-x-0 data-[side=right]:sm:max-w-none"
            >
                <SheetTitle className="sr-only">Menu</SheetTitle>
                <div className="flex h-16 shrink-0 items-center justify-between gap-6 border-b border-border px-4">
                    <Link href="/" onClick={close} className="flex min-h-11 min-w-0 items-center gap-2.5">
                        {brand}
                    </Link>
                    <div className="-mr-3 flex shrink-0 items-center">
                        <ThemeToggle />
                        <SheetClose
                            render={
                                <Button
                                    variant="ghost"
                                    size="icon"
                                    className="size-11 hover:bg-transparent dark:hover:bg-transparent"
                                    aria-label="Tutup menu"
                                />
                            }
                        >
                            <XIcon className="size-6" />
                        </SheetClose>
                    </div>
                </div>

                <div className="relative isolate flex-1 overflow-x-hidden overflow-y-auto">
                    <div className="relative min-h-full pt-5 pb-16">
                        <div aria-hidden="true" className="hatch absolute inset-0 -z-10 opacity-50" />
                        <div aria-hidden="true" className="absolute inset-x-4 inset-y-0 -z-10 border-x border-border" />
                        <div className="relative ml-4">
                            <Crosshair className="top-0" />
                            <div className="overflow-hidden border-t border-l border-border bg-background">
                                <nav
                                    key={group?.label ?? 'menu'}
                                    aria-label={group?.label ?? 'Menu utama'}
                                    className={cn(
                                        'duration-200 ease-out motion-safe:animate-in motion-safe:fade-in',
                                        group && 'motion-safe:slide-in-from-right-6',
                                        !group && closedGroup && 'motion-safe:slide-in-from-left-6',
                                    )}
                                >
                                    {group ? (
                                        <>
                                            <button
                                                ref={focusOnMount}
                                                type="button"
                                                className={cn(
                                                    rowClass,
                                                    'justify-start text-base text-muted-foreground',
                                                )}
                                                onClick={() => {
                                                    setClosedGroup(group.label);
                                                    setGroup(null);
                                                }}
                                            >
                                                <ArrowLeftIcon className="size-5" aria-hidden="true" />
                                                <span className="sr-only">Kembali dari </span>
                                                {group.label}
                                            </button>
                                            {group.items.map((item) => (
                                                <MenuLink key={item.href} item={item} path={path} onNavigate={close} />
                                            ))}
                                        </>
                                    ) : (
                                        navEntries.map((entry) =>
                                            entry.kind === 'link' ? (
                                                <MenuLink
                                                    key={entry.href}
                                                    item={entry}
                                                    path={path}
                                                    onNavigate={close}
                                                />
                                            ) : (
                                                <button
                                                    key={entry.label}
                                                    ref={closedGroup === entry.label ? focusOnMount : undefined}
                                                    type="button"
                                                    className={cn(
                                                        rowClass,
                                                        entry.items.some((item) => isCurrent(item.href, path)) &&
                                                            activeRowClass,
                                                    )}
                                                    onClick={() => setGroup(entry)}
                                                >
                                                    {entry.label}
                                                    <ArrowRightIcon
                                                        className="size-6 stroke-[1.5]"
                                                        aria-hidden="true"
                                                    />
                                                </button>
                                            ),
                                        )
                                    )}
                                </nav>
                            </div>
                            <Crosshair className="top-full" />
                        </div>
                    </div>
                </div>
            </SheetContent>
        </Sheet>
    );
}

function MenuLink({
    item,
    path,
    onNavigate,
}: {
    item: { readonly label: string; readonly href: string };
    path: string;
    onNavigate: () => void;
}) {
    const active = isCurrent(item.href, path);

    return (
        <Link
            href={item.href}
            onClick={onNavigate}
            aria-current={active ? 'page' : undefined}
            className={cn(rowClass, active && activeRowClass)}
        >
            {item.label}
        </Link>
    );
}

/** The plus mark Payload draws where the list meets the left rule. */
function Crosshair({ className }: { className?: string }) {
    return (
        <span
            aria-hidden="true"
            className={cn(
                'pointer-events-none absolute -left-3 z-10 size-6 text-muted-foreground before:absolute before:inset-y-0 before:left-3 before:w-px before:bg-current after:absolute after:inset-x-0 after:top-3 after:h-px after:bg-current',
                className,
            )}
        />
    );
}
