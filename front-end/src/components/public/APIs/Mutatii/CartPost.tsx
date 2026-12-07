import { useMutation, useQueryClient } from "@tanstack/react-query";

import { addToBackCart, addToBackCartOne, RemoveAllFromCart, RemoveFromBackCart } from "../cart";
import { Ticket, TicketParams } from "@/components/all/Types/typesEvenimente";
import { use } from "react";


type CommandAddParams={
    bilete:TicketParams[];
    userid:string;
}
type CommandOneParams={
  bilet:Ticket;
  userid:string;
}
type CommandClearParams={
  userid:string
}
export function useAddOne() {
  const mutation= useMutation({
    mutationFn: ({ bilet, userid}: { bilet: Ticket; userid: string }) =>
      addToBackCartOne(bilet, userid),
  });
  return mutation;
}


export function useRemoveTickets() {
  const mutation= useMutation({
    mutationFn: ({ bilet, userid}: { bilet: Ticket; userid: string }) =>
      RemoveFromBackCart(bilet, userid),
  });
  return mutation;
}


export function useReserveTickets() {
  const mutation=useMutation({
    mutationFn: ({ bilete, userid }: { bilete: TicketParams[]; userid: string }) =>
      addToBackCart(bilete, userid),
  });
  return mutation;
};


export function EraseCart() {
  const mutation= useMutation({
    mutationFn: (idparams: CommandClearParams) => RemoveAllFromCart(idparams.userid),
  });
  return mutation;
};