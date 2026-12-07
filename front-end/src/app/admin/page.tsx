//Modifica ce e pe home page
//Finalizata
"use client";
import ModDespreNoi from "@/components/admin/First_Page/ModDespreNoi";
import ModGridPoze from "@/components/admin/First_Page/ModGridPoze";
import ModReviewCards from "@/components/admin/First_Page/ModReviewCards";
import { useState } from "react";

export default function Home() {
  
  const [pageNoi, setPageNoi] = useState(1);
  return (
    <div className="font-sans grid grid-rows-[20px_1fr_20px] items-center justify-items-center min-h-screen p-8 pb-20 gap-16 sm:p-20">
    <div>
      <p>Merge</p>
    </div>
    <div>
      <ModReviewCards/>
      <ModDespreNoi/>
      <ModGridPoze/>
    </div>
    </div>
  );
}
