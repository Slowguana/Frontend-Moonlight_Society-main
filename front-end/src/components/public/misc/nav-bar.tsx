'use client'
import { useAuth } from "@/components/all/AuthContext";
import Link from "next/link";
import { useState } from "react";

const links = [
  { href: "/", label: "Home" },
  { href: "/Evenimente", label: "Evenimente" },
  { href: "/Pagina_Cos", label: "Pagina Cos" },
  { href: "/User_Dashboard", label: "User Dashboard" },
];

const linkClass =
  "text-indigo-100/80 transition-colors hover:text-sky-300";

export default function Navbar() {
  const [isOpen, setIsOpen] = useState(false);
  const { user, loginWithGoogle, logout } = useAuth();

  return (
   <nav className="fixed inset-x-0 top-0 z-50 px-4 pt-2 sm:px-6">
  <div className="mx-auto max-w-7xl rounded-2xl border border-white/10 bg-[#0b0b1f]/70 shadow-lg shadow-indigo-500/10 backdrop-blur-md">
    <div className="px-4 sm:px-6 lg:px-8">
      <div className="flex h-14 justify-between">
        {/* Logo */}
        <div className="flex shrink-0 items-center">
          <Link href="/">
            <span className="bg-linear-to-r from-sky-400 via-indigo-400 to-purple-400 bg-clip-text text-xl font-bold text-transparent">
              Moonlight Society
            </span>
          </Link>
        </div>

        {/* Desktop Links */}
        <div className="hidden items-center space-x-6 md:flex">
          {links.map((l) => (
            <Link key={l.href} href={l.href} className={linkClass}>
              {l.label}
            </Link>
          ))}

          {/* Auth Buttons */}
          {user ? (
            <button
              onClick={logout}
              className="rounded-lg border border-white/20 px-4 py-1.5 text-white transition hover:bg-white/10"
            >
              Logout
            </button>
          ) : (
            <button
              onClick={loginWithGoogle}
              className="rounded-lg bg-linear-to-r from-indigo-500 to-purple-500 px-4 py-1.5 font-medium text-white shadow-lg shadow-indigo-500/30 transition hover:from-indigo-400 hover:to-purple-400"
            >
              Login with Google
            </button>
          )}
        </div>

        {/* Mobile Menu Button */}
        <div className="flex items-center md:hidden">
          <button
            onClick={() => setIsOpen(!isOpen)}
            className="text-xl text-indigo-100 focus:outline-none"
            aria-label="Meniu"
          >
            {isOpen ? "✖" : "☰"}
          </button>
        </div>
      </div>
    </div>

    {/* Mobile Menu */}
    {isOpen && (
      <div className="space-y-1 border-t border-white/10 px-4 pb-4 pt-2 md:hidden">
        {links.map((l) => (
          <Link
            key={l.href}
            href={l.href}
            onClick={() => setIsOpen(false)}
            className={`block rounded-lg px-3 py-2 hover:bg-white/5 ${linkClass}`}
          >
            {l.label}
          </Link>
        ))}

        {/* Mobile Auth Button */}
        {user ? (
          <button
            onClick={logout}
            className="mt-2 w-full rounded-lg border border-white/20 px-3 py-2 text-white transition hover:bg-white/10"
          >
            Logout
          </button>
        ) : (
          <button
            onClick={loginWithGoogle}
            className="mt-2 w-full rounded-lg bg-linear-to-r from-indigo-500 to-purple-500 px-3 py-2 font-medium text-white"
          >
            Login with Google
          </button>
        )}
      </div>
    )}
  </div>
</nav>
  );
}