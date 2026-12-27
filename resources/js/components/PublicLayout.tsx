import { Link, usePage } from '@inertiajs/react';
import { ArrowUpRightIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { BrandLogo, CustomLogo } from '@/components/BrandLogo';
import { PublicMobileMenu } from '@/components/PublicMobileMenu';
import { ThemeToggle } from '@/components/ThemeToggle';
import { Toaster } from '@/components/ui/toast';
import {
    NavigationMenu,
    NavigationMenuContent,
    NavigationMenuItem,
    NavigationMenuLink,
    NavigationMenuList,
    NavigationMenuTrigger,
    navigationMenuTriggerStyle,
} from '@/components/ui/navigation-menu';
import { plainText } from '@/lib/plain-text';
import { isCurrent, navEntries } from '@/lib/public-nav';
import { cn } from '@/lib/utils';
import type { SharedProps, SiteProps, VisitorProps } from '@/types/inertia';

interface Props {
    children: ReactNode;
}

const footerLinks = [
    { href: '/dokumen', label: 'Dokumen' },
    { href: '/berita', label: 'Berita' },
    { href: '/statistik', label: 'Statistik' },
    { href: '/tentang-kami', label: 'Tentang Kami' },
    { href: '/masukan-masyarakat', label: 'Masukan Masyarakat' },
    { href: '/survey-kepuasan', label: 'Survei Kepuasan' },
] as const;

const relatedLinks = [
    { href: 'https://jdihn.go.id/', label: 'JDIHN' },
    { href: 'https://bphn.go.id/', label: 'BPHN' },
] as const;

const footerLinkClass =
    'inline-flex min-h-9 w-fit items-center gap-1 text-sm text-muted-foreground transition-colors hover:text-foreground';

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

function navItemClass(active: boolean) {
    return cn(
        navigationMenuTriggerStyle(),
        'px-3 text-sm hover:bg-transparent hover:text-foreground focus:bg-transparent data-active:bg-transparent data-popup-open:bg-transparent data-popup-open:text-foreground data-popup-open:hover:bg-transparent',
        active
            ? 'text-foreground after:absolute after:inset-x-3 after:-bottom-3.5 after:h-0.5 after:bg-foreground'
            : 'text-muted-foreground',
    );
}

export default function PublicLayout({ children }: Props) {
    const { props, url } = usePage<SharedProps>();
    const path = url.split(/[?#]/)[0];
    const site = props.site ?? emptySite;
    const visitor = props.visitor ?? emptyVisitor;
    const siteName = plainText(site.instansi) || props.name || 'JDIH';
    const address = plainText(site.alamat);
    const phone = plainText(site.telepon);
    const email = plainText(site.email);
    const brand = (
        <>
            <BrandLogo alt="" width={32} height={32} className="size-8 shrink-0" />
            <CustomLogo src={site.logo} alt="" width={32} height={32} className="size-8 shrink-0" />
            <span className="truncate text-sm font-medium tracking-tight">{siteName}</span>
        </>
    );

    return (
        <div className="public-site flex min-h-dvh flex-col bg-background text-foreground">
            <a
                href="#konten"
                className="sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50 focus:bg-background focus:px-3 focus:py-2 focus:text-sm focus:ring-2 focus:ring-ring"
            >
                Lewati ke konten
            </a>
            <header className="fixed inset-x-0 top-0 z-40 border-b border-border bg-background">
                <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-6 px-4 lg:px-6">
                    <Link href="/" className="flex min-h-11 min-w-0 items-center gap-2.5">
                        {brand}
                    </Link>

                    <NavigationMenu className="hidden max-w-none flex-1 justify-end lg:flex">
                        <NavigationMenuList className="flex-wrap justify-end">
                            {navEntries.map((entry) =>
                                entry.kind === 'link' ? (
                                    <NavigationMenuItem key={entry.href}>
                                        <NavigationMenuLink
                                            render={<Link href={entry.href} />}
                                            active={isCurrent(entry.href, path)}
                                            className={navItemClass(isCurrent(entry.href, path))}
                                        >
                                            {entry.label}
                                        </NavigationMenuLink>
                                    </NavigationMenuItem>
                                ) : (
                                    <NavigationMenuItem key={entry.label}>
                                        <NavigationMenuTrigger
                                            className={navItemClass(
                                                entry.items.some((item) => isCurrent(item.href, path)),
                                            )}
                                        >
                                            {entry.label}
                                        </NavigationMenuTrigger>
                                        <NavigationMenuContent>
                                            <ul className={`grid ${entry.widthClass} gap-1`}>
                                                {entry.items.map((item) => (
                                                    <li key={item.href}>
                                                        <NavigationMenuLink
                                                            render={<Link href={item.href} />}
                                                            active={isCurrent(item.href, path)}
                                                            className="min-h-10 px-3 text-sm"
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

                    <div className="-mr-3 flex shrink-0 items-center lg:-ml-4">
                        <ThemeToggle />
                        <PublicMobileMenu path={path} brand={brand} />
                    </div>
                </div>
            </header>

            <main id="konten" className="flex-1 pt-16">
                {children}
            </main>

            <footer className="beams beams-fan border-t border-border bg-background">
                <div className="mx-auto grid max-w-6xl gap-10 px-4 py-12 sm:grid-cols-2 lg:grid-cols-[2fr_1fr_1fr_1.25fr] lg:px-6">
                    <section className="flex max-w-xs flex-col gap-4">
                        <div className="flex items-center gap-2.5">
                            <BrandLogo alt="" width={32} height={32} className="size-8 shrink-0" />
                            <CustomLogo src={site.logo} alt="" width={32} height={32} className="size-8 shrink-0" />
                            <p className="text-sm font-medium">{siteName}</p>
                        </div>
                        <address className="flex flex-col gap-2 text-sm leading-relaxed text-muted-foreground not-italic">
                            {address ? <span className="whitespace-pre-line">{address}</span> : null}
                            {phone ? <span>{phone}</span> : null}
                            {email ? (
                                <a href={`mailto:${email}`} className={footerLinkClass}>
                                    {email}
                                </a>
                            ) : null}
                        </address>
                    </section>

                    <FooterSection title="Tautan">
                        <nav aria-label="Tautan" className="flex flex-col">
                            {footerLinks.map((item) => (
                                <Link key={item.href} href={item.href} className={footerLinkClass}>
                                    {item.label}
                                </Link>
                            ))}
                        </nav>
                    </FooterSection>

                    <FooterSection title="Link Terkait">
                        <nav aria-label="Link terkait" className="flex flex-col">
                            {relatedLinks.map((item) => (
                                <a
                                    key={item.href}
                                    href={item.href}
                                    target="_blank"
                                    rel="noreferrer"
                                    className={footerLinkClass}
                                >
                                    {item.label}
                                    <ArrowUpRightIcon className="size-3.5" aria-hidden="true" />
                                </a>
                            ))}
                        </nav>
                    </FooterSection>

                    <FooterSection title="Pengunjung">
                        <dl className="flex flex-col divide-y divide-border text-sm">
                            <VisitorStat label="Hari ini" value={visitor.today} />
                            <VisitorStat label="Minggu ini" value={visitor.week} />
                            <VisitorStat label="Bulan ini" value={visitor.month} />
                            <VisitorStat label="Tahun ini" value={visitor.year} />
                        </dl>
                    </FooterSection>
                </div>
                <div className="border-t border-border">
                    <div className="mx-auto flex max-w-6xl flex-col gap-1 px-4 py-5 text-sm text-muted-foreground sm:flex-row sm:items-center sm:justify-between lg:px-6">
                        <p>
                            © {new Date().getFullYear()} {siteName}
                        </p>
                        <p className="flex flex-wrap items-center gap-x-1.5">
                            <span>
                                Dibangun dengan{' '}
                                <a
                                    href="https://ildis.bphn.go.id"
                                    target="_blank"
                                    rel="noreferrer"
                                    className="underline underline-offset-4 transition-colors hover:text-foreground"
                                >
                                    ILDIS
                                </a>{' '}
                                oleh Kementerian Hukum
                            </span>
                            {props.version ? (
                                <>
                                    <span aria-hidden="true">·</span>
                                    <span className="tabular-nums">{props.version}</span>
                                </>
                            ) : null}
                        </p>
                    </div>
                </div>
            </footer>
            <Toaster />
        </div>
    );
}

function FooterSection({ title, children }: { title: string; children: ReactNode }) {
    return (
        <section className="flex flex-col gap-3">
            <h2 className="text-sm font-medium">{title}</h2>
            {children}
        </section>
    );
}

function VisitorStat({ label, value }: { label: string; value: number }) {
    return (
        <div className="flex min-h-9 items-center justify-between gap-4">
            <dt className="text-muted-foreground">{label}</dt>
            <dd className="font-medium tabular-nums">{value.toLocaleString('id-ID')}</dd>
        </div>
    );
}
