'use client';
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { MyEvent } from "../all/Types/typesEvenimente";
import NormalLink from "../public/misc/link";
import { new_events_list_admin } from "./APIs/Events";

export default function UpComing_Events() {
  const [currentPage, setCurrentPage] = useState(1);
  const pageSize = 10;
  const { data, isLoading, isError } = useQuery<MyEvent[]>({
    queryKey: ["new_events_list_admin"],
    queryFn: new_events_list_admin,
  });

  if (isLoading) return <p>Loading...</p>;
  if (isError || !data) return <p>Error loading events</p>;

  const totalPages = Math.ceil(data.length / pageSize);

  const startIndex = (currentPage - 1) * pageSize;
  const currentEvents = data.slice(startIndex, startIndex + pageSize);

  const handlePrev = () => setCurrentPage((p) => Math.max(p - 1, 1));
  const handleNext = () => setCurrentPage((p) => Math.min(p + 1, totalPages));

  return (
    <div className="max-w-3xl mx-auto p-4">

      {/* Events */}
      <div className="space-y-3">
        {currentEvents.map((event) => (
          <NormalLink key={event.id} href={`/Evenimente/${event.id}`}>
            <div className="cursor-pointer bg-white border rounded-xl shadow-md hover:shadow-lg transition p-2">

              {/* ✅ Banner image */}
              <img
                src={event.banner}
                alt={event.name}
                className="w-full h-40 object-cover rounded-lg"
              />

              {/* Event text */}
              <div className="mt-3">
                <h3 className="font-semibold text-lg truncate">{event.name}</h3>
                <p className="text-gray-600 text-sm">{event.date}</p>
              </div>
            </div>
          </NormalLink>
        ))}
      </div>

      {/* Pagination Controls */}
      {totalPages > 1 && (
        <div className="flex justify-center items-center gap-2 mt-6">
          <button
            onClick={handlePrev}
            disabled={currentPage === 1}
            className="px-3 py-1 bg-gray-200 rounded-lg disabled:opacity-50 hover:bg-gray-300 transition"
          >
            Prev
          </button>

          {[...Array(totalPages)].map((_, idx) => (
            <button
              key={idx}
              onClick={() => setCurrentPage(idx + 1)}
              className={`px-3 py-1 rounded-lg transition ${
                currentPage === idx + 1
                  ? "bg-blue-500 text-white"
                  : "bg-gray-100 hover:bg-gray-200"
              }`}
            >
              {idx + 1}
            </button>
          ))}

          <button
            onClick={handleNext}
            disabled={currentPage === totalPages}
            className="px-3 py-1 bg-gray-200 rounded-lg disabled:opacity-50 hover:bg-gray-300 transition"
          >
            Next
          </button>
        </div>
      )}
    </div>
  );
}
