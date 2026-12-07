import { useMutation, useQueryClient } from "@tanstack/react-query";
import { sendPoze } from "../Posts";
import { sendTicket } from "../Ticket";



type SendTicketParams = {
type:string,
price:number,
eventId:string
}

export function useSendTicket ()  {


  const mutation= useMutation({
    mutationFn: (idparams: SendTicketParams) => sendTicket(idparams.type, idparams.price, idparams.eventId ),
    onSuccess: () => {
      // Optionally, invalidate events list so UI updates automatically
      //queryClient.invalidateQueries({ queryKey: ["events"] });
    },
    onError: (error) => {
      console.error("Failed to send ticket:", error);
    },
  });
  return mutation
};