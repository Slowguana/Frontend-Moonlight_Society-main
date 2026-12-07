import React, { useState } from "react";
import { MyEvent } from "../../all/Types/typesEvenimente";



interface EventsPaginationProps {
    events: MyEvent[];
    itemsPerPage: number;
}


const EventsPagination: React.FC<EventsPaginationProps> = ({
  events,
  itemsPerPage,
}) => {
  const [currentPage, setCurrentPage] = useState(1);
  const totalPages = Math.ceil(events.length / itemsPerPage);

  const startIndex = (currentPage - 1) * itemsPerPage;
  const currentEvents = events.slice(startIndex, startIndex + itemsPerPage);

  const handlePrev = () => setCurrentPage((p) => Math.max(p - 1, 1));
  const handleNext = () => setCurrentPage((p) => Math.min(p + 1, totalPages));

  return (
   <div className="mx-auto max-w-2xl p-4">
  {/* Events */}
  <div className="space-y-4">
    {currentEvents.map((event) => (
      <div
        key={event.id}
        className="rounded-2xl border border-white/10 bg-white/5 p-4 shadow-md shadow-indigo-500/10 backdrop-blur-sm transition duration-200 hover:-translate-y-0.5 hover:border-purple-400/40 hover:shadow-lg hover:shadow-purple-500/30"
      >
        <div className="mb-1 flex items-center justify-between gap-3">
          <h3 className="text-lg font-semibold text-white">{event.name}</h3>
          <h3 className="shrink-0 font-medium text-sky-300">{event.date}</h3>
        </div>
        <p className="text-sm text-indigo-100/70">{event.locatie}</p>
      </div>
    ))}
  </div>

  {/* Pagination Controls */}
  {totalPages > 1 && (
    <div className="mt-6 flex items-center justify-center gap-2">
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
};

export default EventsPagination;
