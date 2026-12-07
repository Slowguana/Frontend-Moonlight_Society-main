'use client';
import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
type ArtistId = string;
type ArtistsListProps = {
  onSelectArtist: (id: ArtistId) => void;
  onAddArtist: () => void;
};
export type Artist = {
  id: ArtistId;
  name: string;
  genre: string;
  description?: string;
};
export default function ArtistsList({
  onSelectArtist,
  onAddArtist
}: ArtistsListProps) {
const [search, setSearch] = useState('');
const { data, isLoading } = useQuery<Artist[]>({
  queryKey: ['artists'],
  queryFn: async () => {
    const res = await fetch('/api/artists');
    return res.json() as Promise<Artist[]>;
  }
});



if (isLoading) return <div>Loading artists...</div>;
const artists = data?.filter(a => a.name.toLowerCase().includes(search.toLowerCase()));


return (
<div className="p-4 space-y-4">
<div className="flex gap-2">
<input className="border p-2 rounded w-full" placeholder="Search artists..." value={search} onChange={(e) => setSearch(e.target.value)} />
<button className="px-4 py-2 bg-blue-600 text-white rounded" onClick={onAddArtist}>Add Artist</button>
</div>
<table className="min-w-full border rounded">
<thead><tr className="border-b bg-gray-100"><th className="p-2 text-left">Name</th><th className="p-2 text-left">Genre</th><th className="p-2 text-left">Actions</th></tr></thead>
<tbody>
{artists?.map(artist => (
<tr key={artist.id} className="border-b hover:bg-gray-50">
<td className="p-2">{artist.name}</td>
<td className="p-2">{artist.genre}</td>
<td className="p-2"><button className="text-blue-500" onClick={() => onSelectArtist(artist.id)}>View</button></td>
</tr>
))}
</tbody>
</table>
</div>
);
}