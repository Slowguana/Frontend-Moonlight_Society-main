'use client';
import { useQuery } from '@tanstack/react-query';
export type ArtistId = string;
type ArtistDetailsProps = {
  id: ArtistId;           // the artist ID you want to load
  onBack: () => void;   // a function to go back
};
export default function ArtistDetails({ id, onBack }: ArtistDetailsProps) {
const { data, isLoading } = useQuery({ queryKey: ['artist', id], queryFn: async () => {
const res = await fetch(`/api/artists/${id}`); return res.json();
}});


if (isLoading) return <div className="p-4">Loading...</div>;
return (
<div className="p-4 space-y-4">
<button className="text-blue-500" onClick={onBack}>← Back</button>
<h2 className="text-2xl font-bold">{data.name}</h2>
<p className="text-gray-600">Genre: {data.genre}</p>
<p>{data.description}</p>
</div>
);
}