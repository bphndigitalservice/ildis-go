import { Head, Link, router, usePage } from "@inertiajs/react";
import type { ReactNode } from "react";

interface AdminLayoutProps {
  title: string;
  children: ReactNode;
}

interface PageProps {
  auth?: {
    user?: {
      id: number;
      username: string;
      name: string;
    } | null;
  };
  [key: string]: unknown;
}

const navItems = [
  { href: "/admin", label: "Dashboard" },
  { href: "/admin/documents", label: "Dokumen Hukum" },
  { href: "/admin/legislation", label: "Pembentukan PUU" },
  { href: "/admin/reference", label: "Data Referensi" },
  { href: "/admin/cms", label: "CMS & Berita" },
  { href: "/admin/users", label: "Pengguna & RBAC" },
  { href: "/admin/reports", label: "Laporan & Feed" },
];

export function AdminLayout({ title, children }: AdminLayoutProps) {
  const { props, url } = usePage<PageProps>();
  const user = props.auth?.user;

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900 flex">
      <Head title={`${title} · Admin JDIH`} />

      <aside className="w-64 bg-slate-900 text-slate-100 flex flex-col shrink-0">
        <div className="px-5 py-4 border-b border-slate-800">
          <Link href="/admin" className="text-lg font-semibold tracking-tight text-white">
            ILDIS Admin
          </Link>
          <p className="text-xs text-slate-400 mt-0.5">Manajemen JDIH</p>
        </div>

        <nav className="flex-1 p-3 space-y-1">
          {navItems.map((item) => {
            const active =
              item.href === "/admin"
                ? url === "/admin"
                : url.startsWith(item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`block px-3 py-2 rounded-md text-sm font-medium transition-colors ${
                  active
                    ? "bg-slate-800 text-white"
                    : "text-slate-300 hover:bg-slate-800/60 hover:text-white"
                }`}
              >
                {item.label}
              </Link>
            );
          })}
        </nav>

        <div className="p-4 border-t border-slate-800 text-xs text-slate-400 space-y-2">
          {user && (
            <div>
              <div className="font-medium text-slate-200">{user.name}</div>
              <div>@{user.username}</div>
            </div>
          )}
          <div className="flex items-center justify-between pt-1">
            <Link href="/" className="text-slate-300 hover:text-white underline">
              Lihat Situs
            </Link>
            <button
              type="button"
              onClick={() => router.post("/logout")}
              className="text-rose-400 hover:text-rose-300 font-medium cursor-pointer"
            >
              Keluar
            </button>
          </div>
        </div>
      </aside>

      <main className="flex-1 min-w-0">
        <header className="bg-white border-b border-slate-200 px-8 py-4">
          <h1 className="text-xl font-semibold text-slate-900">{title}</h1>
        </header>
        <div className="p-8">{children}</div>
      </main>
    </div>
  );
}
