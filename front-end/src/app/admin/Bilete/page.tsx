// components/TicketDashboard.tsx
"use client";
import CreateTicketButton from "@/components/admin/Client/CreateTicket";
import TicketList from "@/components/admin/Ticket/TicketPagination";
import EventSearchBar from "@/components/admin/Ticket/TicketSearchBar";
import { useState } from "react";


export default function TicketDashboard() {
  const [selectedEventId, setSelectedEventId] = useState("");

  return (
    <div className="p-6">
      <h1 className="text-2xl font-bold mb-4">Tickets Dashboard</h1>

      <EventSearchBar onEventSelected={setSelectedEventId} />

      <TicketList eventId={selectedEventId} />

      <CreateTicketButton eventId={selectedEventId} />
    </div>
  );
}
