'use client';
import { events_by_userid } from "../APIs/UserDashboard";
import EventsPagination from "./EventsPagination";
import { MyEvent } from "../../all/Types/typesEvenimente";
import { useQuery } from '@tanstack/react-query';
type DashboardEventsProps = {
    userId: string | undefined;
    type: "upcoming" | "past";
}
export default function EventsDashboard({ userId, type}:DashboardEventsProps) {
    const { data, isLoading, isError } = useQuery<MyEvent[]>({
    queryKey: ['events_by_userid', { userId, type }],
    queryFn: events_by_userid,
  });
  if (isLoading) return <p>Loading...</p>;
  if (isError) return <p>Error loading events</p>;
  return (
    <div className="pt-24">
  <p className="mb-4 text-center text-xl font-semibold text-sky-300">
    {type === "upcoming"
      ? "Evenimentele tale viitoare"
      : "Evenimentele tale trecute"}
  </p>
  <EventsPagination events={data ? data : []} itemsPerPage={5} />
</div>
  );
}