import { type ReactNode } from 'react';

import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
    Sheet,
    SheetClose,
    SheetContent,
    SheetDescription,
    SheetFooter,
    SheetHeader,
    SheetTitle,
} from '@/components/ui/sheet';
import { Spinner } from '@/components/ui/spinner';
import { cn } from '@/lib/utils';

export function CreateSheet({
    open,
    onOpenChange,
    title,
    description,
    formId,
    submitLabel,
    processing,
    size = 'default',
    children,
}: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    title: string;
    description: string;
    formId: string;
    submitLabel: string;
    processing: boolean;
    size?: 'default' | 'lg';
    children: ReactNode;
}) {
    return (
        <Sheet open={open} onOpenChange={onOpenChange}>
            <SheetContent
                className={cn(
                    'flex flex-col gap-0 space-y-0',
                    size === 'lg' &&
                        'w-full data-[side=right]:w-full data-[side=left]:w-full sm:max-w-2xl data-[side=right]:sm:max-w-2xl data-[side=left]:sm:max-w-2xl',
                )}
            >
                <SheetHeader>
                    <SheetTitle>{title}</SheetTitle>
                    <SheetDescription>{description}</SheetDescription>
                </SheetHeader>
                <ScrollArea className="min-h-0 flex-1">
                    <div className="flex flex-col gap-4 px-4">{children}</div>
                </ScrollArea>
                <SheetFooter>
                    <Button type="submit" size="sm" form={formId} disabled={processing}>
                        {processing ? <Spinner data-icon="inline-start" /> : null}
                        {submitLabel}
                    </Button>
                    <SheetClose render={<Button variant="outline" size="sm" />}>Batal</SheetClose>
                </SheetFooter>
            </SheetContent>
        </Sheet>
    );
}
