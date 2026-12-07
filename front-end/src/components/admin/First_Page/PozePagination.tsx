import React, { useState } from "react";
import { Poze, Review } from "../Types/First_Page_Types";
import ReviewPagination from "./ReviewPagination";
import { poze } from "../APIs/Fist_Page_API";
import { useQuery } from "@tanstack/react-query";


interface ReviewPaginationProps {

}

const ImagePagination: React.FC<ReviewPaginationProps> = ({

}) => {
  const { data: existing_poze, isLoading, isError } = useQuery<Poze[]>({
    queryKey: ["poze"],
    queryFn: poze,
  });
  const itemsPerPage = 6;
  const [currentPage, setCurrentPage] = useState(1);
  const totalPages = Math.ceil((existing_poze?.length || 0) / itemsPerPage);

  const startIndex = (currentPage - 1) * itemsPerPage;
  const currentPoze = existing_poze?.slice(startIndex, startIndex + itemsPerPage) || [];

  const handlePrev = () => setCurrentPage((p) => Math.max(p - 1, 1));
  const handleNext = () => setCurrentPage((p) => Math.min(p + 1, totalPages));
  if (isLoading) return <p>Loading...</p>;
  if (isError || !existing_poze) return <p>Error loading images</p>;
  return (
    <div className="max-w-2xl mx-auto p-4">
      {/* Poze */}
      <div className="space-y-4">
        {currentPoze.map((poza) => (
          <div
            key={poza.id}
            className="p-4 bg-white shadow rounded-2xl border border-gray-200"
          >
            <div className="flex justify-between items-center mb-1">
              <h3 className="text-lg font-semibold">{poza.imageUrl}</h3>

            </div>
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
              className={`px-3 py-1 rounded-lg transition ${currentPage === idx + 1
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

export default ImagePagination;
