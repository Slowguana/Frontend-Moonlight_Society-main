// components/TicketList.tsx
"use client";
import { useState } from "react";
import { Ticket, useTickets } from "../APIs/Ticket";
import { Button } from "@/components/public/misc/button";



interface Props {
  eventId: string;
}

export default function TicketList({ eventId }: Props) {
  const [page, setPage] = useState(1);
  const { data, isLoading, isError } = useTickets(eventId, page);

  if (!eventId) return <div>Please select an event.</div>;
  if (isLoading) return <div>Loading tickets...</div>;
  if (isError) return <div>Error loading tickets.</div>;

  return (
    <div className="mt-4">
      {data?.tickets.length === 0 ? (
        <div>No tickets found for this event.</div>
      ) : (
        <table className="min-w-full table-auto border-collapse border border-gray-200">
          <thead className="bg-gray-100">
            <tr>
              <th className="border px-4 py-2">Ticket Name</th>
              <th className="border px-4 py-2">Price</th>
              <th className="border px-4 py-2">Sold / Available</th>
              <th className="border px-4 py-2">Status</th>
              <th className="border px-4 py-2">Actions</th>
            </tr>
          </thead>
          <tbody>
            {data?.tickets.map((ticket: Ticket) => (
              <tr key={ticket.id} className="hover:bg-gray-50">
                <td className="border px-4 py-2">{ticket.name}</td>
                <td className="border px-4 py-2">{ticket.price} €</td>
                <td className="border px-4 py-2">
                  {ticket.sold}/{ticket.available}
                </td>
                <td className="border px-4 py-2">{ticket.status}</td>
                <td className="border px-4 py-2">
                  <Button size="sm" variant="outline" onClick={() => alert(`Inspect ticket ${ticket.id}`)}>
                    Inspect
                  </Button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {/* Pagination */}
      <div className="flex justify-between mt-4">
        <Button
          size="sm"
          variant="outline"
          disabled={page <= 1}
          onClick={() => setPage((p) => p - 1)}
        >
          Previous
        </Button>
        <span>
          Page {page} of {data?.totalPages}
        </span>
        <Button
          size="sm"
          variant="outline"
         disabled={!data || page >= data.totalPages}
          onClick={() => setPage((p) => p + 1)}
        >
          Next
        </Button>
      </div>
    </div>
  );
}
