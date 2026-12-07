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
    <div className="p-4">
      <h1 className="text-2xl font-bold">{event.name}</h1>
      <p>Date: {event.date}</p>
      <p>Location: {event.locatie}</p>
      <img src={event.banner} alt={event.name} className="w-full h-64 object-cover my-4" />
      <p>{event.descriere}</p>
      <a href={event.reguli} target="_blank" className="text-blue-600 underline">
        Event Rules / PDF
      </a>

      <h2 className="text-xl font-semibold mt-6">Tickets</h2>
      {tickets?.length ? (
        <div className="flex flex-col gap-4">
          {tickets.map((t) => {
            const quantity = quantities[t.id] || 0;
            return (
              <div key={t.id} className="border p-2 rounded flex items-center gap-4">
                <div>
                  <p>{t.type}</p>
                  <p>Price: ${t.price}</p>
                </div>

                {/* Quantity buttons */}
                <div className="flex items-center gap-2">
                  <button
                    onClick={() =>
                      setQuantities((prev) => ({
                        ...prev,
                        [t.id]: Math.max(0, quantity - 1),
                      }))
                    }
                    className="px-2 py-1 border rounded"
                  >
                    -
                  </button>
                  <span>{quantity}</span>
                  <button
                    onClick={() =>
                      setQuantities((prev) => ({ ...prev, [t.id]: quantity + 1 }))
                    }
                    className="px-2 py-1 border rounded"
                  >
                    +
                  </button>
                  
                </div>
                
              </div>
            );
          })}
<p className="mt-2 font-semibold">
              Total: ${Object.entries(quantities).reduce((sum, [ticketId, qty]) => {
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
          handleAddToCart(ticketsToAdd,user.uid!);
        }

        setQuantities({});

        // ✅ redirect after adding to cart
        router.push("/Pagina_Cos");   // <-- change the URL to where you want to redirect
      }}
      className="bg-green-500 text-white px-4 py-2 rounded mt-4"
    >
      Add to Cart
    </button>
        </div>
      ) : (
        <p>No tickets available.</p>
      )}



      
    </div>
  );
}
