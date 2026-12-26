import { type Editor, EditorContent, useEditor, useEditorState } from '@tiptap/react';
import StarterKit from '@tiptap/starter-kit';
import {
    BoldIcon,
    Heading2Icon,
    Heading3Icon,
    ItalicIcon,
    LinkIcon,
    ListIcon,
    ListOrderedIcon,
    type LucideIcon,
    Redo2Icon,
    StrikethroughIcon,
    UnderlineIcon,
    Undo2Icon,
} from 'lucide-react';
import { type ComponentProps, Fragment, type KeyboardEvent, useEffect, useRef, useState } from 'react';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Separator } from '@/components/ui/separator';
import { cn } from '@/lib/utils';

interface EditorField {
    id: string;
    labelledBy: string;
    describedBy?: string;
    invalid?: boolean;
}

interface Tool {
    label: string;
    icon: LucideIcon;
    pressed?: boolean;
    disabled?: boolean;
    run: () => void;
}

export function WysiwygEditor({
    id,
    labelledBy,
    describedBy,
    invalid,
    value,
    onChange,
}: EditorField & {
    value: string;
    onChange: (html: string) => void;
}) {
    const original = useRef({ value, html: '' });
    const editor = useEditor({
        immediatelyRender: false,
        extensions: [
            StarterKit.configure({
                heading: { levels: [2, 3, 4] },
                link: { openOnClick: false, autolink: true },
                // It would save an empty paragraph after every closing list.
                trailingNode: false,
            }),
        ],
        content: value,
        editorProps: {
            attributes: editorAttributes({ id, labelledBy, describedBy, invalid }),
        },
        onCreate: ({ editor: current }) => {
            original.current.html = current.getHTML();
        },
        onUpdate: ({ editor: current }) => {
            // Tiptap normalizes stored markup, so undoing every edit must hand back the stored value.
            const html = current.getHTML();
            onChange(html === original.current.html ? original.current.value : html);
        },
    });

    useEffect(() => {
        editor?.setOptions({
            editorProps: { attributes: editorAttributes({ id, labelledBy, describedBy, invalid }) },
        });
    }, [editor, id, labelledBy, describedBy, invalid]);

    return (
        <div
            className={cn(
                'overflow-hidden border border-input bg-transparent transition-colors focus-within:border-ring focus-within:ring-1 focus-within:ring-ring/50 dark:bg-input/30',
                invalid ? 'border-destructive ring-1 ring-destructive/20' : null,
            )}
        >
            {editor ? (
                <Toolbar editor={editor} controls={id} />
            ) : (
                <div className="h-23 border-b border-border md:h-9" aria-hidden />
            )}
            <EditorContent
                editor={editor}
                className={cn(
                    'min-h-32 max-w-none text-base leading-relaxed text-foreground md:text-sm',
                    '[&_.tiptap]:max-h-80 [&_.tiptap]:min-h-32 [&_.tiptap]:overflow-y-auto [&_.tiptap]:px-3 [&_.tiptap]:py-2 [&_.tiptap]:wrap-anywhere [&_.tiptap]:outline-none',
                    '[&_.tiptap>:first-child]:mt-0 [&_.tiptap>:last-child]:mb-0 [&_.tiptap_p]:my-2',
                    '[&_.tiptap_h2]:mt-4 [&_.tiptap_h2]:text-lg [&_.tiptap_h2]:font-medium',
                    '[&_.tiptap_h3]:mt-3 [&_.tiptap_h3]:text-base [&_.tiptap_h3]:font-medium [&_.tiptap_h4]:mt-3 [&_.tiptap_h4]:font-medium',
                    '[&_.tiptap_ul]:my-2 [&_.tiptap_ul]:list-disc [&_.tiptap_ul]:pl-5',
                    '[&_.tiptap_ol]:my-2 [&_.tiptap_ol]:list-decimal [&_.tiptap_ol]:pl-5',
                    '[&_.tiptap_a]:underline [&_.tiptap_a]:underline-offset-4',
                )}
            />
        </div>
    );
}

function Toolbar({ editor, controls }: { editor: Editor; controls: string }) {
    const marks = useEditorState({ editor, selector: ({ editor: current }) => activeMarks(current) });
    const [current, setCurrent] = useState('Tebal');
    const chain = () => editor.chain().focus();

    const groups: Tool[][] = [
        [
            { label: 'Tebal', icon: BoldIcon, pressed: marks.bold, run: () => chain().toggleBold().run() },
            { label: 'Miring', icon: ItalicIcon, pressed: marks.italic, run: () => chain().toggleItalic().run() },
            {
                label: 'Garis bawah',
                icon: UnderlineIcon,
                pressed: marks.underline,
                run: () => chain().toggleUnderline().run(),
            },
            { label: 'Coret', icon: StrikethroughIcon, pressed: marks.strike, run: () => chain().toggleStrike().run() },
        ],
        [
            {
                label: 'Judul',
                icon: Heading2Icon,
                pressed: marks.heading2,
                run: () => chain().toggleHeading({ level: 2 }).run(),
            },
            {
                label: 'Subjudul',
                icon: Heading3Icon,
                pressed: marks.heading3,
                run: () => chain().toggleHeading({ level: 3 }).run(),
            },
        ],
        [
            { label: 'Daftar', icon: ListIcon, pressed: marks.bulletList, run: () => chain().toggleBulletList().run() },
            {
                label: 'Daftar bernomor',
                icon: ListOrderedIcon,
                pressed: marks.orderedList,
                run: () => chain().toggleOrderedList().run(),
            },
        ],
    ];
    const history: Tool[] = [
        { label: 'Urungkan', icon: Undo2Icon, disabled: !marks.canUndo, run: () => chain().undo().run() },
        { label: 'Ulangi', icon: Redo2Icon, disabled: !marks.canRedo, run: () => chain().redo().run() },
    ];

    // A disabled button cannot hold the toolbar's only tab stop.
    const tabStop = history.some((tool) => tool.label === current && tool.disabled) ? 'Tebal' : current;

    const renderTool = ({ label, icon: Icon, pressed, disabled, run }: Tool) => (
        <ToolbarButton
            key={label}
            label={label}
            pressed={pressed}
            disabled={disabled}
            tabIndex={label === tabStop ? 0 : -1}
            onFocus={() => setCurrent(label)}
            onClick={run}
        >
            <Icon aria-hidden />
        </ToolbarButton>
    );

    return (
        <div
            role="toolbar"
            aria-label="Pemformatan teks"
            aria-controls={controls}
            onKeyDown={moveToolbarFocus}
            className="flex flex-wrap items-center gap-1 border-b border-border p-1"
        >
            {groups.map((tools) => (
                <Fragment key={tools[0].label}>
                    {tools.map(renderTool)}
                    <ToolbarSeparator />
                </Fragment>
            ))}
            <LinkTool
                editor={editor}
                active={marks.link}
                tabIndex={tabStop === 'Tautan' ? 0 : -1}
                onFocus={() => setCurrent('Tautan')}
            />
            <ToolbarSeparator />
            {history.map(renderTool)}
        </div>
    );
}

function LinkTool({
    editor,
    active,
    tabIndex,
    onFocus,
}: {
    editor: Editor;
    active: boolean;
    tabIndex: number;
    onFocus: () => void;
}) {
    const [open, setOpen] = useState(false);
    const [href, setHref] = useState('');
    const inputId = `${editor.instanceId}-link`;

    function changeOpen(next: boolean) {
        if (next) {
            const current: unknown = editor.getAttributes('link').href;
            setHref(typeof current === 'string' ? current : '');
        }
        setOpen(next);
    }

    function apply() {
        applyLink(editor, href);
        setOpen(false);
    }

    return (
        <Popover open={open} onOpenChange={changeOpen}>
            <PopoverTrigger
                render={
                    <ToolbarButton label="Tautan" pressed={active} tabIndex={tabIndex} onFocus={onFocus}>
                        <LinkIcon aria-hidden />
                    </ToolbarButton>
                }
            />
            <PopoverContent align="start" finalFocus={() => editor.view.dom}>
                <Label htmlFor={inputId}>Alamat tautan</Label>
                <Input
                    id={inputId}
                    inputMode="url"
                    autoComplete="off"
                    placeholder="https://jdih.go.id"
                    value={href}
                    className="h-11 text-base md:h-8 md:text-xs"
                    onChange={(event) => setHref(event.target.value)}
                    onKeyDown={(event) => {
                        // Enter would otherwise submit the form that owns this editor.
                        if (event.key === 'Enter' && !event.nativeEvent.isComposing) {
                            event.preventDefault();
                            apply();
                        }
                    }}
                />
                <div className="flex gap-2">
                    <Button type="button" className="h-11 md:h-8" onClick={apply}>
                        Terapkan
                    </Button>
                    {active ? (
                        <Button
                            type="button"
                            variant="outline"
                            className="h-11 md:h-8"
                            onClick={() => {
                                applyLink(editor, '');
                                setOpen(false);
                            }}
                        >
                            Hapus tautan
                        </Button>
                    ) : null}
                </div>
            </PopoverContent>
        </Popover>
    );
}

function ToolbarButton({
    label,
    pressed,
    ...props
}: Omit<ComponentProps<typeof Button>, 'aria-label'> & { label: string; pressed?: boolean }) {
    return (
        <Button
            {...props}
            type="button"
            variant={pressed ? 'secondary' : 'ghost'}
            size="icon-sm"
            className="size-10 md:size-7"
            title={label}
            aria-label={label}
            aria-pressed={pressed}
        />
    );
}

function ToolbarSeparator() {
    return <Separator orientation="vertical" className="mx-1 hidden h-5 md:block" />;
}

function moveToolbarFocus(event: KeyboardEvent<HTMLDivElement>) {
    const buttons = [...event.currentTarget.querySelectorAll<HTMLButtonElement>('button:not(:disabled)')];
    const index = buttons.findIndex((button) => button === event.target);
    if (index === -1) {
        return;
    }
    const last = buttons.length - 1;
    const targets: Record<string, number> = {
        ArrowRight: index === last ? 0 : index + 1,
        ArrowLeft: index === 0 ? last : index - 1,
        Home: 0,
        End: last,
    };
    const target = targets[event.key];
    if (target !== undefined) {
        event.preventDefault();
        buttons[target].focus();
    }
}

function editorAttributes({ id, labelledBy, describedBy, invalid }: EditorField): Record<string, string> {
    return {
        id,
        role: 'textbox',
        'aria-multiline': 'true',
        'aria-labelledby': labelledBy,
        'aria-invalid': invalid ? 'true' : 'false',
        ...(describedBy ? { 'aria-describedby': describedBy } : {}),
    };
}

function activeMarks(editor: Editor) {
    return {
        bold: editor.isActive('bold'),
        italic: editor.isActive('italic'),
        underline: editor.isActive('underline'),
        strike: editor.isActive('strike'),
        heading2: editor.isActive('heading', { level: 2 }),
        heading3: editor.isActive('heading', { level: 3 }),
        bulletList: editor.isActive('bulletList'),
        orderedList: editor.isActive('orderedList'),
        link: editor.isActive('link'),
        canUndo: editor.can().undo(),
        canRedo: editor.can().redo(),
    };
}

function applyLink(editor: Editor, input: string) {
    const address = input.trim();
    if (address === '') {
        editor.chain().focus().extendMarkRange('link').unsetLink().run();
        return;
    }

    const href = /^([a-z][a-z\d+.-]*:|[/#])/i.test(address) ? address : `https://${address}`;
    if (editor.state.selection.empty && !editor.isActive('link')) {
        editor
            .chain()
            .focus()
            .insertContent({ type: 'text', text: address, marks: [{ type: 'link', attrs: { href } }] })
            .run();
        return;
    }
    editor.chain().focus().extendMarkRange('link').setLink({ href }).run();
}
