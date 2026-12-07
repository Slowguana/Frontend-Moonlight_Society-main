'use client';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
type AddArtistFormProps = {
  onCreated: () => void;
  onCancel: () => void;
};
type NewArtist = {
  name: string;
  genre: string;
  description: string;
};
export default function AddArtistForm({ onCreated, onCancel }: AddArtistFormProps) {
const [form, setForm] = useState({ name: '', genre: '', description: '' });
const qc = useQueryClient();


const mutation = useMutation({
  mutationFn: async (payload: NewArtist) => {
    const res = await fetch('/api/artists', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload)
    });
    return res.json();
  },
  onSuccess: () => {
    qc.invalidateQueries({ queryKey: ['artists'] });
    onCreated();
  }
});



function submit(e: React.FormEvent<HTMLFormElement>) {
  e.preventDefault();
  mutation.mutate(form);
}


return (
<form className="p-4 space-y-4" onSubmit={submit}>
<h2 className="text-xl font-bold">Add Artist</h2>
<input className="border p-2 w-full rounded" placeholder="Name" value={form.name} onChange={e => setForm({ ...form, name: e.target.value })} />
<input className="border p-2 w-full rounded" placeholder="Genre" value={form.genre} onChange={e => setForm({ ...form, genre: e.target.value })} />
<textarea className="border p-2 w-full rounded" placeholder="Description" value={form.description} onChange={e => setForm({ ...form, description: e.target.value })} />
<div className="flex gap-2">
<button className="px-4 py-2 bg-blue-600 text-white rounded" type="submit">Create</button>
<button type="button" className="px-4 py-2 bg-gray-300 rounded" onClick={onCancel}>Cancel</button>
</div>
</form>
);
}