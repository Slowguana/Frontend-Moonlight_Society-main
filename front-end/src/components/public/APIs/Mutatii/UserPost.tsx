import { useMutation, useQueryClient } from "@tanstack/react-query";

import { Ticket, TicketParams } from "@/components/all/Types/typesEvenimente";
import { UserReviewParams } from "@/components/all/Types/typesUser";
import { SendReview } from "../UserDashboard";
import { useState } from "react";
import { useAuth } from "@/components/all/AuthContext";





export function useSendReview() {
  const [review, setReview] = useState("");
  const [rating, setRating] = useState<number>(0);
  const { user } = useAuth();
  const mutation = useMutation({
    mutationFn: (reviewparams: UserReviewParams) => SendReview(reviewparams),
    onError: (error) => {
      console.error("Failed to archive event:", error);
    },
  })
  return (
    <div>
      {mutation.isPending ? (
        'Sending review...'
      ) : (
        <>
          {mutation.isError ? (
            <div>An error occurred: {mutation.error.message}</div>
          ) : null}

          {mutation.isSuccess ? (<div>Review sent!</div>) : (null)}

            {/* ⭐ Rating selector */ }
            < div className="flex gap-1 text-xl cursor-pointer select-none">
          {[1, 2, 3, 4, 5].map((value) => (
            <span
              key={value}
              onClick={() => setRating(value)}
              className={`
                ${rating >= value ? "text-yellow-400" : "text-gray-400"}
              `}
            >
              ★
            </span>
          ))}
        </div>

      {/* Review input */}
      <input
        type="text"
        placeholder="Write your review..."
        value={review}
        onChange={(e) => setReview(e.target.value)}
        className="border px-3 py-2 rounded"
      />

      <button
        onClick={() => {
          mutation.mutate({ review: review, rating: rating, userid: user?.uid! })
        }}
        disabled={mutation.isPending || !review.trim() || rating === 0}
        className="px-4 py-2 bg-blue-500 text-white rounded disabled:opacity-50"
      >
        {mutation.isPending ? "Sending..." : "Submit"}
      </button>
    </>
  )
}
    </div >
  )
};
