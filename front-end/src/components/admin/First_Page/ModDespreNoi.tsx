'use client';
import { useState } from "react";
import DespreNoiAdmin from "./DespreNoiAdmin";
import { useSendDespreNoi } from "../APIs/Mutatii/SendDespreNoi";
import { Despre_Noi } from "../../all/Types/typesHome";

export default function ModDespreNoi() {
  const [newText, setNewText] = useState("");
  const [submitted, setSubmitted] = useState(false);
  
  // Move hook call to top level, before any conditions
  const DespreNoiMutation = useSendDespreNoi();

  const handleSubmit = () => {
    if (newText.trim().length === 0) return;
    
    // Fix this - you need to define oldDespreNoi or remove this logic
    let newId = "0"; // Simplified for now
    let Newtext: Despre_Noi = { id: newId, text: newText };
    
    DespreNoiMutation.mutate(Newtext);
    setSubmitted(true);
    setTimeout(() => setSubmitted(false), 2000);
  };

  return (
    <div className="max-w-3xl mx-auto p-6 space-y-6">
      <div className="p-4 bg-gray-100 rounded-2xl border border-gray-300">
        <h3 className="font-semibold text-lg mb-3">Current "Despre Noi"</h3>
        <div className="p-3 bg-white border rounded-xl min-h-[150px]">
          <DespreNoiAdmin />
        </div>
      </div>

      <div className="p-4 bg-gray-50 rounded-2xl border border-gray-200">
        <h4 className="font-semibold mb-2">Update "Despre Noi"</h4>

        <textarea
          value={newText}
          onChange={(e) => setNewText(e.target.value)}
          placeholder="Enter the new Despre Noi text..."
          className="w-full h-32 p-3 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-400"
        />

        <button
          onClick={handleSubmit}
          className="mt-3 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition"
        >
          Submit
        </button>

        {submitted && (
          <p className="text-green-600 text-sm mt-2">✅ Updated successfully!</p>
        )}
      </div>
    </div>
  );
}