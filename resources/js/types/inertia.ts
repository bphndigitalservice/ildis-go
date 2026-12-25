export interface AuthUser {
    id: number;
    username: string;
    name: string;
}

export interface SiteProps {
    instansi: string;
    alamat: string;
    telepon: string;
    email: string;
    logo: string;
}

export interface VisitorProps {
    today: number;
    week: number;
    month: number;
    year: number;
}

export interface SharedProps {
    name?: string;
    status?: string | null;
    auth?: {
        user?: AuthUser | null;
    };
    site?: SiteProps;
    visitor?: VisitorProps;
    [key: string]: unknown;
}
