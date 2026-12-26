import { useEffect, useState } from 'react';

/** Returns the id of the last section whose top has passed the upper third of the viewport. */
export function useActiveSection(ids: readonly string[]): string | undefined {
    const [active, setActive] = useState(ids[0]);
    const key = ids.join(' ');

    useEffect(() => {
        const sectionIds = key.split(' ');

        function update() {
            const atBottom = window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2;
            if (atBottom && window.scrollY > 0) {
                setActive(sectionIds[sectionIds.length - 1]);
                return;
            }
            const line = window.innerHeight / 3;
            const passed = sectionIds.filter((id) => {
                const section = document.getElementById(id);
                return section !== null && section.getBoundingClientRect().top <= line;
            });
            setActive(passed[passed.length - 1] ?? sectionIds[0]);
        }

        update();
        window.addEventListener('scroll', update, { passive: true });
        window.addEventListener('resize', update);
        return () => {
            window.removeEventListener('scroll', update);
            window.removeEventListener('resize', update);
        };
    }, [key]);

    return active;
}
