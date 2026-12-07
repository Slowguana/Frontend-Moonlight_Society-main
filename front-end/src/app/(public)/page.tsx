"use client";
import DespreNoi from "@/components/public/Home_Page/DespreNoi";
import Grid_Imagini_Noi from "@/components/public/Events/Events_Grid";
import ReviewCards from "@/components/public/Home_Page/Review_Card";
import { useState } from "react";

const sectionClass =
  "rounded-2xl border border-white/10 bg-white/5 p-6 shadow-lg shadow-indigo-500/10 backdrop-blur-sm";
const titleClass =
  "mb-6 bg-linear-to-r from-sky-400 via-indigo-400 to-purple-400 bg-clip-text text-2xl font-bold text-transparent";

export default function Home() {
  const [pageNoi, setPageNoi] = useState(1);

  return (
    <main className="mx-auto w-full max-w-6xl space-y-10 px-4 pb-16 pt-24 sm:px-6">
      <section className={sectionClass}>
        <h2 className={titleClass}>Recenzii</h2>
        <ReviewCards number_reviews={3} />
      </section>

      <section className={sectionClass}>
        <h2 className={titleClass}>Despre noi</h2>
        <DespreNoi />
      </section>

      <section className={sectionClass}>
        <h2 className={titleClass}>Upcoming Events</h2>
        <Grid_Imagini_Noi pageSize={3} pageNumber={pageNoi} paginaTip="Noi" />
      </section>
    </main>
  );
}