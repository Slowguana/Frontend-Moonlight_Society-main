"use client";

//import { useState } from "react";
//import { User } from "@firebase/auth";
import EventsforUser from "@/components/public/Events/EventsDashboard";
import PointsAquisition from "@/components/public/User_Dashboard/Points";
import { useSendReview } from "@/components/public/APIs/Mutatii/UserPost";
import { useAuth } from "@/components/all/AuthContext";


export default function ReviewBox() {
  
  const { user } = useAuth(); //Set the user from context


  

  return (
    <div>
  <div><EventsforUser userId={user?.uid} type="upcoming" /></div>
  <div><EventsforUser userId={user?.uid} type="past" /></div>

  <div className="flex flex-col gap-2 w-full max-w-md mx-auto">
    {useSendReview()}
  </div>

  <div className="flex justify-center">
    <PointsAquisition userId={user?.uid} />
  </div>
</div>
  );
}
