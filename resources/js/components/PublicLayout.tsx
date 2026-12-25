import { Link, usePage } from '@inertiajs/react';
import { MenuIcon } from 'lucide-react';
import { useState, type ReactNode } from 'react';

import { Button } from '@/components/ui/button';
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

interface SiteProps {
    instansi: string;
    alamat: string;
    telepon: string;
    email: string;
    logo: string;
}

interface VisitorProps {
    today: number;
    week: number;
    month: number;
    year: number;
}

interface SharedProps {
    name?: string;
    site?: SiteProps;
    visitor?: VisitorProps;
    [key: string]: unknown;
}

interface Props {
    children: ReactNode;
}

const documentLinks = [
    { href: '/peraturan', label: 'Peraturan' },
    { href: '/monografi', label: 'Monografi' },
    { href: '/artikel', label: 'Artikel' },
    { href: '/putusan', label: 'Putusan' },
] as const;

const relatedLinks = [
    { href: 'https://jdihn.go.id/', label: 'JDIHN' },
    { href: 'https://bphn.go.id/', label: 'BPHN' },
] as const;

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
    const [logoFailed, setLogoFailed] = useState(false);

    return (
        <div className="flex min-h-screen flex-col bg-background text-foreground">
            <header className="fixed inset-x-0 top-0 z-40 border-b border-border bg-background">
                <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4">
                    <Link href="/" className="flex min-w-0 items-center gap-2">
                        {logoUrl && !logoFailed ? (
                            <img
                                src={logoUrl}
                                alt=""
                                className="h-8 w-auto shrink-0"
                                onError={() => setLogoFailed(true)}
                            />
                        ) : null}
                        <span className="truncate text-base font-semibold tracking-tight">{siteName}</span>
                    </Link>

                    <NavigationMenu className="hidden max-w-none flex-1 justify-end lg:flex">
                        <NavigationMenuList className="flex-wrap justify-end">
                            <NavigationMenuItem>
                                <NavigationMenuLink render={<Link href="/" />} className={navigationMenuTriggerStyle()}>
                                    Beranda
                                </NavigationMenuLink>
                            </NavigationMenuItem>

                            <NavigationMenuItem>
                                <NavigationMenuTrigger>Tentang Kami</NavigationMenuTrigger>
                                <NavigationMenuContent>
                                    <ul className="grid w-44 gap-1">
                                        <li>
                                            <NavigationMenuLink render={<Link href="/profil" />}>
                                                Profil
                                            </NavigationMenuLink>
                                        </li>
                                    </ul>
                                </NavigationMenuContent>
                            </NavigationMenuItem>

                            <NavigationMenuItem>
                                <NavigationMenuTrigger>Jenis Dokumen</NavigationMenuTrigger>
                                <NavigationMenuContent>
                                    <ul className="grid w-48 gap-1">
                                        {documentLinks.map((item) => (
                                            <li key={item.href}>
                                                <NavigationMenuLink render={<Link href={item.href} />}>
                                                    {item.label}
                                                </NavigationMenuLink>
                                            </li>
                                        ))}
                                    </ul>
                                </NavigationMenuContent>
                            </NavigationMenuItem>

                            <NavigationMenuItem>
                                <NavigationMenuLink
                                    render={<Link href="/pembentukan-puu" />}
                                    className={navigationMenuTriggerStyle()}
                                >
                                    Pembentukan PUU
                                </NavigationMenuLink>
                            </NavigationMenuItem>

                            <NavigationMenuItem>
                                <NavigationMenuLink
                                    render={<Link href="/berita" />}
                                    className={navigationMenuTriggerStyle()}
                                >
                                    Berita
                                </NavigationMenuLink>
                            </NavigationMenuItem>

                            <NavigationMenuItem>
                                <NavigationMenuTrigger>Link Terkait</NavigationMenuTrigger>
                                <NavigationMenuContent>
                                    <ul className="grid w-44 gap-1">
                                        {relatedLinks.map((item) => (
                                            <li key={item.href}>
                                                <NavigationMenuLink
                                                    render={<a href={item.href} target="_blank" rel="noreferrer" />}
                                                >
                                                    {item.label}
                                                </NavigationMenuLink>
                                            </li>
                                        ))}
                                    </ul>
                                </NavigationMenuContent>
                            </NavigationMenuItem>

                            <NavigationMenuItem>
                                <NavigationMenuLink
                                    render={<Link href="/statistik" />}
                                    className={navigationMenuTriggerStyle()}
                                >
                                    Statistik
                                </NavigationMenuLink>
                            </NavigationMenuItem>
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
                                <MobileLink href="/" onNavigate={() => setMenuOpen(false)}>
                                    Beranda
                                </MobileLink>

                                <MobileGroup label="Tentang Kami">
                                    <MobileLink href="/profil" onNavigate={() => setMenuOpen(false)}>
                                        Profil
                                    </MobileLink>
                                </MobileGroup>

                                <MobileGroup label="Jenis Dokumen">
                                    {documentLinks.map((item) => (
                                        <MobileLink
                                            key={item.href}
                                            href={item.href}
                                            onNavigate={() => setMenuOpen(false)}
                                        >
                                            {item.label}
                                        </MobileLink>
                                    ))}
                                </MobileGroup>

                                <MobileLink href="/pembentukan-puu" onNavigate={() => setMenuOpen(false)}>
                                    Pembentukan PUU
                                </MobileLink>
                                <MobileLink href="/berita" onNavigate={() => setMenuOpen(false)}>
                                    Berita
                                </MobileLink>

                                <MobileGroup label="Link Terkait">
                                    {relatedLinks.map((item) => (
                                        <a
                                            key={item.href}
                                            href={item.href}
                                            target="_blank"
                                            rel="noreferrer"
                                            className="rounded-lg px-3 py-2 text-sm hover:bg-muted"
                                            onClick={() => setMenuOpen(false)}
                                        >
                                            {item.label}
                                        </a>
                                    ))}
                                </MobileGroup>

                                <MobileLink href="/statistik" onNavigate={() => setMenuOpen(false)}>
                                    Statistik
                                </MobileLink>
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
                        {address ? <p className="text-sm text-muted-foreground">{address}</p> : null}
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
        </div>
    );
}

function MobileLink({ href, onNavigate, children }: { href: string; onNavigate: () => void; children: ReactNode }) {
    return (
        <Link href={href} onClick={onNavigate} className="rounded-lg px-3 py-2 text-sm hover:bg-muted">
            {children}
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

function plainText(value: string) {
    return value
        .replace(/<[^>]+>/g, ' ')
        .replace(/&nbsp;/g, ' ')
        .replace(/\s+/g, ' ')
        .trim();
}

function VisitorStat({ label, value }: { label: string; value: number }) {
    return (
        <div className="flex flex-col gap-0.5">
            <dt className="text-muted-foreground">{label}</dt>
            <dd className="font-medium">{value}</dd>
        </div>
    );
}
