export type MyEvent = {
  id: string;
  name: string;
  date: string;
  locatie: string;
  descriere: string;
  banner: string; // URL to image
  reguli: string; // URL to PDF
};

export type Ticket = {
  id: string;
  type: string;
  price: number;
  eventID:string;
};
export type TicketParams={
  bilet:Ticket;
  cantitate:number;
  eventName:string;
}