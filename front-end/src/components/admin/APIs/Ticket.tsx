// hooks/useTickets.ts
import { useQuery } from "@tanstack/react-query";
import axios from "axios";

export interface Ticket {
  id: string;
  name: string;
  price: number;
  sold: number;
  available: number;
  status: "Active" | "Inactive" | "Sold Out";
}

interface TicketsResponse {
  tickets: Ticket[];
  totalPages: number;
}

export const useTickets = (eventId: string, page: number, limit = 10) => {
  return useQuery<TicketsResponse>({
    queryKey: ["tickets", eventId, page],
    queryFn: async () => {
      const { data } = await axios.get(`/api/tickets?eventId=${eventId}&page=${page}&limit=${limit}`);
      return data;
    },
    enabled: !!eventId, // fetch only if eventId is set
  });
};
export const sendTicket = async (type: string, price: number, eventId: string) => {
  const { data } = await axios.post(`http://localhost:8080/...`, {
    type,
    price,
    eventId,
  });
  return data;
}