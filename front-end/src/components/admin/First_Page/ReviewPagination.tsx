import React, { useState } from "react";
import { Review } from "../Types/First_Page_Types";
import { useQuery } from '@tanstack/react-query';
import { reviews } from "../APIs/Fist_Page_API";

interface ReviewPaginationProps {

}

const ReviewPagination: React.FC<ReviewPaginationProps> = ({

}) => {
  const { data: existing_reviews, isLoading, isError } = useQuery<Review[]>({
    queryKey: ['reviews'],
    queryFn: reviews,
  });
  const handlePrev = () => setCurrentPage((p) => Math.max(p - 1, 1));
  const handleNext = () => setCurrentPage((p) => Math.min(p + 1, totalPages));
  const itemsPerPage = 5;
const [currentPage, setCurrentPage] = useState(1);

const totalPages = Math.ceil((existing_reviews?.length || 0) / itemsPerPage);
const startIndex = (currentPage - 1) * itemsPerPage;
const currentReviews: Review[] = existing_reviews?.slice(startIndex, startIndex + itemsPerPage) || [];

if (isLoading) return <p>Loading...</p>;
if (isError || !existing_reviews) return <p>Error loading Review Cards</p>;

  return (
    <div className="max-w-2xl mx-auto p-4">
      {/* Reviews */}
      <div className="space-y-4">
        {currentReviews.map((review) => (
          <div
            key={review.id}
            className="p-4 bg-white shadow rounded-2xl border border-gray-200"
          >
            <div className="flex justify-between items-center mb-1">
              <h3 className="text-lg font-semibold">{review.title} / {review.id}</h3>
              <span className="text-yellow-500 font-medium">
                ⭐ {review.rating.toFixed(1)}
              </span>
            </div>
            <p className="text-gray-700 text-sm">{review.body}</p>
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

export default ReviewPagination;
