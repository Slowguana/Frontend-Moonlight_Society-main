'use client'
import { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import { MyEvent } from "../../all/Types/typesEvenimente";
import { new_events_list } from "../APIs/events";

type GridImaginiProps = {
  pageSize: number;
  pageNumber?: number;
  paginaTip: string;
};

export default function Grid_Imagini_Noi({ pageSize, paginaTip }: GridImaginiProps) {
  const [currentPage, setCurrentPage] = useState(1);

  const { data, isLoading, isError } = useQuery<MyEvent[]>({
    queryKey: ["new_events_list", { paginaTip }],
    queryFn: new_events_list,
  });

  if (isLoading) return <p>Loading...</p>;
  if (isError || !data) return <p>Error loading events</p>;

  const totalPages = Math.ceil(data.length / pageSize);
  const startIndex = (currentPage - 1) * pageSize;
  const currentEvents = data.slice(startIndex, startIndex + pageSize);

  const handlePrev = () => setCurrentPage((p) => Math.max(p - 1, 1));
  const handleNext = () => setCurrentPage((p) => Math.min(p + 1, totalPages));

  return (
    <div className="w-full">
  {/* Events */}
  <div className="grid grid-cols-1 items-stretch gap-6 sm:grid-cols-2 lg:grid-cols-3">
    {currentEvents.map((event) => (
      <Link
        key={event.id}
        href={`/Evenimente/${event.id}`}
        className="block h-full w-full min-w-0"
      >
        <div className="h-full w-full cursor-pointer overflow-hidden rounded-xl border border-white/10 bg-white/5 shadow-md shadow-indigo-500/10 backdrop-blur-sm transition duration-200 hover:-translate-y-1 hover:border-purple-400/40 hover:shadow-lg hover:shadow-purple-500/30">
          {/* Banner */}
          <div className="aspect-video w-full bg-indigo-950">
            <img
              src={event.banner}
              alt={event.name}
              className="h-full w-full object-cover"
            />
          </div>

          {/* Text */}
          <div className="p-4">
            <h3 className="truncate text-lg font-semibold text-white">
              {event.name}
            </h3>
            <p className="text-sm text-sky-300/80">{event.date}</p>
          </div>
        </div>
      </Link>
    ))}
  </div>

  {/* Pagination Controls */}
  {totalPages > 1 && (
    <div className="mt-8 flex items-center justify-center gap-2">
      <button
        onClick={handlePrev}
        disabled={currentPage === 1}
        className="rounded-lg border border-white/15 bg-white/5 px-3 py-1 text-indigo-100 transition hover:bg-white/10 disabled:cursor-not-allowed disabled:opacity-40"
      >
        Prev
      </button>

      {[...Array(totalPages)].map((_, idx) => (
        <button
          key={idx}
          onClick={() => setCurrentPage(idx + 1)}
          className={`rounded-lg px-3 py-1 transition ${
            currentPage === idx + 1
              ? "bg-linear-to-r from-indigo-500 to-purple-500 font-medium text-white shadow-md shadow-indigo-500/30"
              : "border border-white/15 bg-white/5 text-indigo-100 hover:bg-white/10"
          }`}
        >
          {idx + 1}
        </button>
      ))}

      <button
        onClick={handleNext}
        disabled={currentPage === totalPages}
        className="rounded-lg border border-white/15 bg-white/5 px-3 py-1 text-indigo-100 transition hover:bg-white/10 disabled:cursor-not-allowed disabled:opacity-40"
      >
        Next
      </button>
    </div>
  )}
</div>
  );
}