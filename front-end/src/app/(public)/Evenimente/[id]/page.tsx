"use client";

import { useParams, useRouter } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { MyEvent, Ticket, TicketParams } from "@/components/all/Types/typesEvenimente";
import { event_by_id } from "@/components/public/APIs/events";
import { event_ticket } from "@/components/public/APIs/ticket";
import { useCart } from "@/components/public/CartContext";
import { useAuth } from "@/components/all/AuthContext";


export default function EventPage() {
  const { user } = useAuth();
  const router = useRouter();
  const params = useParams();
  const eventId = params.id;
  const [quantities, setQuantities] = useState<Record<string, number>>({});
  const { cart, handleAddToCart } = useCart();
  // Handlers
  const handleQuantityChange = (ticketId: string, value: number) => {
    setQuantities((prev) => ({ ...prev, [ticketId]: value }));
  };


  // Fetch event info
  const { data: event, isLoading: loadingEvent } = useQuery<MyEvent>({
    queryKey: ["event_by_id", { eventId }],
    queryFn: event_by_id,
  });

  // Fetch tickets
  const { data: tickets, isLoading: loadingTickets } = useQuery<Ticket[]>({
    queryKey: ["event_ticket", { eventId }],
    queryFn: event_ticket,
  });
console.log("Event:", event);
console.log("Ticket loading:", loadingTickets);
  if (loadingEvent || loadingTickets) return <p>Loading...</p>;
  if (!event) return <p>Event not found</p>;
  if (user===null) return <p>Please log in to view event details.</p>;
  return (
    <div className="mx-auto max-w-3xl px-4 pb-16 pt-24">
  <h1 className="bg-linear-to-r from-sky-400 via-indigo-400 to-purple-400 bg-clip-text text-3xl font-bold text-transparent">
    {event.name}
  </h1>
  <p className="mt-2 text-sky-300">Date: {event.date}</p>
  <p className="text-indigo-100/80">Location: {event.locatie}</p>
  <img
    src={event.banner}
    alt={event.name}
    className="my-4 h-64 w-full rounded-2xl border border-white/10 object-cover shadow-lg shadow-indigo-500/20"
  />
  <p className="text-indigo-100/80">{event.descriere}</p>
  <a
    href={event.reguli}
    target="_blank"
    rel="noopener noreferrer"
    className="mt-2 inline-block text-sky-300 underline transition hover:text-purple-300"
  >
    Event Rules / PDF
  </a>

  <h2 className="mt-8 mb-3 text-xl font-semibold text-white">Tickets</h2>
  {tickets?.length ? (
    <div className="flex flex-col gap-4">
      {tickets.map((t) => {
        const quantity = quantities[t.id] || 0;
        return (
          <div
            key={t.id}
            className="flex items-center justify-between gap-4 rounded-xl border border-white/10 bg-white/5 p-4 backdrop-blur-sm"
          >
            <div>
              <p className="font-medium text-white">{t.type}</p>
              <p className="text-sm text-sky-300">Price: ${t.price}</p>
            </div>

            {/* Quantity buttons */}
            <div className="flex items-center gap-3">
              <button
                onClick={() =>
                  setQuantities((prev) => ({
                    ...prev,
                    [t.id]: Math.max(0, quantity - 1),
                  }))
                }
                className="rounded-lg border border-white/15 bg-white/5 px-3 py-1 text-indigo-100 transition hover:bg-white/10"
              >
                -
              </button>
              <span className="w-6 text-center text-white">{quantity}</span>
              <button
                onClick={() =>
                  setQuantities((prev) => ({ ...prev, [t.id]: quantity + 1 }))
                }
                className="rounded-lg border border-white/15 bg-white/5 px-3 py-1 text-indigo-100 transition hover:bg-white/10"
              >
                +
              </button>
            </div>
          </div>
        );
      })}

      <p className="mt-2 font-semibold text-white">
        Total: $
        {Object.entries(quantities).reduce((sum, [ticketId, qty]) => {
          const ticket = tickets.find((t) => t.id === ticketId);
          return sum + (ticket ? ticket.price * qty : 0);
        }, 0)}
      </p>

      {/* Add All Selected Button */}
      <button
        onClick={() => {
          const ticketsToAdd: TicketParams[] = Object.entries(quantities)
            .map(([ticketId, qty]) => {
              const ticket = tickets.find((t) => t.id === ticketId);
              if (ticket && qty > 0) {
                return { bilet: ticket, cantitate: qty, eventName: event.name };
              }
              return null;
            })
            .filter((t): t is TicketParams => t !== null);

          if (ticketsToAdd.length > 0) {
            handleAddToCart(ticketsToAdd, user.uid!);
          }

          setQuantities({});
          router.push("/Pagina_Cos");
        }}
        className="mt-2 rounded-lg bg-linear-to-r from-indigo-500 to-purple-500 px-4 py-2 font-medium text-white shadow-lg shadow-indigo-500/30 transition hover:from-indigo-400 hover:to-purple-400"
      >
        Add to Cart
      </button>
    </div>
  ) : (
    <p className="text-indigo-100/70">No tickets available.</p>
  )}
</div>
  );
}
