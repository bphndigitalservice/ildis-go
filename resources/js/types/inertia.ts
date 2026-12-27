export interface AuthUser {
    id: number;
    username: string;
    name: string;
}

export interface SiteProps {
    instansi: string;
    member_type?: string;
    alamat: string;
    telepon: string;
    email: string;
    website?: string;
    logo: string;
}

export interface VisitorProps {
    today: number;
    week: number;
    month: number;
    year: number;
}

export interface LegislationNavType {
    id: number;
    name: string;
    slug: string;
}

export interface SharedProps {
    name?: string;
    version?: string;
    status?: string | null;
    auth?: {
        user?: AuthUser | null;
    };
    site?: SiteProps;
    visitor?: VisitorProps;
    legislationTypes?: LegislationNavType[];
    [key: string]: unknown;
}
