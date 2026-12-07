"use client";


import Navbar from "@/components/admin/Misc/nav-bar_admin";
import Providers from "../../all/providers";
import Footer from "@/components/public/misc/footer";

export default function ClientLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <Providers>
      <Navbar />
      {children}
      <Footer />
    </Providers>
  );
}