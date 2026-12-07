'use client';
import AddArtistForm from '@/components/admin/Artist/Add_Artist_Form';
import ArtistsList from '@/components/admin/Artist/Artist_List';
import ArtistDetails, { ArtistId } from '@/components/admin/Artist/ArtistDetails';
import { useState } from 'react';


export default function ArtistsDashboardPage() {
const [mode, setMode] = useState('list');
const [id, setId] = useState<ArtistId | null>(null);


return (
<div className="max-w-4xl mx-auto">
{mode === 'list' && (
  <ArtistsList
    onSelectArtist={(id) => { setId(id); setMode('details'); }}
    onAddArtist={() => setMode('add')}
  />
)}

{mode === 'details' && id && (
  <ArtistDetails
    id={id}
    onBack={() => setMode('list')}
  />
)}
{mode === 'add' && <AddArtistForm onCreated={() => setMode('list')} onCancel={() => setMode('list')} />}
</div>
);
}