import { Badge } from '@/components/ui/badge';

export interface DocumentTypeData {
    id: number;
    code: string;
    parent_id?: number | null;
    name: string;
    abbreviation: string;
    status?: string | null;
}

export interface DocumentTypeNode extends DocumentTypeData {
    parent_name: string;
    depth: number;
    path?: string[] | null;
    children_count: number;
    descendants_count: number;
    documents_count: number;
}

export interface DocumentTypeSummary {
    total: number;
    root_count: number;
    sub_count: number;
    published: number;
    unpublished: number;
}

export interface ParentOption {
    id: number;
    parent_id?: number | null;
    code: string;
    name: string;
    depth?: number;
    path?: string;
}

export function DocumentTypeStatusBadge({ status }: { status?: string | null }) {
    if (status === 'master') {
        return <Badge variant="secondary">Master</Badge>;
    }
    if (status === 'Publish') {
        return <Badge variant="default">Publik</Badge>;
    }
    return <Badge variant="outline">Tidak Publik</Badge>;
}
