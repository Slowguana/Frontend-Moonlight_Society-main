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
      className="rounded-lg border bg-white p-4 shadow transition-shadow duration-200 hover:shadow-lg"
    >
      <h3 className="mb-2 text-lg font-bold">{review.title}</h3>
      <p className="text-gray-700">{review.body}</p>
    </div>
  ))}
</div>
  );
}
