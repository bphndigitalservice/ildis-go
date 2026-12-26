import { PauseIcon, PlayIcon } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { Button } from '@/components/ui/button';
import type { HeroBeamsScene } from '@/lib/hero-beams';
import { cn } from '@/lib/utils';

/** Animated backdrop. The parent must be `relative isolate overflow-hidden`. */
export function HeroBeams() {
    const containerRef = useRef<HTMLDivElement>(null);
    const [scene, setScene] = useState<HeroBeamsScene | null>(null);
    const [paused, setPaused] = useState(false);

    useEffect(() => {
        let cancelled = false;
        let created: HeroBeamsScene | null = null;

        async function start() {
            try {
                const { createHeroBeams } = await import('@/lib/hero-beams');
                if (cancelled || !containerRef.current) {
                    return;
                }
                created = createHeroBeams(containerRef.current);
                setScene(created);
            } catch {
                // Without WebGL the CSS gradient behind the canvas stays visible.
            }
        }

        void start();

        return () => {
            cancelled = true;
            created?.dispose();
            setScene(null);
            setPaused(false);
        };
    }, []);

    function togglePaused() {
        scene?.setPaused(!paused);
        setPaused(!paused);
    }

    return (
        <>
            <div
                aria-hidden="true"
                className="pointer-events-none absolute inset-0 -z-10 bg-[linear-gradient(135deg,#fff_15%,#b9dbf0_45%,#fff_60%,#f9dfb3_80%,#fff)] dark:bg-[linear-gradient(135deg,#000_15%,#06304d_45%,#000_60%,#4a3210_80%,#000)]"
            >
                <div
                    ref={containerRef}
                    className={cn(
                        'size-full transition-opacity duration-700 motion-reduce:transition-none',
                        scene ? 'opacity-100' : 'opacity-0',
                    )}
                />
            </div>
            {scene ? (
                <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    aria-label={paused ? 'Putar animasi latar' : 'Jeda animasi latar'}
                    onClick={togglePaused}
                    className="absolute right-1 bottom-0.5 size-11 motion-reduce:hidden"
                >
                    {paused ? <PlayIcon aria-hidden="true" /> : <PauseIcon aria-hidden="true" />}
                </Button>
            ) : null}
        </>
    );
}
