import { decode } from 'blurhash';
import { useEffect, useRef, useState } from 'react';

import { cn } from '@/lib/utils';

const BLURHASH_SIZE = 32;

function fillsParent(className?: string) {
    return Boolean(className && /\bsize-full\b/.test(className));
}

function imageIsReady(img: HTMLImageElement | null) {
    return Boolean(img?.complete && img.naturalWidth > 0);
}

export function LazyImage({
    src,
    alt,
    blurhash,
    className,
    loading = 'lazy',
    onError,
}: {
    src: string;
    alt: string;
    blurhash?: string | null;
    className?: string;
    loading?: 'lazy' | 'eager';
    onError?: () => void;
}) {
    const canvasRef = useRef<HTMLCanvasElement>(null);
    const imgRef = useRef<HTMLImageElement>(null);
    const [loaded, setLoaded] = useState(false);
    const [failed, setFailed] = useState(false);
    const [hashFailed, setHashFailed] = useState(false);
    const showPlaceholder = Boolean(blurhash) && !hashFailed && !failed;
    const fill = fillsParent(className);
    const ready = loaded || failed;

    useEffect(() => {
        setHashFailed(false);
        setFailed(false);
        setLoaded(imageIsReady(imgRef.current));
    }, [src, blurhash]);

    useEffect(() => {
        if (!blurhash || ready || hashFailed) {
            return;
        }

        const canvas = canvasRef.current;
        const context = canvas?.getContext('2d');
        if (!canvas || !context) {
            return;
        }

        try {
            const pixels = decode(blurhash, BLURHASH_SIZE, BLURHASH_SIZE);
            const imageData = context.createImageData(BLURHASH_SIZE, BLURHASH_SIZE);
            imageData.data.set(pixels);
            context.putImageData(imageData, 0, 0);
        } catch {
            setHashFailed(true);
        }
    }, [blurhash, hashFailed, ready]);

    const image = (
        <img
            ref={imgRef}
            src={src}
            alt={alt}
            loading={loading}
            decoding="async"
            className={cn(className, showPlaceholder && !ready && 'opacity-0')}
            onLoad={() => setLoaded(true)}
            onError={() => {
                setFailed(true);
                onError?.();
            }}
        />
    );

    if (!showPlaceholder) {
        return image;
    }

    return (
        <span className={cn('relative block overflow-hidden', fill ? 'size-full' : 'max-w-full')}>
            {!ready ? (
                <canvas
                    ref={canvasRef}
                    width={BLURHASH_SIZE}
                    height={BLURHASH_SIZE}
                    aria-hidden="true"
                    className="absolute inset-0 size-full"
                />
            ) : null}
            {image}
        </span>
    );
}
