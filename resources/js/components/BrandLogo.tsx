import { useState } from 'react';

import { cn } from '@/lib/utils';

export const DEFAULT_LOGO_URL = '/logo.webp';

export function BrandLogo({
    src,
    alt = '',
    className,
    width,
    height,
}: {
    src?: string;
    alt?: string;
    className?: string;
    width?: number;
    height?: number;
}) {
    const preferred = src?.trim() ?? '';
    const [failedSrc, setFailedSrc] = useState<string | null>(null);
    const resolved = preferred !== '' && failedSrc !== preferred ? preferred : DEFAULT_LOGO_URL;

    return (
        <img
            src={resolved}
            alt={alt}
            width={width}
            height={height}
            className={cn('object-contain', className)}
            onError={() => {
                if (resolved !== DEFAULT_LOGO_URL) {
                    setFailedSrc(resolved);
                }
            }}
        />
    );
}

export function CustomLogo({
    src,
    alt = '',
    className,
    width,
    height,
}: {
    src?: string;
    alt?: string;
    className?: string;
    width?: number;
    height?: number;
}) {
    const preferred = src?.trim() ?? '';
    const [failedSrc, setFailedSrc] = useState<string | null>(null);
    if (!preferred || failedSrc === preferred) {
        return null;
    }

    return (
        <img
            src={preferred}
            alt={alt}
            width={width}
            height={height}
            className={cn('object-contain', className)}
            onError={() => setFailedSrc(preferred)}
        />
    );
}
