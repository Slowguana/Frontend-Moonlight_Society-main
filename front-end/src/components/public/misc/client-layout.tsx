"use client";

import Providers from "@/components/all/providers";
import Navbar from "./nav-bar";
import Footer from "./footer";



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