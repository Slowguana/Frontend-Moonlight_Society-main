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
    <div className="max-w-2xl mx-auto p-4">
      {/* Events */}
      <div className="space-y-4">
        {currentEvents.map((event
        ) => (
          <div
            key={event.id}
            className="p-4 bg-white shadow rounded-2xl border border-gray-200"
          >
            <div className="flex justify-between items-center mb-1">
              <h3 className="text-lg font-semibold">{event.name}</h3>
              <h3 className="text-yellow-500 font-medium">{event.date}</h3>
            </div>
            <p className="text-gray-700 text-sm">{event.locatie}</p>
          </div>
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
};

export default EventsPagination;
