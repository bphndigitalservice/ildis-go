import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    BarChart3Icon,
    BellIcon,
    CheckIcon,
    ChevronDownIcon,
    ChevronRightIcon,
    DatabaseIcon,
    FileCode2Icon,
    FolderIcon,
    GlobeIcon,
    HomeIcon,
    LayoutGridIcon,
    LogOutIcon,
    MonitorIcon,
    MoonIcon,
    MoreHorizontalIcon,
    NewspaperIcon,
    PaletteIcon,
    PlusIcon,
    ScaleIcon,
    SearchIcon,
    SettingsIcon,
    SunIcon,
    UserIcon,
    UsersIcon,
} from 'lucide-react';
import { type FormEvent, type ReactNode, useEffect, useRef, useState } from 'react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupContent,
    SidebarGroupLabel,
    SidebarHeader,
    SidebarInset,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarMenuSub,
    SidebarMenuSubButton,
    SidebarMenuSubItem,
    SidebarProvider,
    SidebarRail,
    SidebarTrigger,
    useSidebar,
} from '@/components/ui/sidebar';
import { TooltipProvider } from '@/components/ui/tooltip';
import { Toaster } from '@/components/ui/toast';
import { type ThemeMode, useTheme } from '@/hooks/use-theme';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types/inertia';

interface AdminLayoutProps {
    title: string;
    children: ReactNode;
}

const referenceSubItems = [
    { href: '/admin/reference/taxonomy', label: 'Taxonomi' },
    { href: '/admin/reference/legal-fields', label: 'Bidang' },
    { href: '/admin/document-types', label: 'Tipe Dokumen' },
    { href: '/admin/documents/create', label: 'Tambah Dokumen' },
] as const;

const cmsSubItems = [
    { href: '/admin/cms/settings', label: 'Site Metadata' },
    { href: '/admin/cms/news', label: 'News' },
] as const;

const portalItems = [
    {
        href: '/peraturan',
        label: 'Peraturan',
        ringClass: 'text-blue-600 dark:text-blue-400',
        progress: 78,
    },
    {
        href: '/monografi',
        label: 'Monografi',
        ringClass: 'text-violet-600 dark:text-violet-400',
        progress: 56,
    },
    {
        href: '/artikel',
        label: 'Artikel Hukum',
        ringClass: 'text-emerald-600 dark:text-emerald-400',
        progress: 88,
    },
    {
        href: '/putusan',
        label: 'Putusan',
        ringClass: 'text-amber-600 dark:text-amber-400',
        progress: 42,
    },
    {
        href: '/berita',
        label: 'Berita',
        ringClass: 'text-rose-600 dark:text-rose-400',
        progress: 65,
    },
] as const;

const themeOptions: ReadonlyArray<{ mode: ThemeMode; label: string; icon: typeof SunIcon }> = [
    { mode: 'light', label: 'Tema terang', icon: SunIcon },
    { mode: 'dark', label: 'Tema gelap', icon: MoonIcon },
    { mode: 'system', label: 'Ikuti sistem', icon: MonitorIcon },
];

const activePillClass =
    'data-active:bg-background data-active:text-foreground data-active:ring-1 data-active:ring-border/80 dark:data-active:bg-sidebar-accent dark:data-active:text-sidebar-accent-foreground dark:data-active:ring-sidebar-border';

function isNavActive(href: string, url: string, exact = false) {
    const path = url.split('?')[0];
    if (exact || href === '/admin' || href === '/') {
        return path === href;
    }
    return path === href || path.startsWith(`${href}/`);
}

function getInitials(name: string) {
    const parts = name.trim().split(/\s+/).filter(Boolean);
    if (parts.length === 0) {
        return 'AD';
    }
    if (parts.length === 1) {
        return parts[0].slice(0, 2).toUpperCase();
    }
    return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
}

function ProgressRing({ progress, className }: { progress: number; className: string }) {
    const radius = 5.5;
    const circumference = 2 * Math.PI * radius;
    const offset = circumference - (progress / 100) * circumference;

    return (
        <svg viewBox="0 0 16 16" className={cn('size-4 shrink-0 -rotate-90', className)} aria-hidden>
            <circle cx="8" cy="8" r={radius} fill="none" stroke="currentColor" strokeOpacity="0.2" strokeWidth="2" />
            <circle
                cx="8"
                cy="8"
                r={radius}
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
                strokeDasharray={circumference}
                strokeDashoffset={offset}
            />
        </svg>
    );
}

function AdminSidebar() {
    const { props, url } = usePage<SharedProps>();
    const user = props.auth?.user;
    const visitor = props.visitor;
    const { isMobile, setOpenMobile } = useSidebar();
    const { theme, setTheme } = useTheme();
    const [searchQuery, setSearchQuery] = useState('');
    const searchInputRef = useRef<HTMLInputElement>(null);

    const displayName = user?.name ?? 'Administrator';
    const displayHandle = user?.username ? `@${user.username}` : 'admin@jdih';
    const initials = getInitials(displayName);

    const refSectionActive =
        isNavActive('/admin/reference', url) ||
        isNavActive('/admin/document-types', url) ||
        isNavActive('/admin/documents/create', url, true);
    const cmsSectionActive = isNavActive('/admin/cms', url);

    const monthVisits = visitor?.month ?? 0;
    const weekVisits = visitor?.week ?? 0;
    const todayVisits = visitor?.today ?? 0;
    const weekRatio = monthVisits > 0 ? Math.min(100, Math.round((weekVisits / monthVisits) * 100)) : 0;

    useEffect(() => {
        function handleKeyDown(event: KeyboardEvent) {
            if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
                event.preventDefault();
                searchInputRef.current?.focus();
            }
        }
        window.addEventListener('keydown', handleKeyDown);
        return () => window.removeEventListener('keydown', handleKeyDown);
    }, []);

    function closeMobileSidebar() {
        if (isMobile) {
            setOpenMobile(false);
        }
    }

    function handleSearchSubmit(event: FormEvent) {
        event.preventDefault();
        const trimmed = searchQuery.trim();
        closeMobileSidebar();
        router.get('/admin/documents', trimmed ? { q: trimmed } : {});
    }

    return (
        <Sidebar variant="inset" collapsible="icon">
            <SidebarHeader className="gap-2.5 px-2.5 pt-2.5 pb-1">
                <div className="flex items-center justify-between gap-2">
                    <Link
                        href="/admin"
                        onClick={closeMobileSidebar}
                        className="flex min-w-0 items-center gap-2 rounded-md outline-hidden focus-visible:ring-2 focus-visible:ring-sidebar-ring"
                    >
                        <span className="flex size-7 shrink-0 items-center justify-center rounded-md bg-sidebar-primary text-xs font-semibold text-sidebar-primary-foreground">
                            IL
                        </span>
                        <span className="truncate text-sm font-semibold tracking-tight group-data-[collapsible=icon]:hidden">
                            ILDIS
                        </span>
                    </Link>

                    <div className="flex items-center gap-0.5 group-data-[collapsible=icon]:hidden">
                        <Link
                            href="/admin/reports"
                            onClick={closeMobileSidebar}
                            aria-label="Laporan dan aktivitas"
                            className="relative flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-hidden"
                        >
                            <BellIcon className="size-4" aria-hidden />
                            <span
                                className="absolute top-1.5 right-1.5 size-1.5 rounded-full bg-sidebar-primary"
                                aria-hidden
                            />
                        </Link>
                        <SidebarTrigger className="size-7 text-muted-foreground hover:bg-sidebar-accent hover:text-sidebar-accent-foreground" />
                    </div>
                </div>

                <form onSubmit={handleSearchSubmit} className="group-data-[collapsible=icon]:hidden">
                    <div className="relative flex items-center">
                        <SearchIcon
                            className="pointer-events-none absolute left-2.5 size-3.5 text-muted-foreground"
                            aria-hidden
                        />
                        <input
                            ref={searchInputRef}
                            type="search"
                            value={searchQuery}
                            onChange={(e) => setSearchQuery(e.target.value)}
                            placeholder="Cari dokumen..."
                            aria-label="Cari dokumen"
                            className="h-8 w-full rounded-md border border-sidebar-border bg-background pr-10 pl-8 text-xs text-foreground placeholder:text-muted-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-hidden"
                        />
                        <kbd className="pointer-events-none absolute right-2 hidden items-center rounded border border-border bg-muted px-1 text-xs font-medium text-muted-foreground sm:inline-flex">
                            ⌘K
                        </kbd>
                    </div>
                </form>
            </SidebarHeader>

            <SidebarContent>
                <SidebarGroup>
                    <SidebarGroupLabel>Platform</SidebarGroupLabel>
                    <SidebarGroupContent>
                        <SidebarMenu className="gap-0.5">
                            <SidebarMenuItem>
                                <SidebarMenuButton
                                    render={<Link href="/admin" />}
                                    isActive={isNavActive('/admin', url, true)}
                                    aria-current={isNavActive('/admin', url, true) ? 'page' : undefined}
                                    tooltip="Dashboard"
                                    className={activePillClass}
                                    onClick={closeMobileSidebar}
                                >
                                    <LayoutGridIcon />
                                    <span>Dashboard</span>
                                </SidebarMenuButton>
                            </SidebarMenuItem>

                            <SidebarMenuItem>
                                <SidebarMenuButton
                                    render={<Link href="/admin/documents" />}
                                    isActive={isNavActive('/admin/documents', url, true)}
                                    aria-current={isNavActive('/admin/documents', url, true) ? 'page' : undefined}
                                    tooltip="Dokumen Hukum"
                                    className={activePillClass}
                                    onClick={closeMobileSidebar}
                                >
                                    <FolderIcon />
                                    <span>Dokumen Hukum</span>
                                </SidebarMenuButton>
                            </SidebarMenuItem>

                            <SidebarMenuItem>
                                <SidebarMenuButton
                                    render={<Link href="/admin/legislation" />}
                                    isActive={isNavActive('/admin/legislation', url)}
                                    aria-current={isNavActive('/admin/legislation', url) ? 'page' : undefined}
                                    tooltip="Pembentukan PUU"
                                    className={activePillClass}
                                    onClick={closeMobileSidebar}
                                >
                                    <ScaleIcon />
                                    <span>Pembentukan PUU</span>
                                </SidebarMenuButton>
                            </SidebarMenuItem>

                            <Collapsible defaultOpen={refSectionActive} className="group/ref">
                                <SidebarMenuItem>
                                    <CollapsibleTrigger render={<SidebarMenuButton tooltip="Data Referensi" />}>
                                        <DatabaseIcon />
                                        <span>Data Referensi</span>
                                        <ChevronRightIcon
                                            className="ml-auto size-4 text-muted-foreground transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none group-data-[open]/ref:rotate-90"
                                            aria-hidden
                                        />
                                    </CollapsibleTrigger>
                                    <CollapsibleContent>
                                        <SidebarMenuSub>
                                            {referenceSubItems.map((sub) => {
                                                const active = isNavActive(sub.href, url, true);
                                                return (
                                                    <SidebarMenuSubItem key={sub.href}>
                                                        <SidebarMenuSubButton
                                                            render={<Link href={sub.href} />}
                                                            isActive={active}
                                                            aria-current={active ? 'page' : undefined}
                                                            className={activePillClass}
                                                            onClick={closeMobileSidebar}
                                                        >
                                                            <span>{sub.label}</span>
                                                        </SidebarMenuSubButton>
                                                    </SidebarMenuSubItem>
                                                );
                                            })}
                                        </SidebarMenuSub>
                                    </CollapsibleContent>
                                </SidebarMenuItem>
                            </Collapsible>

                            <SidebarMenuItem>
                                <SidebarMenuButton
                                    render={<Link href="/admin/users" />}
                                    isActive={isNavActive('/admin/users', url)}
                                    aria-current={isNavActive('/admin/users', url) ? 'page' : undefined}
                                    tooltip="Pengguna & RBAC"
                                    className={activePillClass}
                                    onClick={closeMobileSidebar}
                                >
                                    <UsersIcon />
                                    <span>Pengguna &amp; RBAC</span>
                                </SidebarMenuButton>
                            </SidebarMenuItem>

                            <Collapsible defaultOpen={cmsSectionActive} className="group/cms">
                                <SidebarMenuItem>
                                    <CollapsibleTrigger render={<SidebarMenuButton tooltip="CMS" />}>
                                        <NewspaperIcon />
                                        <span>CMS</span>
                                        <ChevronRightIcon
                                            className="ml-auto size-4 text-muted-foreground transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none group-data-[open]/cms:rotate-90"
                                            aria-hidden
                                        />
                                    </CollapsibleTrigger>
                                    <CollapsibleContent>
                                        <SidebarMenuSub>
                                            {cmsSubItems.map((sub) => {
                                                const active = isNavActive(sub.href, url);
                                                return (
                                                    <SidebarMenuSubItem key={sub.href}>
                                                        <SidebarMenuSubButton
                                                            render={<Link href={sub.href} />}
                                                            isActive={active}
                                                            aria-current={active ? 'page' : undefined}
                                                            className={activePillClass}
                                                            onClick={closeMobileSidebar}
                                                        >
                                                            <span>{sub.label}</span>
                                                        </SidebarMenuSubButton>
                                                    </SidebarMenuSubItem>
                                                );
                                            })}
                                        </SidebarMenuSub>
                                    </CollapsibleContent>
                                </SidebarMenuItem>
                            </Collapsible>

                            <SidebarMenuItem>
                                <SidebarMenuButton
                                    render={<Link href="/admin/reports" />}
                                    isActive={isNavActive('/admin/reports', url)}
                                    aria-current={isNavActive('/admin/reports', url) ? 'page' : undefined}
                                    tooltip="Laporan & Feed"
                                    className={activePillClass}
                                    onClick={closeMobileSidebar}
                                >
                                    <BarChart3Icon />
                                    <span>Laporan &amp; Feed</span>
                                </SidebarMenuButton>
                            </SidebarMenuItem>
                        </SidebarMenu>
                    </SidebarGroupContent>
                </SidebarGroup>

                <Collapsible defaultOpen className="group/portal">
                    <SidebarGroup>
                        <SidebarGroupLabel
                            render={
                                <CollapsibleTrigger className="flex w-full items-center justify-between transition-colors hover:text-sidebar-foreground" />
                            }
                        >
                            <span>Portal Publik</span>
                            <ChevronDownIcon
                                className="size-3.5 text-muted-foreground transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none group-data-[open]/portal:rotate-0 -rotate-90"
                                aria-hidden
                            />
                        </SidebarGroupLabel>
                        <CollapsibleContent>
                            <SidebarGroupContent>
                                <SidebarMenu className="gap-0.5">
                                    {portalItems.map((item) => {
                                        const active = isNavActive(item.href, url);
                                        return (
                                            <SidebarMenuItem key={item.href}>
                                                <SidebarMenuButton
                                                    render={<Link href={item.href} />}
                                                    isActive={active}
                                                    aria-current={active ? 'page' : undefined}
                                                    tooltip={item.label}
                                                    className={activePillClass}
                                                    onClick={closeMobileSidebar}
                                                >
                                                    <ProgressRing progress={item.progress} className={item.ringClass} />
                                                    <span>{item.label}</span>
                                                </SidebarMenuButton>
                                            </SidebarMenuItem>
                                        );
                                    })}
                                </SidebarMenu>
                            </SidebarGroupContent>
                        </CollapsibleContent>
                    </SidebarGroup>
                </Collapsible>
            </SidebarContent>

            <SidebarFooter className="gap-2 p-2">
                {visitor ? (
                    <Card size="sm" className="group-data-[collapsible=icon]:hidden">
                        <CardHeader>
                            <CardTitle>Statistik Kunjungan</CardTitle>
                            <CardDescription className="text-xs">
                                Ringkasan kunjungan portal publik bulan berjalan.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-2">
                            <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
                                <div
                                    className="h-full rounded-full bg-emerald-600 dark:bg-emerald-400"
                                    style={{ width: `${Math.max(8, weekRatio)}%` }}
                                />
                            </div>
                            <div className="flex items-center justify-between gap-2 text-xs tabular-nums">
                                <span className="font-medium text-foreground">
                                    {todayVisits.toLocaleString('id-ID')}{' '}
                                    <span className="font-normal text-muted-foreground">Hari ini</span>
                                </span>
                                <span className="font-medium text-foreground">
                                    {monthVisits.toLocaleString('id-ID')}{' '}
                                    <span className="font-normal text-muted-foreground">Bulan ini</span>
                                </span>
                            </div>
                        </CardContent>
                    </Card>
                ) : null}

                <SidebarMenu>
                    <SidebarMenuItem>
                        <DropdownMenu>
                            <DropdownMenuTrigger
                                render={
                                    <SidebarMenuButton
                                        size="lg"
                                        tooltip={displayName}
                                        className="border border-sidebar-border/80 bg-background/70 data-popup-open:bg-background data-popup-open:text-foreground dark:data-popup-open:bg-sidebar-accent"
                                    />
                                }
                            >
                                <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-sidebar-primary text-xs font-semibold text-sidebar-primary-foreground">
                                    {initials}
                                </span>
                                <span className="truncate text-sm font-medium">{displayName}</span>
                                <MoreHorizontalIcon className="ml-auto text-muted-foreground" aria-hidden />
                            </DropdownMenuTrigger>

                            <DropdownMenuContent
                                side={isMobile ? 'top' : 'right'}
                                align="end"
                                sideOffset={8}
                                className="w-60"
                            >
                                <DropdownMenuGroup>
                                    <DropdownMenuLabel>Workspace</DropdownMenuLabel>
                                    <DropdownMenuItem
                                        onClick={() => {
                                            closeMobileSidebar();
                                            router.visit('/admin');
                                        }}
                                    >
                                        <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-sidebar-primary text-xs font-semibold text-sidebar-primary-foreground">
                                            IL
                                        </span>
                                        <div className="flex min-w-0 flex-1 flex-col">
                                            <span className="truncate text-sm font-medium">ILDIS Admin</span>
                                            <span className="truncate text-xs text-muted-foreground">
                                                {displayHandle}
                                            </span>
                                        </div>
                                        <CheckIcon className="ml-auto text-muted-foreground" aria-hidden />
                                    </DropdownMenuItem>
                                    <DropdownMenuItem
                                        onClick={() => {
                                            closeMobileSidebar();
                                            router.visit('/');
                                        }}
                                    >
                                        <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground">
                                            <GlobeIcon className="size-3.5" aria-hidden />
                                        </span>
                                        <div className="flex min-w-0 flex-1 flex-col">
                                            <span className="truncate text-sm font-medium">Portal Publik</span>
                                            <span className="truncate text-xs text-muted-foreground">Situs JDIH</span>
                                        </div>
                                    </DropdownMenuItem>
                                    <DropdownMenuItem
                                        onClick={() => {
                                            closeMobileSidebar();
                                            window.open('/feed/document.json', '_blank', 'noopener,noreferrer');
                                        }}
                                    >
                                        <span className="flex size-6 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground">
                                            <FileCode2Icon className="size-3.5" aria-hidden />
                                        </span>
                                        <div className="flex min-w-0 flex-1 flex-col">
                                            <span className="truncate text-sm font-medium">Feed JDIHN</span>
                                            <span className="truncate text-xs text-muted-foreground">JSON API</span>
                                        </div>
                                    </DropdownMenuItem>
                                    <DropdownMenuItem
                                        onClick={() => {
                                            closeMobileSidebar();
                                            router.visit('/admin/documents/create');
                                        }}
                                    >
                                        <PlusIcon />
                                        <span>Tambah Dokumen</span>
                                    </DropdownMenuItem>
                                </DropdownMenuGroup>

                                <DropdownMenuSeparator />

                                <DropdownMenuGroup>
                                    <DropdownMenuLabel>Akun</DropdownMenuLabel>
                                    <DropdownMenuItem
                                        onClick={() => {
                                            closeMobileSidebar();
                                            router.visit('/admin/users');
                                        }}
                                    >
                                        <UserIcon />
                                        <span>Pengguna &amp; RBAC</span>
                                    </DropdownMenuItem>
                                    <DropdownMenuItem
                                        onClick={() => {
                                            closeMobileSidebar();
                                            router.visit('/admin/cms/settings');
                                        }}
                                    >
                                        <SettingsIcon />
                                        <span>Pengaturan CMS</span>
                                    </DropdownMenuItem>
                                </DropdownMenuGroup>

                                <div className="flex items-center justify-between gap-2 px-1.5 py-1">
                                    <span className="flex items-center gap-1.5 text-sm text-popover-foreground">
                                        <PaletteIcon className="size-4 text-muted-foreground" aria-hidden />
                                        <span>Tema</span>
                                    </span>
                                    <div
                                        role="group"
                                        aria-label="Pilih tema"
                                        className="flex items-center gap-0.5 rounded-full border border-border bg-muted/60 p-0.5"
                                    >
                                        {themeOptions.map((option) => {
                                            const Icon = option.icon;
                                            const active = theme === option.mode;
                                            return (
                                                <button
                                                    key={option.mode}
                                                    type="button"
                                                    aria-label={option.label}
                                                    aria-pressed={active}
                                                    onClick={() => setTheme(option.mode)}
                                                    className={cn(
                                                        'flex size-6 items-center justify-center rounded-full transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-hidden',
                                                        active
                                                            ? 'bg-background text-foreground'
                                                            : 'text-muted-foreground hover:text-foreground',
                                                    )}
                                                >
                                                    <Icon className="size-3.5" aria-hidden />
                                                </button>
                                            );
                                        })}
                                    </div>
                                </div>

                                <DropdownMenuSeparator />

                                <DropdownMenuItem
                                    variant="destructive"
                                    onClick={() => {
                                        closeMobileSidebar();
                                        router.post('/logout');
                                    }}
                                >
                                    <LogOutIcon />
                                    <span>Keluar</span>
                                </DropdownMenuItem>
                            </DropdownMenuContent>
                        </DropdownMenu>
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarFooter>
            <SidebarRail />
        </Sidebar>
    );
}

function AdminInsetHeader({ title }: { title: string }) {
    const { state, isMobile } = useSidebar();
    const isDashboard = title === 'Dashboard';
    const currentCrumb = isDashboard ? 'Ringkasan' : title;

    return (
        <header className="flex h-12 shrink-0 items-center gap-2 px-4 md:px-6">
            {isMobile || state === 'collapsed' ? <SidebarTrigger /> : null}
            <nav aria-label="Breadcrumb" className="min-w-0">
                <ol className="flex items-center gap-1.5 text-sm">
                    <li className="shrink-0">
                        <Link
                            href="/admin"
                            className="inline-flex items-center gap-1.5 text-muted-foreground transition-colors hover:text-foreground"
                        >
                            <HomeIcon className="size-4" aria-hidden />
                            <span>Home</span>
                        </Link>
                    </li>
                    <li aria-hidden className="text-muted-foreground/50">
                        —
                    </li>
                    <li className="min-w-0 truncate font-medium text-foreground" aria-current="page">
                        {currentCrumb}
                    </li>
                </ol>
            </nav>
        </header>
    );
}

function AdminFlash() {
    const { flash } = usePage<SharedProps>();
    const toast = typeof flash?.toast === 'string' ? flash.toast : null;
    const error = typeof flash?.error === 'string' ? flash.error : null;

    if (!toast && !error) {
        return null;
    }

    return (
        <div className="flex flex-col gap-2" role="status">
            {toast ? <p className="text-sm text-foreground">{toast}</p> : null}
            {error ? <p className="text-sm text-destructive">{error}</p> : null}
        </div>
    );
}

export function AdminLayout({ title, children }: AdminLayoutProps) {
    return (
        <TooltipProvider>
            <SidebarProvider>
                <Head title={`${title} · Admin JDIH`} />
                <AdminSidebar />
                <SidebarInset className="min-w-0 md:border md:border-border/60">
                    <AdminInsetHeader title={title} />
                    <div className="flex min-w-0 flex-1 flex-col gap-6 p-4 pt-2 md:p-6 md:pt-2">
                        <AdminFlash />
                        {children}
                    </div>
                </SidebarInset>
            </SidebarProvider>
            <Toaster />
        </TooltipProvider>
    );
}
