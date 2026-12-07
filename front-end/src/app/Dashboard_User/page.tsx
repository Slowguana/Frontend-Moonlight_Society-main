"use client";
import { useAuth } from "@/components/all/AuthContext";
import { useRouter } from "next/navigation";
import { useEffect } from "react";

export default function DashboardPage() {
  const { user, logout } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!user) router.push("/login");
  }, [user, router]);

  if (!user) return null; // Avoid flash

  return (
    <div className="flex h-screen bg-gray-100">
      {/* Sidebar */}
      <aside className="w-64 bg-white shadow-md p-4 flex flex-col">
        <h2 className="text-xl font-bold mb-6 text-gray-700">Dashboard</h2>
        <nav className="flex flex-col gap-3">
          <a href="/dashboard/profile" className="text-gray-600 hover:text-blue-500">
            Profile
          </a>
          <a href="/dashboard/orders" className="text-gray-600 hover:text-blue-500">
            Orders
          </a>
          <a href="/dashboard/cart" className="text-gray-600 hover:text-blue-500">
            Cart
          </a>
          <a href="/dashboard/settings" className="text-gray-600 hover:text-blue-500">
            Settings
          </a>
        </nav>

        <button
          onClick={logout}
          className="mt-auto bg-red-500 text-white py-2 px-4 rounded hover:bg-red-600"
        >
          Logout
        </button>
      </aside>

      {/* Main Content */}
      <main className="flex-1 p-8 overflow-y-auto">
        <header className="flex justify-between items-center mb-6">
          <h1 className="text-2xl font-semibold">Welcome back, {user.displayName || "User"} 👋</h1>
          <img
            src={user.photoURL || "/default-avatar.png"}
            alt="User avatar"
            className="w-10 h-10 rounded-full border"
          />
        </header>

        {/* Example Content */}
        <section className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          <div className="bg-white p-4 rounded-xl shadow-sm">
            <h3 className="font-semibold text-gray-700">Total Orders</h3>
            <p className="text-3xl font-bold text-blue-500 mt-2">12</p>
          </div>

          <div className="bg-white p-4 rounded-xl shadow-sm">
            <h3 className="font-semibold text-gray-700">Pending Tickets</h3>
            <p className="text-3xl font-bold text-yellow-500 mt-2">3</p>
          </div>

          <div className="bg-white p-4 rounded-xl shadow-sm">
            <h3 className="font-semibold text-gray-700">Saved Events</h3>
            <p className="text-3xl font-bold text-green-500 mt-2">5</p>
          </div>

          <div className="bg-white p-4 rounded-xl shadow-sm">
            <h3 className="font-semibold text-gray-700">Puncte totale</h3>
            <p className="text-3xl font-bold text-green-500 mt-2">5</p>
          </div>
        </section>
      </main>
    </div>
  );
}
