import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    BarChart3Icon,
    BellIcon,
    CheckIcon,
    DatabaseIcon,
    FileCode2Icon,
    FolderIcon,
    GlobeIcon,
    LayoutGridIcon,
    LogOutIcon,
    type LucideIcon,
    MessageSquareIcon,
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

import { AdminPageHeader, type AdminPageHeaderProps } from '@/components/AdminPageHeader';
import { BrandLogo } from '@/components/BrandLogo';
import { Collapsible, CollapsibleTrigger } from '@/components/ui/collapsible';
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
import { Toaster, toast } from '@/components/ui/toast';
import { type ThemeMode, useTheme } from '@/hooks/use-theme';
import { formatDocumentTypeName } from '@/lib/public-nav';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types/inertia';

interface AdminLayoutProps extends AdminPageHeaderProps {
    children: ReactNode;
}

interface NavItem {
    href: string;
    label: string;
    icon: LucideIcon;
}

const documentItems: readonly NavItem[] = [{ href: '/admin/documents', label: 'Dokumen Hukum', icon: FolderIcon }];

const referenceItems = [
    { href: '/admin/document-types', label: 'Tipe Dokumen' },
    { href: '/admin/reference/legal-fields', label: 'Bidang' },
    { href: '/admin/reference/languages', label: 'Bahasa' },
    { href: '/admin/reference/publishers', label: 'Penerbit' },
    { href: '/admin/reference/initiators', label: 'Pemrakarsa' },
] as const;

const contentItems: readonly NavItem[] = [
    { href: '/admin/cms/news', label: 'Berita', icon: NewspaperIcon },
    { href: '/admin/cms/feedback', label: 'Masukan masyarakat', icon: MessageSquareIcon },
    { href: '/admin/cms/settings', label: 'Pengaturan situs', icon: SettingsIcon },
];

const administrationItems: readonly NavItem[] = [
    { href: '/admin/users', label: 'Pengguna & RBAC', icon: UsersIcon },
    { href: '/admin/reports', label: 'Laporan & Feed', icon: BarChart3Icon },
];

const portalItems = [
    {
        href: '/peraturan',
        label: 'Peraturan',
    },
    {
        href: '/monografi',
        label: 'Monografi',
    },
    {
        href: '/artikel',
        label: 'Artikel Hukum',
    },
    {
        href: '/putusan',
        label: 'Putusan',
    },
    {
        href: '/berita',
        label: 'Berita',
    },
] as const;

const themeOptions: ReadonlyArray<{ mode: ThemeMode; label: string; icon: typeof SunIcon }> = [
    { mode: 'light', label: 'Tema terang', icon: SunIcon },
    { mode: 'dark', label: 'Tema gelap', icon: MoonIcon },
    { mode: 'system', label: 'Ikuti sistem', icon: MonitorIcon },
];

const activeItemClass = 'data-active:font-medium data-active:shadow-[inset_2px_0_0_var(--foreground)]';

function isNavActive(href: string, url: string) {
    const path = url.split('?')[0];
    if (href === '/admin') {
        return path === href;
    }
    return path === href || path.startsWith(`${href}/`);
}

function AccordionChevron({ className }: { className?: string }) {
    return (
        <span
            className={cn(
                't-acc-chevron shrink-0 text-muted-foreground group-data-[collapsible=icon]:hidden',
                className,
            )}
        >
            <svg viewBox="0 0 16 16" className="size-4" aria-hidden>
                <path d="M4 6.5L8 10.5L12 6.5" fill="none" stroke="currentColor" strokeWidth="1.5" />
            </svg>
        </span>
    );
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

function NavLink({ item }: { item: NavItem }) {
    const { url } = usePage();
    const { isMobile, setOpenMobile } = useSidebar();
    const active = isNavActive(item.href, url);
    const Icon = item.icon;

    return (
        <SidebarMenuItem>
            <SidebarMenuButton
                render={<Link href={item.href} />}
                isActive={active}
                aria-current={active ? 'page' : undefined}
                tooltip={item.label}
                className={activeItemClass}
                onClick={() => {
                    if (isMobile) {
                        setOpenMobile(false);
                    }
                }}
            >
                <Icon />
                <span>{item.label}</span>
            </SidebarMenuButton>
        </SidebarMenuItem>
    );
}

function NavGroup({ label, items, children }: { label: string; items: readonly NavItem[]; children?: ReactNode }) {
    return (
        <SidebarGroup>
            <SidebarGroupLabel>{label}</SidebarGroupLabel>
            <SidebarGroupContent>
                <SidebarMenu className="gap-0.5">
                    {items.map((item) => (
                        <NavLink key={item.href} item={item} />
                    ))}
                    {children}
                </SidebarMenu>
            </SidebarGroupContent>
        </SidebarGroup>
    );
}

function AdminSidebar() {
    const { props, url } = usePage<SharedProps>();
    const user = props.auth?.user;
    const { isMobile, setOpenMobile } = useSidebar();
    const { theme, setTheme } = useTheme();
    const [searchQuery, setSearchQuery] = useState('');
    const searchInputRef = useRef<HTMLInputElement>(null);

    const displayName = user?.name ?? 'Administrator';
    const displayHandle = user?.username ? `@${user.username}` : 'admin@jdih';
    const initials = getInitials(displayName);

    const legislationTypes = props.legislationTypes ?? [];
    const [puuOpen, setPuuOpen] = useState(isNavActive('/admin/legislation', url));
    const [refOpen, setRefOpen] = useState(referenceItems.some((item) => isNavActive(item.href, url)));
    const [portalOpen, setPortalOpen] = useState(true);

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
        <Sidebar collapsible="icon">
            <SidebarHeader className="gap-2.5 px-2.5 pt-2.5 pb-1">
                <div className="flex items-center justify-between gap-2">
                    <Link
                        href="/admin"
                        onClick={closeMobileSidebar}
                        className="flex min-w-0 items-center gap-2 rounded-md outline-hidden focus-visible:ring-2 focus-visible:ring-sidebar-ring"
                    >
                        <BrandLogo className="size-7 shrink-0" />
                        <span className="truncate text-sm font-medium tracking-tight group-data-[collapsible=icon]:hidden">
                            ILDIS
                        </span>
                    </Link>

                    <div className="flex items-center gap-0.5 group-data-[collapsible=icon]:hidden">
                        <Link
                            href="/admin/reports"
                            onClick={closeMobileSidebar}
                            aria-label="Laporan"
                            className="relative flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground focus-visible:ring-2 focus-visible:ring-sidebar-ring focus-visible:outline-hidden"
                        >
                            <BellIcon className="size-4" aria-hidden />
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
                            placeholder="Cari judul, nomor, atau TEU..."
                            aria-label="Cari judul, nomor, atau TEU"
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
                    <SidebarGroupContent>
                        <SidebarMenu>
                            <NavLink item={{ href: '/admin', label: 'Dasbor', icon: LayoutGridIcon }} />
                        </SidebarMenu>
                    </SidebarGroupContent>
                </SidebarGroup>

                <NavGroup label="Dokumen" items={documentItems}>
                    {legislationTypes.length > 0 ? (
                        <Collapsible open={puuOpen} onOpenChange={setPuuOpen} className="group/puu">
                            <div className="t-acc" data-open={puuOpen ? 'true' : 'false'}>
                                <SidebarMenuItem>
                                    <CollapsibleTrigger
                                        render={
                                            <SidebarMenuButton
                                                tooltip="Dokumen Pembentukan PUU"
                                                className="t-acc-head"
                                            />
                                        }
                                    >
                                        <ScaleIcon />
                                        <span>Pembentukan PUU</span>
                                        <AccordionChevron className="ml-auto" />
                                    </CollapsibleTrigger>
                                    <div className="t-acc-panel" inert={!puuOpen ? true : undefined}>
                                        <div className="t-acc-panel-inner">
                                            <SidebarMenuSub>
                                                {(() => {
                                                    const [currentPath, currentQuery = ''] = url.split(/[?#]/);
                                                    const currentTypeId = new URLSearchParams(currentQuery).get(
                                                        'type_id',
                                                    );
                                                    const allActive =
                                                        currentPath === '/admin/legislation' && !currentTypeId;
                                                    return (
                                                        <>
                                                            <SidebarMenuSubItem>
                                                                <SidebarMenuSubButton
                                                                    render={<Link href="/admin/legislation" />}
                                                                    isActive={allActive}
                                                                    aria-current={allActive ? 'page' : undefined}
                                                                    className={activeItemClass}
                                                                    onClick={closeMobileSidebar}
                                                                >
                                                                    <span>Semua Dokumen PUU</span>
                                                                </SidebarMenuSubButton>
                                                            </SidebarMenuSubItem>
                                                            {legislationTypes.map((type) => {
                                                                const href = `/admin/legislation?type_id=${type.id}`;
                                                                const active =
                                                                    currentPath === '/admin/legislation' &&
                                                                    currentTypeId === String(type.id);
                                                                return (
                                                                    <SidebarMenuSubItem key={type.id}>
                                                                        <SidebarMenuSubButton
                                                                            render={<Link href={href} />}
                                                                            isActive={active}
                                                                            aria-current={active ? 'page' : undefined}
                                                                            className={activeItemClass}
                                                                            onClick={closeMobileSidebar}
                                                                        >
                                                                            <span>
                                                                                {formatDocumentTypeName(type.name)}
                                                                            </span>
                                                                        </SidebarMenuSubButton>
                                                                    </SidebarMenuSubItem>
                                                                );
                                                            })}
                                                        </>
                                                    );
                                                })()}
                                            </SidebarMenuSub>
                                        </div>
                                    </div>
                                </SidebarMenuItem>
                            </div>
                        </Collapsible>
                    ) : (
                        <NavLink item={{ href: '/admin/legislation', label: 'Pembentukan PUU', icon: ScaleIcon }} />
                    )}

                    <Collapsible open={refOpen} onOpenChange={setRefOpen} className="group/ref">
                        <div className="t-acc" data-open={refOpen ? 'true' : 'false'}>
                            <SidebarMenuItem>
                                <CollapsibleTrigger
                                    render={<SidebarMenuButton tooltip="Data Referensi" className="t-acc-head" />}
                                >
                                    <DatabaseIcon />
                                    <span>Data Referensi</span>
                                    <AccordionChevron className="ml-auto" />
                                </CollapsibleTrigger>
                                <div className="t-acc-panel" inert={!refOpen ? true : undefined}>
                                    <div className="t-acc-panel-inner">
                                        <SidebarMenuSub>
                                            {referenceItems.map((sub) => {
                                                const active = isNavActive(sub.href, url);
                                                return (
                                                    <SidebarMenuSubItem key={sub.href}>
                                                        <SidebarMenuSubButton
                                                            render={<Link href={sub.href} />}
                                                            isActive={active}
                                                            aria-current={active ? 'page' : undefined}
                                                            className={activeItemClass}
                                                            onClick={closeMobileSidebar}
                                                        >
                                                            <span>{sub.label}</span>
                                                        </SidebarMenuSubButton>
                                                    </SidebarMenuSubItem>
                                                );
                                            })}
                                        </SidebarMenuSub>
                                    </div>
                                </div>
                            </SidebarMenuItem>
                        </div>
                    </Collapsible>
                </NavGroup>
                <NavGroup label="Konten situs" items={contentItems} />
                <NavGroup label="Administrasi" items={administrationItems} />

                <Collapsible open={portalOpen} onOpenChange={setPortalOpen} className="group/portal">
                    <div className="t-acc" data-open={portalOpen ? 'true' : 'false'}>
                        <SidebarGroup>
                            <SidebarGroupLabel
                                render={
                                    <CollapsibleTrigger className="t-acc-head flex w-full items-center justify-between transition-colors hover:text-sidebar-foreground" />
                                }
                            >
                                <span>Portal Publik</span>
                                <AccordionChevron className="[&_svg]:size-3.5" />
                            </SidebarGroupLabel>
                            <div className="t-acc-panel" inert={!portalOpen ? true : undefined}>
                                <div className="t-acc-panel-inner">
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
                                                            className={activeItemClass}
                                                            onClick={closeMobileSidebar}
                                                        >
                                                            <GlobeIcon />
                                                            <span>{item.label}</span>
                                                        </SidebarMenuButton>
                                                    </SidebarMenuItem>
                                                );
                                            })}
                                        </SidebarMenu>
                                    </SidebarGroupContent>
                                </div>
                            </div>
                        </SidebarGroup>
                    </div>
                </Collapsible>
            </SidebarContent>

            <SidebarFooter className="gap-2 p-2">
                <SidebarMenu>
                    <SidebarMenuItem>
                        <DropdownMenu>
                            <DropdownMenuTrigger
                                render={
                                    <SidebarMenuButton
                                        size="lg"
                                        tooltip={displayName}
                                        className="border border-sidebar-border data-popup-open:bg-sidebar-accent data-popup-open:text-sidebar-accent-foreground"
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
                                        <BrandLogo className="size-6 shrink-0" />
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
                                        <span>Pengaturan situs</span>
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

function AdminFlash() {
    const { flash } = usePage<SharedProps>();
    const toastMessage = typeof flash?.toast === 'string' ? flash.toast : null;
    const error = typeof flash?.error === 'string' ? flash.error : null;

    useEffect(() => {
        if (toastMessage) {
            toast.add({ description: toastMessage });
        }
        if (error) {
            toast.add({ type: 'error', description: error });
        }
    }, [toastMessage, error]);

    return null;
}

export function AdminLayout({ title, description, crumbs, actions, children }: AdminLayoutProps) {
    return (
        <TooltipProvider>
            <SidebarProvider className="admin-site">
                <Head title={`${title} · Admin JDIH`} />
                <a
                    href="#admin-content"
                    className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:m-2 focus:bg-background focus:px-3 focus:py-2 focus:text-sm"
                >
                    Lewati ke konten
                </a>
                <AdminSidebar />
                <SidebarInset className="min-w-0">
                    <AdminPageHeader title={title} description={description} crumbs={crumbs} actions={actions} />
                    <div id="admin-content" className="flex min-w-0 flex-1 flex-col gap-6 p-4 md:p-6">
                        <AdminFlash />
                        {children}
                    </div>
                </SidebarInset>
            </SidebarProvider>
            <Toaster />
        </TooltipProvider>
    );
}
