const TIME_ZONE = 'Asia/Jakarta';

const dateFormatter = new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
    timeZone: TIME_ZONE,
});

const dateTimeFormatter = new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
    timeZone: TIME_ZONE,
});

function parseDateValue(value: string): Date | null {
    const trimmed = value.trim();
    const dateOnly = /^(\d{4})-(\d{2})-(\d{2})$/.exec(trimmed);
    if (dateOnly) {
        return new Date(`${dateOnly[1]}-${dateOnly[2]}-${dateOnly[3]}T12:00:00+07:00`);
    }

    const date = new Date(trimmed);
    return Number.isNaN(date.getTime()) ? null : date;
}

function isDateOnly(value: string): boolean {
    return /^\d{4}-\d{2}-\d{2}$/.test(value.trim());
}

export function formatDate(value?: string | null, fallback = '-'): string {
    if (!value) {
        return fallback;
    }

    const date = parseDateValue(value);
    return date ? dateFormatter.format(date) : fallback;
}

export function formatDateTime(value?: string | null, fallback = '-'): string {
    if (!value) {
        return fallback;
    }

    const date = parseDateValue(value);
    if (!date) {
        return fallback;
    }

    if (isDateOnly(value)) {
        return dateFormatter.format(date);
    }

    return dateTimeFormatter.format(date);
}
