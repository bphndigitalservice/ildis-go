import { Link, usePage } from '@inertiajs/react';
import { MenuIcon } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import { Button } from '@/components/ui/button';
import { Toaster } from '@/components/ui/toast';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import {
    NavigationMenu,
    NavigationMenuContent,
    NavigationMenuItem,
    NavigationMenuLink,
    NavigationMenuList,
    NavigationMenuTrigger,
    navigationMenuTriggerStyle,
} from '@/components/ui/navigation-menu';
import { Separator } from '@/components/ui/separator';
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import { DOCUMENT_TYPES } from '@/lib/document-types';
import { plainText } from '@/lib/plain-text';
import type { SharedProps, SiteProps, VisitorProps } from '@/types/inertia';

interface Props {
    children: ReactNode;
}

interface NavLinkItem {
    readonly kind: 'link';
    readonly label: string;
    readonly href: string;
    readonly external?: boolean;
}

interface NavGroupItem {
    readonly kind: 'group';
    readonly label: string;
    readonly widthClass: string;
    readonly items: readonly Omit<NavLinkItem, 'kind'>[];
}

type NavEntry = NavLinkItem | NavGroupItem;

const navEntries: readonly NavEntry[] = [
    { kind: 'link', label: 'Beranda', href: '/' },
    {
        kind: 'group',
        label: 'Tentang Kami',
        widthClass: 'w-44',
        items: [{ label: 'Profil', href: '/profil' }],
    },
    {
        kind: 'group',
        label: 'Jenis Dokumen',
        widthClass: 'w-48',
        items: DOCUMENT_TYPES.map((type) => ({ label: type.label, href: type.path })),
    },
    { kind: 'link', label: 'Pembentukan PUU', href: '/pembentukan-puu' },
    { kind: 'link', label: 'Berita', href: '/berita' },
    {
        kind: 'group',
        label: 'Link Terkait',
        widthClass: 'w-44',
        items: [
            { label: 'JDIHN', href: 'https://jdihn.go.id/', external: true },
            { label: 'BPHN', href: 'https://bphn.go.id/', external: true },
        ],
    },
    { kind: 'link', label: 'Statistik', href: '/statistik' },
];

const footerLinks = [
    { href: '/dokumen', label: 'Dokumen' },
    { href: '/berita', label: 'Berita' },
    { href: '/statistik', label: 'Statistik' },
    { href: '/profil', label: 'Profil' },
    { href: '/masukan-masyarakat', label: 'Masukan Masyarakat' },
    { href: '/survey-kepuasan', label: 'Survei Kepuasan' },
] as const;

const emptySite: SiteProps = {
    instansi: '',
    alamat: '',
    telepon: '',
    email: '',
    logo: '',
};

const emptyVisitor: VisitorProps = {
    today: 0,
    week: 0,
    month: 0,
    year: 0,
};

export default function PublicLayout({ children }: Props) {
    const { props } = usePage<SharedProps>();
    const site = props.site ?? emptySite;
    const visitor = props.visitor ?? emptyVisitor;
    const siteName = plainText(site.instansi) || props.name || 'JDIH';
    const address = plainText(site.alamat);
    const phone = plainText(site.telepon);
    const email = plainText(site.email);
    const logoUrl = site.logo.trim();
    const [menuOpen, setMenuOpen] = useState(false);
    const [failedLogoUrl, setFailedLogoUrl] = useState<string | null>(null);

    const closeMenu = () => setMenuOpen(false);

    return (
        <div className="flex min-h-screen flex-col bg-background text-foreground">
            <header className="fixed inset-x-0 top-0 z-40 border-b border-border bg-background">
                <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4">
                    <Link href="/" className="flex min-w-0 items-center gap-2">
                        {logoUrl && failedLogoUrl !== logoUrl ? (
                            <img
                                src={logoUrl}
                                alt=""
                                className="h-8 w-auto shrink-0"
                                onError={() => setFailedLogoUrl(logoUrl)}
                            />
                        ) : null}
                        <span className="truncate text-base font-semibold tracking-tight">{siteName}</span>
                    </Link>

                    <NavigationMenu className="hidden max-w-none flex-1 justify-end lg:flex">
                        <NavigationMenuList className="flex-wrap justify-end">
                            {navEntries.map((entry) =>
                                entry.kind === 'link' ? (
                                    <NavigationMenuItem key={entry.href}>
                                        <NavigationMenuLink
                                            render={<Link href={entry.href} />}
                                            className={navigationMenuTriggerStyle()}
                                        >
                                            {entry.label}
                                        </NavigationMenuLink>
                                    </NavigationMenuItem>
                                ) : (
                                    <NavigationMenuItem key={entry.label}>
                                        <NavigationMenuTrigger>{entry.label}</NavigationMenuTrigger>
                                        <NavigationMenuContent>
                                            <ul className={`grid ${entry.widthClass} gap-1`}>
                                                {entry.items.map((item) => (
                                                    <li key={item.href}>
                                                        <NavigationMenuLink
                                                            render={
                                                                item.external ? (
                                                                    <a
                                                                        href={item.href}
                                                                        target="_blank"
                                                                        rel="noreferrer"
                                                                    />
                                                                ) : (
                                                                    <Link href={item.href} />
                                                                )
                                                            }
                                                        >
                                                            {item.label}
                                                        </NavigationMenuLink>
                                                    </li>
                                                ))}
                                            </ul>
                                        </NavigationMenuContent>
                                    </NavigationMenuItem>
                                ),
                            )}
                        </NavigationMenuList>
                    </NavigationMenu>

                    <Sheet open={menuOpen} onOpenChange={setMenuOpen}>
                        <SheetTrigger
                            render={<Button variant="ghost" size="icon" className="lg:hidden" aria-label="Buka menu" />}
                        >
                            <MenuIcon />
                        </SheetTrigger>
                        <SheetContent side="right" className="overflow-y-auto">
                            <SheetHeader>
                                <SheetTitle>Menu</SheetTitle>
                            </SheetHeader>
                            <nav className="flex flex-col gap-1 px-4 pb-4">
                                {navEntries.map((entry) =>
                                    entry.kind === 'link' ? (
                                        <MobileNavLink key={entry.href} item={entry} onNavigate={closeMenu} />
                                    ) : (
                                        <MobileGroup key={entry.label} label={entry.label}>
                                            {entry.items.map((item) => (
                                                <MobileNavLink key={item.href} item={item} onNavigate={closeMenu} />
                                            ))}
                                        </MobileGroup>
                                    ),
                                )}
                            </nav>
                        </SheetContent>
                    </Sheet>
                </div>
            </header>

            <main className="mx-auto w-full max-w-6xl flex-1 px-4 pt-24 pb-8">{children}</main>

            <footer className="mt-auto border-t border-border bg-muted/40">
                <div className="mx-auto grid max-w-6xl gap-8 px-4 py-8 md:grid-cols-3">
                    <section className="flex flex-col gap-2">
                        <h2 className="text-sm font-semibold">{siteName}</h2>
                        {address ? (
                            <p className="text-sm whitespace-pre-line text-muted-foreground">{address}</p>
                        ) : null}
                        {phone ? <p className="text-sm text-muted-foreground">{phone}</p> : null}
                        {email ? <p className="text-sm text-muted-foreground">{email}</p> : null}
                    </section>

                    <section className="flex flex-col gap-2">
                        <h2 className="text-sm font-semibold">Tautan</h2>
                        <nav className="flex flex-col gap-1">
                            {footerLinks.map((item) => (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    className="text-sm text-muted-foreground hover:text-foreground"
                                >
                                    {item.label}
                                </Link>
                            ))}
                        </nav>
                    </section>

                    <section className="flex flex-col gap-2">
                        <h2 className="text-sm font-semibold">Pengunjung</h2>
                        <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                            <VisitorStat label="Hari ini" value={visitor.today} />
                            <VisitorStat label="Minggu ini" value={visitor.week} />
                            <VisitorStat label="Bulan ini" value={visitor.month} />
                            <VisitorStat label="Tahun ini" value={visitor.year} />
                        </dl>
                    </section>
                </div>
                <Separator />
                <p className="mx-auto max-w-6xl px-4 py-4 text-sm text-muted-foreground">{siteName}</p>
            </footer>
            <Toaster />
        </div>
    );
}

function MobileNavLink({ item, onNavigate }: { item: Omit<NavLinkItem, 'kind'>; onNavigate: () => void }) {
    if (item.external) {
        return (
            <a
                href={item.href}
                target="_blank"
                rel="noreferrer"
                className="rounded-lg px-3 py-2 text-sm hover:bg-muted"
                onClick={onNavigate}
            >
                {item.label}
            </a>
        );
    }

    return (
        <Link href={item.href} onClick={onNavigate} className="rounded-lg px-3 py-2 text-sm hover:bg-muted">
            {item.label}
        </Link>
    );
}

function MobileGroup({ label, children }: { label: string; children: ReactNode }) {
    return (
        <Collapsible defaultOpen className="flex flex-col gap-1">
            <CollapsibleTrigger render={<Button variant="ghost" className="w-full justify-between px-3" />}>
                {label}
            </CollapsibleTrigger>
            <CollapsibleContent className="flex flex-col gap-1 pl-3">{children}</CollapsibleContent>
        </Collapsible>
    );
}

function VisitorStat({ label, value }: { label: string; value: number }) {
    return (
        <div className="flex flex-col gap-0.5">
            <dt className="text-muted-foreground">{label}</dt>
            <dd className="font-medium">{value}</dd>
        </div>
    );
}
