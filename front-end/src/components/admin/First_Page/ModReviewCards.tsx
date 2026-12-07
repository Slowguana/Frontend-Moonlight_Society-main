'use client';
import React, { useState } from "react";
import { useQuery } from '@tanstack/react-query';

import ReviewPagination from "./ReviewPagination";
import { useSendReview } from "../APIs/Mutatii/SendReview";

export default function ModReviewCards() {
  const sendReviewMutation = useSendReview();
  
  const [likedInput, setLikedInput] = useState("");
  const [submitted, setSubmitted] = useState(false);

  
  const handleSubmit = () => {
    const ids = likedInput
      .split(/[\s,]+/)
      .map((id) => id.trim())
      .filter((id) => id.length > 0);

    const uniqueIds = Array.from(new Set(ids));

    console.log("Liked IDs:", uniqueIds);
    console.log("Number of liked reviews:", uniqueIds.length);
    sendReviewMutation.mutate(uniqueIds);

    setSubmitted(true);
    setTimeout(() => setSubmitted(false), 2000);
  };

  return (
    <div className="max-w-3xl mx-auto p-6 space-y-6">
      {/* Pagination Section */}
      <div className="p-4 bg-gray-100 rounded-2xl border border-gray-300">
        <h3 className="font-semibold text-lg mb-3">Current "Reviews"</h3>
        <div className="p-3 bg-white border rounded-xl min-h-[150px]">
          <ReviewPagination/>
        </div>
      </div>
      {/* Liked Reviews Input Section */}
      <div className="p-4 bg-gray-50 rounded-2xl border border-gray-200">
        <h4 className="font-semibold mb-2">Liked Reviews</h4>
        <textarea
          value={likedInput}
          onChange={(e) => setLikedInput(e.target.value)}
          placeholder="Enter review IDs separated by space or comma..."
          className="w-full h-24 p-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-400"
        />
        <button
          onClick={handleSubmit}
          className="mt-3 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition"
        >
          Submit
        </button>

        {submitted && (
          <p className="text-green-600 text-sm mt-2">✅ Submitted successfully!</p>
        )}
      </div>
    </div>
  );
}