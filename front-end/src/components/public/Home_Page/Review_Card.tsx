'use client';
import React from "react";
import { Review } from "../../all/Types/typesHome";
import { useQuery } from '@tanstack/react-query';
import {review} from '../APIs/home_page';
type ReviewCards={
    number_reviews:number;
}
export default function ReviewCards({ number_reviews }: ReviewCards) {
    const { data, isLoading, isError } = useQuery<Review[]>({
    queryKey: ['review', { number_reviews }],
    queryFn: review,
  });
  if (isLoading) return <p>Loading...</p>;
  if (isError) return <p>Error loading Review Cards</p>;

  return (
    <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
  {data?.map((review, index) => (
    <div
      key={index}
      className="rounded-xl border border-white/10 bg-white/5 p-5 shadow-md shadow-indigo-500/10 backdrop-blur-sm transition duration-200 hover:-translate-y-1 hover:border-indigo-400/40 hover:shadow-lg hover:shadow-indigo-500/30"
    >
      <h3 className="mb-2 text-lg font-bold text-sky-300">{review.title}</h3>
      <p className="text-indigo-100/80">{review.body}</p>
    </div>
  ))}
</div>
  );
}
