"use client";
import DespreNoi from "@/components/public/Home_Page/DespreNoi";
import Grid_Imagini_Noi from "@/components/public/Events/Events_Grid";
import Grid_Poze_Party from "@/components/public/Events/Grid_Poze_Party";
import ReviewCards from "@/components/public/Home_Page/Review_Card";
import { useState } from "react";

export default function Home() {
  
  const [pageNoi, setPageNoi] = useState(1);
  return (
    <main className="mx-auto w-full max-w-6xl space-y-16 px-4 pb-16 pt-24 sm:px-6">
  <section>
    <h2 className="mb-6 text-2xl font-bold">Recenzii</h2>
    <ReviewCards number_reviews={3} />
  </section>

  <section>
    <h2 className="mb-4 text-2xl font-bold">Despre noi</h2>
    <DespreNoi />
  </section>

  <section>
    <h2 className="mb-6 text-2xl font-bold">Upcoming Events</h2>
    <Grid_Imagini_Noi pageSize={3} pageNumber={pageNoi} paginaTip="Noi" />
  </section>
</main>
  );
}
