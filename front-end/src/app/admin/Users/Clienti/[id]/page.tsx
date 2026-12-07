'use client'

import { get_user_by_id } from '@/components/admin/APIs/users';
import { downloadOrderPDF } from '@/components/admin/Misc/PDF_Download';
import { Client } from '@/components/admin/Types/User_Types';
import { useQuery } from '@tanstack/react-query';
import { useParams, useRouter } from 'next/navigation';
import React from 'react';


export default function UserPage() {
    const router = useRouter();
    const params = useParams();
    const userId = params.id;
    const Type="Users";
    const { data: user, isLoading: loadingUser } = useQuery<Client>({
        queryKey: ["get_user_by_id", { userId, Type }],
        queryFn: get_user_by_id,
    });
    if (loadingUser) return <p>Loading...</p>;
    if (!user) return <p>User not found</p>;
    return (
        <div className="max-w-2xl mx-auto p-6 bg-white rounded-lg shadow">

            {/* Header */}
            <div className="flex items-center gap-4">
                <div className="w-16 h-16 rounded-full bg-gray-200 flex items-center justify-center text-2xl font-bold">
                    {user.avatarUrl ? (
                        // eslint-disable-next-line @next/next/no-img-element
                        <img src={user.avatarUrl} alt="avatar" className="w-full h-full rounded-full object-cover" />
                    ) : (
                        user.name[0]
                    )}
                </div>

                <div>
                    <h1 className="text-xl font-semibold">{user.name}</h1>
                    <p className="text-gray-600">{user.email}</p>
                    {user.phone && <p className="text-gray-600">{user.phone}</p>}

                    <span className={`
        inline-block mt-2 px-2 py-1 text-xs rounded 
        ${user.status === "active" ? "bg-green-100 text-green-700" : ""}
        ${user.status === "pending" ? "bg-yellow-100 text-yellow-700" : ""}
        ${user.status === "suspended" ? "bg-red-100 text-red-700" : ""}
      `}>
                        {user.status}
                    </span>
                </div>
            </div>

            {/* Divider */}
            <hr className="my-6" />

            {/* Details */}
            <div className="space-y-3 text-sm">
                <div className="flex justify-between">
                    <span className="font-medium">User ID:</span>
                    <span className="text-gray-700">{user.id}</span>
                </div>

                <div className="flex justify-between">
                    <span className="font-medium">Type:</span>
                    <span className="text-gray-700 capitalize">{user.type}</span>
                </div>

                <div className="flex justify-between">
                    <span className="font-medium">Created At:</span>
                    <span className="text-gray-700">
                        {new Date(user.createdAt).toLocaleDateString()}
                    </span>
                </div>
            </div>

            {/* Orders (Client Only) */}
            {user.type === "client" && (
                <div className="mt-8">
                    <h2 className="text-lg font-semibold mb-3">Orders</h2>

                    {user.orders && user.orders.length > 0 ? (
                        <ul className="space-y-3">
                            {user.orders.map((order: any) => (
                                <li key={order.id} className="border p-3 rounded-md">
                                    <div className="flex justify-between text-sm">
                                        <span className="font-medium">Order ID:</span>
                                        <span>{order.id}</span>
                                    </div>

                                    <div className="flex justify-between text-sm">
                                        <span className="font-medium">Amount:</span>
                                        <span>{order.amount} RON</span>
                                    </div>

                                    <div className="flex justify-between text-sm mb-3">
                                        <span className="font-medium">Created:</span>
                                        <span>{new Date(order.createdAt).toLocaleDateString()}</span>
                                    </div>

                                    <button
                                        onClick={() => downloadOrderPDF(order.id, user.name)}
                                        className="px-3 py-1 text-sm bg-blue-600 text-white rounded hover:bg-blue-700"
                                    >
                                        Download PDF
                                    </button>
                                </li>

                            ))}
                        </ul>
                    ) : (
                        <p className="text-sm text-gray-500">This client has no orders.</p>
                    )}
                </div>
            )}

        </div>
    );
}