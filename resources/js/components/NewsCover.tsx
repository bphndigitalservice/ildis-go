import { useState } from 'react';

import { LazyImage } from '@/components/LazyImage';
import { cn } from '@/lib/utils';

export interface NewsCoverPayload {
    has_cover: boolean;
    url?: string;
    thumb_url?: string;
    blurhash?: string | null;
}

export interface NewsCoverItem {
    id: number;
    title: string;
    slug?: string | null;
    cover?: NewsCoverPayload | null;
}

export function newsPath(item: Pick<NewsCoverItem, 'id' | 'slug'>) {
    return `/berita/${item.slug || item.id}`;
}

/** The uploaded cover, or the title over the site's beams when there is none. */
export function NewsCover({ item, className }: { item: NewsCoverItem; className?: string }) {
    const [failed, setFailed] = useState(false);
    const src = item.cover?.thumb_url || item.cover?.url;

    return (
        <div className={cn('overflow-hidden', className)} aria-hidden="true">
            {item.cover?.has_cover && src && !failed ? (
                <LazyImage
                    src={src}
                    alt=""
                    blurhash={item.cover.blurhash}
                    className="size-full object-cover"
                    onError={() => setFailed(true)}
                />
            ) : (
                <div
                    className={cn(
                        'beams flex size-full items-center border-l border-border bg-background p-6',
                        item.id % 2 === 0 && 'beams-fan',
                    )}
                >
                    <span className="line-clamp-3 text-lg leading-snug font-medium tracking-tight text-balance">
                        {item.title}
                    </span>
                </div>
            )}
        </div>
    );
}
