import { Link } from '@inertiajs/react';
import { ArrowLeftIcon, ArrowRightIcon, DownloadIcon, EyeIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from '@/components/ui/empty';
import { cmsHtml, looksLikeHtml } from '@/lib/cms-html';
import { plainText } from '@/lib/plain-text';
import { cn } from '@/lib/utils';

export function PublicContainer({ className, children }: { className?: string; children: ReactNode }) {
    return <div className={cn('mx-auto w-full max-w-6xl px-4 lg:px-6', className)}>{children}</div>;
}

export function PublicPageHeader({
    title,
    description,
    back,
    children,
}: {
    title: string;
    description?: ReactNode;
    back?: { href: string; label: string };
    children?: ReactNode;
}) {
    return (
        <div className="beams border-b border-border bg-background">
            <PublicContainer className="flex flex-col gap-4 py-10 md:py-14">
                {back ? (
                    <Link
                        href={back.href}
                        className="-my-2 inline-flex min-h-11 w-fit items-center gap-2 text-sm text-muted-foreground transition-colors hover:text-foreground"
                    >
                        <ArrowLeftIcon className="size-4" aria-hidden="true" />
                        {back.label}
                    </Link>
                ) : null}
                <h1 className="max-w-4xl text-3xl leading-tight font-medium tracking-tighter break-words md:text-4xl">
                    {title}
                </h1>
                {description ? (
                    <p className="max-w-2xl text-base leading-relaxed text-muted-foreground">{description}</p>
                ) : null}
                {children}
            </PublicContainer>
        </div>
    );
}

export function PublicPageBody({ className, children }: { className?: string; children: ReactNode }) {
    return <PublicContainer className={cn('py-10 md:py-14', className)}>{children}</PublicContainer>;
}

export function RecordList({ className, children }: { className?: string; children: ReactNode }) {
    return (
        <ul className={cn('flex flex-col divide-y divide-border border border-border bg-background', className)}>
            {children}
        </ul>
    );
}

export function RecordRow({
    href,
    title,
    meta,
    children,
}: {
    href: string;
    title: string;
    meta?: ReactNode;
    children?: ReactNode;
}) {
    return (
        <li>
            <Link
                href={href}
                className="group flex min-h-16 items-center justify-between gap-6 px-5 py-4 transition-colors hover:bg-muted/60 focus-visible:bg-muted/60 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset"
            >
                <span className="flex min-w-0 flex-col gap-1.5">
                    {meta ? <span className="text-xs text-muted-foreground">{meta}</span> : null}
                    <span className="text-base leading-snug font-medium break-words text-foreground underline-offset-4 group-hover:underline">
                        {title}
                    </span>
                    {children}
                </span>
                <ArrowRightIcon
                    className="size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:text-foreground motion-reduce:transition-none"
                    aria-hidden="true"
                />
            </Link>
        </li>
    );
}

export function DocumentStats({
    views = 0,
    downloads = 0,
    className,
}: {
    views?: number;
    downloads?: number;
    className?: string;
}) {
    return (
        <span
            className={cn(
                'inline-flex flex-wrap items-center gap-3 text-xs text-muted-foreground tabular-nums',
                className,
            )}
        >
            <span className="inline-flex items-center gap-1" title={`${views.toLocaleString('id-ID')} dilihat`}>
                <EyeIcon className="size-3.5 shrink-0" aria-hidden="true" />
                <span>{views.toLocaleString('id-ID')}</span>
                <span className="sr-only">dilihat</span>
            </span>
            <span className="inline-flex items-center gap-1" title={`${downloads.toLocaleString('id-ID')} diunduh`}>
                <DownloadIcon className="size-3.5 shrink-0" aria-hidden="true" />
                <span>{downloads.toLocaleString('id-ID')}</span>
                <span className="sr-only">diunduh</span>
            </span>
        </span>
    );
}

export function PublicEmpty({
    title,
    description,
    children,
}: {
    title: string;
    description: string;
    children?: ReactNode;
}) {
    return (
        <Empty className="border border-border px-6 py-12">
            <EmptyHeader>
                <EmptyTitle className="text-base">{title}</EmptyTitle>
                <EmptyDescription className="text-sm">{description}</EmptyDescription>
            </EmptyHeader>
            {children ? <EmptyContent>{children}</EmptyContent> : null}
        </Empty>
    );
}

type Block = { readonly type: 'text'; readonly text: string } | { readonly type: 'list'; readonly items: string[] };

function toBlocks(html: string): Block[] {
    const blocks: Block[] = [];
    let openBullet = false;

    for (const line of plainText(html).split('\n')) {
        const text = line.trim();
        if (text === '') {
            continue;
        }
        const last = blocks.at(-1);
        if (text.startsWith('•')) {
            const item = text.slice(1).trim();
            openBullet = item === '';
            if (item === '') {
                continue;
            }
            if (last?.type === 'list') {
                last.items.push(item);
            } else {
                blocks.push({ type: 'list', items: [item] });
            }
        } else if (openBullet) {
            openBullet = false;
            if (last?.type === 'list') {
                last.items.push(text);
            } else {
                blocks.push({ type: 'list', items: [text] });
            }
        } else {
            blocks.push({ type: 'text', text });
        }
    }

    return blocks;
}

const richTextClass =
    'flex max-w-[70ch] flex-col gap-4 text-base leading-relaxed break-words [&_a]:underline [&_a]:underline-offset-4 [&_a]:focus-visible:ring-2 [&_a]:focus-visible:ring-ring [&_a]:focus-visible:outline-hidden [&_b]:font-medium [&_blockquote]:border-l-2 [&_blockquote]:border-border [&_blockquote]:pl-4 [&_em]:italic [&_h2]:text-xl [&_h2]:font-medium [&_h2]:tracking-tight [&_h3]:text-lg [&_h3]:font-medium [&_h4]:font-medium [&_i]:italic [&_li>ol]:mt-2 [&_li>ul]:mt-2 [&_ol]:flex [&_ol]:list-decimal [&_ol]:flex-col [&_ol]:gap-2 [&_ol]:pl-5 [&_ol]:marker:text-muted-foreground [&_ol[type=A]]:list-[upper-alpha] [&_ol[type=I]]:list-[upper-roman] [&_ol[type=a]]:list-[lower-alpha] [&_ol[type=i]]:list-[lower-roman] [&_p]:m-0 [&_s]:line-through [&_strike]:line-through [&_strong]:font-medium [&_u]:underline [&_ul]:flex [&_ul]:list-disc [&_ul]:flex-col [&_ul]:gap-2 [&_ul]:pl-5 [&_ul]:marker:text-muted-foreground';

/** Renders CMS HTML, keeping headings, emphasis, lists, and safe links. */
export function RichText({ html, className }: { html: string; className?: string }) {
    if (looksLikeHtml(html)) {
        return <div className={cn(richTextClass, className)}>{cmsHtml(html)}</div>;
    }

    return (
        <div className={cn('flex max-w-[70ch] flex-col gap-4 text-base leading-relaxed break-words', className)}>
            {toBlocks(html).map((block, index) =>
                block.type === 'list' ? (
                    <ul key={index} className="flex list-disc flex-col gap-2 pl-5 marker:text-muted-foreground">
                        {block.items.map((item, itemIndex) => (
                            <li key={itemIndex}>{item}</li>
                        ))}
                    </ul>
                ) : (
                    <p key={index}>{block.text}</p>
                ),
            )}
        </div>
    );
}
