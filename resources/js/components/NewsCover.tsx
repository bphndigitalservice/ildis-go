import { useState } from 'react';

import { cn } from '@/lib/utils';

export interface NewsCoverItem {
    id: number;
    title: string;
    slug?: string | null;
    image_path?: string | null;
}

export function newsPath(item: Pick<NewsCoverItem, 'id' | 'slug'>) {
    return `/berita/${item.slug || item.id}`;
}

/** The uploaded cover, or the title over the site's beams when there is none. */
export function NewsCover({ item, className }: { item: NewsCoverItem; className?: string }) {
    const [failed, setFailed] = useState(false);

    return (
        <div className={cn('overflow-hidden', className)} aria-hidden="true">
            {item.image_path && !failed ? (
                <img
                    src={`${newsPath(item)}/sampul`}
                    alt=""
                    loading="lazy"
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
