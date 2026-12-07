
"use client" 
import { get_user_by_id } from '@/components/admin/APIs/users';
import { downloadPdf } from '@/components/admin/Misc/PDF_Download';
import { Volunteer } from '@/components/admin/Types/User_Types';
import { useQuery } from '@tanstack/react-query';
import { useParams, useRouter } from 'next/navigation';
import React from 'react';


export default function UserPage() {
    const router = useRouter();
    const params = useParams();
    const userId = params.id;
    const Type="Voluntari";
    const { data: volunteer, isLoading: loadingUser } = useQuery<Volunteer>({
        queryKey: ["get_user_by_id", { userId, Type }],
        queryFn: get_user_by_id,
    });
    if (loadingUser) return <p>Loading...</p>;
    if (!volunteer) return <p>User not found</p>;
    return (
        <div className="max-w-2xl mx-auto bg-white shadow rounded p-6 space-y-6">

  {/* Header Voluntar */}
  <div className="flex items-center gap-4">
    <div className="w-16 h-16 bg-gray-200 rounded-full flex items-center justify-center text-xl font-semibold">
      {volunteer.name[0]}
    </div>
    <div>
      <h2 className="text-2xl font-bold">{volunteer.name}</h2>
      <p className="text-gray-600">{volunteer.email}</p>
      {volunteer.phone && <p className="text-gray-600">{volunteer.phone}</p>}
    </div>
  </div>

  {/* Status & Rol */}
  <div className="p-4 bg-gray-50 rounded border">
    <p><strong>Status:</strong> {volunteer.status}</p>
    <p><strong>Rol:</strong> {volunteer.role ?? "Nespecificat"}</p>
    <p><strong>Ore lucrate:</strong> {volunteer.hours ?? 0}</p>
    <p><strong>Membru din:</strong> {new Date(volunteer.createdAt).toLocaleDateString()}</p>
  </div>

  {/* Documente urcate */}
  <div>
    <h3 className="text-xl font-semibold mb-2">Documente</h3>

    {volunteer.docs && volunteer.docs.length > 0 ? (
      <ul className="space-y-2">
        {volunteer.docs.map(doc => (
          <li 
  key={doc.id} 
  className="flex items-center justify-between bg-gray-100 p-3 rounded"
>
  <div>
    <p className="font-medium">{doc.filename}</p>
    <p className="text-xs text-gray-500">
      Urcat la: {new Date(doc.uploadedAt).toLocaleDateString()}
    </p>
  </div>

  <button
    onClick={() => downloadPdf(doc.url, doc.filename)}
    className="px-3 py-1 bg-blue-600 text-white text-sm rounded hover:bg-blue-700"
  >
    Descarcă
  </button>
</li>

        ))}
      </ul>
    ) : (
      <p className="text-gray-500">Niciun document încărcat.</p>
    )}
  </div>

</div>

    );
}