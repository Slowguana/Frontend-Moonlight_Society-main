// components/CreateTicketButton.tsx
"use client";

import { Button } from "@/components/public/misc/button";
import { useRouter } from "next/dist/client/components/navigation";



interface Props {
  eventId?: string;
}

export default function CreateTicketButton({ eventId }: Props) {
    const router = useRouter();
  const handleClick = () => {
    if (!eventId) return alert("Select an event first");
    router.push(`/Bilete/Create?eventId=${eventId}`);
    alert(`Navigate to create ticket for event ${eventId}`);
  };

  return (
    <div className="mt-4">
      <Button onClick={handleClick}>+ Create New Ticket</Button>
    </div>
  );
}
