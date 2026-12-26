import { Link } from '@inertiajs/react';
import { HomeIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { SidebarTrigger, useSidebar } from '@/components/ui/sidebar';

export interface AdminPageHeaderProps {
    title: string;
    description?: ReactNode;
    crumbs?: ReadonlyArray<{ href: string; label: string }>;
    actions?: ReactNode;
}

export function AdminPageHeader({ title, description, crumbs = [], actions }: AdminPageHeaderProps) {
    const { state, isMobile } = useSidebar();
    const currentCrumb = title === 'Dasbor' ? 'Ringkasan' : title;

    return (
        <header className="beams shrink-0 border-b border-border bg-background">
            <div className="flex flex-col gap-5 px-4 pt-3 pb-6 md:px-6 md:pb-8">
                <div className="flex min-h-8 items-center gap-2">
                    {isMobile || state === 'collapsed' ? <SidebarTrigger /> : null}
                    <nav aria-label="Breadcrumb" className="min-w-0">
                        <ol className="flex items-center gap-1.5 text-sm">
                            <li className="shrink-0">
                                <Link
                                    href="/admin"
                                    className="flex items-center gap-1.5 text-muted-foreground transition-colors hover:text-foreground"
                                >
                                    <HomeIcon className="size-4" aria-hidden />
                                    <span>Beranda</span>
                                </Link>
                            </li>
                            {crumbs.map((crumb) => (
                                <li key={crumb.href} className="flex shrink-0 items-center gap-1.5">
                                    <span aria-hidden className="text-muted-foreground">
                                        /
                                    </span>
                                    <Link
                                        href={crumb.href}
                                        className="text-muted-foreground transition-colors hover:text-foreground"
                                    >
                                        {crumb.label}
                                    </Link>
                                </li>
                            ))}
                            <li aria-hidden className="text-muted-foreground">
                                /
                            </li>
                            <li className="min-w-0 truncate font-medium text-foreground" aria-current="page">
                                {currentCrumb}
                            </li>
                        </ol>
                    </nav>
                </div>

                <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between lg:gap-8">
                    <div className="flex min-w-0 flex-col gap-2">
                        <h1 className="max-w-4xl text-2xl leading-tight font-medium tracking-tighter break-words md:text-3xl">
                            {title}
                        </h1>
                        {description ? (
                            <p className="max-w-2xl text-sm leading-relaxed text-muted-foreground">{description}</p>
                        ) : null}
                    </div>
                    {actions ? <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div> : null}
                </div>
            </div>
        </header>
    );
}
