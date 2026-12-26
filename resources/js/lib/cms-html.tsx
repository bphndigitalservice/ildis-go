import { Fragment, type ReactNode } from 'react';

const allowedTags = new Set([
    'p',
    'br',
    'strong',
    'b',
    'em',
    'i',
    'u',
    's',
    'strike',
    'h2',
    'h3',
    'h4',
    'ul',
    'ol',
    'li',
    'a',
    'blockquote',
]);

const droppedTags = new Set(['script', 'style', 'iframe', 'object', 'embed', 'link', 'meta', 'noscript', 'template']);

const listTypes = new Set(['a', 'A', 'i', 'I', '1']);

/** Turns stored CMS HTML into React nodes, keeping only the tags the editor can produce. */
export function cmsHtml(html: string): ReactNode[] {
    if (typeof DOMParser === 'undefined') {
        return [];
    }
    const doc = new DOMParser().parseFromString(html, 'text/html');
    return renderChildren(doc.body, 'n');
}

export function looksLikeHtml(value: string): boolean {
    return /<[a-z][\s\S]*>/i.test(value);
}

function renderChildren(parent: ParentNode, prefix: string): ReactNode[] {
    const nodes: ReactNode[] = [];
    parent.childNodes.forEach((node, index) => {
        const rendered = renderNode(node, `${prefix}-${index}`);
        if (rendered !== null && rendered !== '') {
            nodes.push(rendered);
        }
    });
    return nodes;
}

function renderNode(node: Node, key: string): ReactNode {
    if (node.nodeType === Node.TEXT_NODE) {
        const text = node.textContent?.replace(/\s+/g, ' ') ?? '';
        return text.trim() === '' ? null : text;
    }
    if (node.nodeType !== Node.ELEMENT_NODE) {
        return null;
    }

    const element = node as HTMLElement;
    const tag = element.tagName.toLowerCase();
    if (droppedTags.has(tag)) {
        return null;
    }

    const children = renderChildren(element, key);
    if (!allowedTags.has(tag)) {
        return children.length > 0 ? <Fragment key={key}>{children}</Fragment> : null;
    }
    if (tag === 'br') {
        return <br key={key} />;
    }
    if (tag === 'a') {
        return renderLink(element, children, key);
    }
    if (children.length === 0 && tag !== 'li') {
        return null;
    }
    if (tag === 'ol') {
        const type = element.getAttribute('type');
        return (
            <ol key={key} type={type && listTypes.has(type) ? (type as 'a' | 'A' | 'i' | 'I' | '1') : undefined}>
                {children}
            </ol>
        );
    }

    return renderTag(tag === 'strike' ? 's' : tag, children, key);
}

function renderTag(tag: string, children: ReactNode[], key: string): ReactNode {
    switch (tag) {
        case 'p':
            return <p key={key}>{children}</p>;
        case 'strong':
        case 'b':
            return <strong key={key}>{children}</strong>;
        case 'em':
        case 'i':
            return <em key={key}>{children}</em>;
        case 'u':
            return <u key={key}>{children}</u>;
        case 's':
            return <s key={key}>{children}</s>;
        case 'h2':
            return <h2 key={key}>{children}</h2>;
        case 'h3':
            return <h3 key={key}>{children}</h3>;
        case 'h4':
            return <h4 key={key}>{children}</h4>;
        case 'ul':
            return <ul key={key}>{children}</ul>;
        case 'li':
            return <li key={key}>{children}</li>;
        case 'blockquote':
            return <blockquote key={key}>{children}</blockquote>;
        default:
            return <Fragment key={key}>{children}</Fragment>;
    }
}

function renderLink(element: HTMLElement, children: ReactNode[], key: string): ReactNode {
    const href = safeHref(element.getAttribute('href'));
    if (!href || children.length === 0) {
        return children.length > 0 ? <Fragment key={key}>{children}</Fragment> : null;
    }
    const external = /^https?:\/\//i.test(href);
    return (
        <a key={key} href={href} {...(external ? { target: '_blank', rel: 'noreferrer' } : {})}>
            {children}
        </a>
    );
}

function safeHref(raw: string | null): string | null {
    if (!raw) {
        return null;
    }
    const href = raw.trim();
    if (href === '' || href === '#') {
        return null;
    }
    let compact = '';
    for (let index = 0; index < href.length; index++) {
        const code = href.charCodeAt(index);
        if (code > 32 && code !== 127) {
            compact += href[index];
        }
    }
    compact = compact.toLowerCase();
    if (/^(javascript|data|vbscript):/.test(compact)) {
        return null;
    }
    if (href.startsWith('#') || href.startsWith('/') || href.startsWith('mailto:') || /^https?:\/\//i.test(href)) {
        return href;
    }
    return /^[a-z][a-z\d+.-]*:/i.test(href) ? null : href;
}
