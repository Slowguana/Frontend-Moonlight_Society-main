"use client";


import Grid_Imagini_Noi from "@/components/public/Events/Events_Grid";
import { useState } from "react";
export default function Evenimente() {



  const [pageArhivate, setPageArhivate] = useState(1);
  return (
    <div>
      <section style={{ marginTop: "2rem" }}>
        <h2>Archived Events</h2>
        <Grid_Imagini_Noi 
          pageSize={10} 
          pageNumber={pageArhivate} 
          paginaTip="Arhivate" 
        />
      </section>
    </div>
  );
}
