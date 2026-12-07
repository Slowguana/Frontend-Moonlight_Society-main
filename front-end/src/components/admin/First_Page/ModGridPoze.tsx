'use client';
import { useState } from "react";
import { useQuery } from "@tanstack/react-query";

import { Poze } from "../Types/First_Page_Types";
import ImagePagination from "./PozePagination";
import { poze } from "../APIs/Fist_Page_API";
import { UseSendPoze} from "../APIs/Mutatii/SendPoze";

export default function ModGridPoze() {
  

  const [likedInput, setLikedInput] = useState("");
  const [submitted, setSubmitted] = useState(false);



 
const useSendPoze = UseSendPoze();
  const handleSubmit = () => {
    const ids = likedInput
      .split(/[\s,]+/) // space or comma separation
      .map((id) => id.trim())
      .filter((id) => id.length > 0);

    const uniqueIds = Array.from(new Set(ids));

    console.log("Selected photo IDs for first page:", uniqueIds);
    useSendPoze.mutate(uniqueIds); 

    setSubmitted(true);
    setTimeout(() => setSubmitted(false), 2000);
  };

  return (
    <div className="max-w-3xl mx-auto p-6 space-y-6">

      {/* ✅ PAGINATED IMAGE GRID */}
      <div className="p-4 bg-gray-100 rounded-2xl border border-gray-300">
        <h3 className="font-semibold text-lg mb-3">Current "Imagini"</h3>
        <div className="p-3 bg-white border rounded-xl min-h-[150px]">
          <ImagePagination   />
        </div>
      </div>
      {/* ✅ ADMIN INPUT FOR FIRST PAGE IMAGES */}
      <div className="p-4 bg-gray-50 rounded-2xl border border-gray-200">
        <h4 className="font-semibold mb-2">
          Photos on the First Page (enter IDs)
        </h4>

        <textarea
          value={likedInput}
          onChange={(e) => setLikedInput(e.target.value)}
          placeholder="Ex: 23 45 102 87 or 23, 45, 102"
          className="w-full h-24 p-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-400"
        />

        <button
          onClick={handleSubmit}
          className="mt-3 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition"
        >
          Save Selection
        </button>

        {submitted && (
          <p className="text-green-600 text-sm mt-2">
            ✅ Updated successfully!
          </p>
        )}
      </div>
    </div>
  );
}
