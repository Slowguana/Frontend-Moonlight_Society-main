"use client";
import { use, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import axios from "axios";
import { useSendTicket } from "@/components/admin/APIs/Mutatii/SendTicket";
const mutateTicket=useSendTicket();
export default function CreateTicketPage() {
  const searchParams = useSearchParams();
  const eventId = searchParams.get("eventId") ?? "";

  const [type, setType] = useState("");
  const [price, setPrice] = useState<number | "">("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!type || price === "") {
      setError("Please fill in all fields.");
      return;
    }

    setLoading(true);
    setError("");

   mutateTicket.mutate({
  type,        // string
  price: Number(price), // number
  eventId      // string
});
  };

  return (
    <div className="p-6 max-w-md mx-auto">
      <h1 className="text-2xl font-bold mb-4">Create Ticket</h1>
      <p className="mb-4">Event ID: {eventId}</p>

      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <div>
          <label className="block mb-1 font-medium">Ticket Type</label>
          <input
            type="text"
            value={type}
            onChange={(e) => setType(e.target.value)}
            className="w-full border px-3 py-2 rounded"
            placeholder="e.g., VIP, Standard"
          />
        </div>

        <div>
          <label className="block mb-1 font-medium">Price (€)</label>
          <input
            type="number"
            value={price}
            onChange={(e) => setPrice(e.target.value ? Number(e.target.value) : "")}
            className="w-full border px-3 py-2 rounded"
            placeholder="e.g., 20"
          />
        </div>

        {error && <p className="text-red-500">{error}</p>}

        <button
          type="submit"
          className="bg-blue-500 text-white px-4 py-2 rounded hover:bg-blue-600"
          disabled={loading}
        >
          {loading ? "Creating..." : "Create Ticket"}
        </button>
      </form>
    </div>
  );
}
