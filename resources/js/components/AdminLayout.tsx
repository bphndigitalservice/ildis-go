import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    BarChart3Icon,
    DatabaseIcon,
    FileTextIcon,
    LayoutDashboardIcon,
    LogOutIcon,
    NewspaperIcon,
    ScaleIcon,
    UsersIcon,
} from 'lucide-react';
import type { ReactNode } from 'react';

import { Separator } from '@/components/ui/separator';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupContent,
    SidebarHeader,
    SidebarInset,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarProvider,
    SidebarRail,
    SidebarTrigger,
    useSidebar,
} from '@/components/ui/sidebar';
import { TooltipProvider } from '@/components/ui/tooltip';

interface AdminLayoutProps {
    title: string;
    children: ReactNode;
}

interface PageProps {
    auth?: {
        user?: {
            id: number;
            username: string;
            name: string;
        } | null;
    };
    [key: string]: unknown;
}

const navItems = [
    { href: '/admin', label: 'Dashboard', icon: LayoutDashboardIcon },
    { href: '/admin/documents', label: 'Dokumen Hukum', icon: FileTextIcon },
    { href: '/admin/legislation', label: 'Pembentukan PUU', icon: ScaleIcon },
    { href: '/admin/reference', label: 'Data Referensi', icon: DatabaseIcon },
    { href: '/admin/cms', label: 'CMS & Berita', icon: NewspaperIcon },
    { href: '/admin/users', label: 'Pengguna & RBAC', icon: UsersIcon },
    { href: '/admin/reports', label: 'Laporan & Feed', icon: BarChart3Icon },
] as const;

function isNavActive(href: string, url: string) {
    const path = url.split('?')[0];
    if (href === '/admin') {
        return path === '/admin';
    }
    return path === href || path.startsWith(`${href}/`);
}

function AdminSidebar() {
    const { props, url } = usePage<PageProps>();
    const user = props.auth?.user;
    const { isMobile, setOpenMobile } = useSidebar();

    function closeMobileSidebar() {
        if (isMobile) {
            setOpenMobile(false);
        }
    }

    return (
        <Sidebar collapsible="offcanvas">
            <SidebarHeader>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton
                            size="lg"
                            render={<Link href="/admin" />}
                            tooltip="ILDIS Admin"
                            onClick={closeMobileSidebar}
                        >
                            <span className="flex size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                                IL
                            </span>
                            <span className="flex min-w-0 flex-col">
                                <span className="truncate font-semibold">ILDIS Admin</span>
                                <span className="truncate text-xs text-muted-foreground">Manajemen JDIH</span>
                            </span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarHeader>

            <SidebarContent>
                <SidebarGroup>
                    <SidebarGroupContent>
                        <SidebarMenu>
                            {navItems.map((item) => {
                                const Icon = item.icon;
                                return (
                                    <SidebarMenuItem key={item.href}>
                                        <SidebarMenuButton
                                            render={<Link href={item.href} />}
                                            isActive={isNavActive(item.href, url)}
                                            tooltip={item.label}
                                            onClick={closeMobileSidebar}
                                        >
                                            <Icon />
                                            <span>{item.label}</span>
                                        </SidebarMenuButton>
                                    </SidebarMenuItem>
                                );
                            })}
                        </SidebarMenu>
                    </SidebarGroupContent>
                </SidebarGroup>
            </SidebarContent>

            <SidebarFooter>
                {user ? (
                    <div className="flex flex-col gap-0.5 px-2 py-1">
                        <div className="truncate text-sm font-medium">{user.name}</div>
                        <div className="truncate text-xs text-muted-foreground">@{user.username}</div>
                    </div>
                ) : null}
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton
                            render={<Link href="/" />}
                            tooltip="Lihat Situs"
                            onClick={closeMobileSidebar}
                        >
                            <span>Lihat Situs</span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                    <SidebarMenuItem>
                        <SidebarMenuButton
                            tooltip="Keluar"
                            onClick={() => {
                                closeMobileSidebar();
                                router.post('/logout');
                            }}
                        >
                            <LogOutIcon />
                            <span>Keluar</span>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarFooter>
            <SidebarRail />
        </Sidebar>
    );
}

export function AdminLayout({ title, children }: AdminLayoutProps) {
    return (
        <TooltipProvider>
            <SidebarProvider>
                <Head title={`${title} · Admin JDIH`} />
                <AdminSidebar />
                <SidebarInset>
                    <header className="flex h-14 shrink-0 items-center gap-2 border-b px-4">
                        <SidebarTrigger />
                        <Separator orientation="vertical" className="h-4" />
                        <h1 className="truncate text-base font-semibold">{title}</h1>
                    </header>
                    <div className="flex flex-1 flex-col gap-6 p-4 md:p-6">{children}</div>
                </SidebarInset>
            </SidebarProvider>
        </TooltipProvider>
    );
}
