'use client'
import { useAuth } from "@/components/all/AuthContext";
import Link from "next/link";
import { useState } from "react";


export default function Navbar() {
  const [isOpen, setIsOpen] = useState(false);
  const { user, loginWithGoogle, logout } = useAuth();

  return (
    <nav className="bg-white dark:bg-gray-900 shadow-md">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex justify-between h-16">
          {/* Logo */}
          <div className="flex-shrink-0 flex items-center">
            <Link href="/">
              <span className="text-xl font-bold text-gray-900 dark:text-white">
                MySite
              </span>
            </Link>
          </div>

          {/* Desktop Links */}
          <div className="hidden md:flex space-x-6 items-center">
            <Link href="/" className="text-gray-800 dark:text-gray-200 hover:text-blue-500">Home</Link>
            <Link href="/Evenimente" className="text-gray-800 dark:text-gray-200 hover:text-blue-500">Evenimente</Link>
            <Link href="/Pagina_Cos" className="text-gray-800 dark:text-gray-200 hover:text-blue-500">Pagina Cos</Link>
            <Link href="/User_Dashboard" className="text-gray-800 dark:text-gray-200 hover:text-blue-500">User Dashboard</Link>

            {/* Auth Buttons */}
            {user ? (
              <button
                onClick={logout}
                className="px-3 py-1 rounded bg-red-500 text-white hover:bg-red-600"
              >
                Logout
              </button>
            ) : (
              <button
                onClick={loginWithGoogle}
                className="px-3 py-1 rounded bg-blue-500 text-white hover:bg-blue-600"
              >
                Login with Google
              </button>
            )}
          </div>

          {/* Mobile Menu Button */}
          <div className="flex items-center md:hidden">
            <button
              onClick={() => setIsOpen(!isOpen)}
              className="text-gray-800 dark:text-gray-200 focus:outline-none"
            >
              {isOpen ? "✖" : "☰"}
            </button>
          </div>
        </div>
      </div>

      {/* Mobile Menu */}
      {isOpen && (
        <div className="md:hidden px-2 pt-2 pb-4 space-y-1 bg-white dark:bg-gray-900">
          <Link href="/" className="text-gray-800 dark:text-gray-200 hover:text-blue-500">Home</Link>
          <Link href="/Evenimente" className="text-gray-800 dark:text-gray-200 hover:text-blue-500">Evenimente</Link>
          <Link href="/Pagina_Cos" className="text-gray-800 dark:text-gray-200 hover:text-blue-500">Pagina Cos</Link>

          {/* Mobile Auth Button */}
          {user ? (
            <button
              onClick={logout}
              className="w-full px-3 py-1 rounded bg-red-500 text-white hover:bg-red-600"
            >
              Logout
            </button>
          ) : (
            <button
              onClick={loginWithGoogle}
              className="w-full px-3 py-1 rounded bg-blue-500 text-white hover:bg-blue-600"
            >
              Login with Google
            </button>
          )}
        </div>
      )}
    </nav>
  );
}
