'use client';
import { get_client, get_volunteer } from "../APIs/users";
import { Client, Volunteer } from "../Types/User_Types";
import { useQuery } from "@tanstack/react-query";
import UserCard from "./UserCard";
import { useState } from "react";
import { useRouter } from "next/dist/client/components/navigation";



export function UserPagination({ Type }: { Type: string }) {
    const router = useRouter();
    let data: Client[] | Volunteer[] = [];
    let isLoading = false;
    let isError = false;
    if (Type === 'Users') {
        var pathname = '/admin/Users/Clienti';
        const { data = [], isLoading, isError } = useQuery<Client[]>({
            queryKey: ['get_users_by_type', { Type }],
            queryFn: get_client,
        });
    }
    else {
        var pathname = '/admin/Users/Voluntari';
        const { data = [], isLoading, isError } = useQuery<Volunteer[]>({
            queryKey: ['get_users_by_type', { Type }],
            queryFn: get_volunteer,
        });

    }
    const [currentPage, setCurrentPage] = useState(1);
    const pageSize = 10;
    if (isLoading) return <p>Loading...</p>;
    if (isError) return <p>Error loading Users</p>;


    const totalPages = Math.ceil(data.length / pageSize);
    const startIndex = (currentPage - 1) * pageSize;
    const currentUsers = data.slice(startIndex, startIndex + pageSize);

    const handlePrev = () => setCurrentPage((p) => Math.max(p - 1, 1));
    const handleNext = () => setCurrentPage((p) => Math.min(p + 1, totalPages));

    const handlePageClick = (page: number) => {
        setCurrentPage(page);
    };

    return (
        <div className="flex flex-col gap-6">

            {/* user cards */}
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
                {currentUsers.map((u) => (
                    <UserCard
                        key={u.id}
                        user={u}
                        onClick={() => router.push(pathname + `/${u.id}`)}
                    />
                ))}
            </div>

            {/* pagination controls */}
            <div className="flex justify-center items-center gap-3 mt-4">

                {/* Previous */}
                <button
                    onClick={handlePrev}
                    disabled={currentPage === 1}
                    className={`px-3 py-1 rounded 
                        ${currentPage === 1 ? "bg-gray-300" : "bg-gray-800 text-white"}
                    `}
                >
                    Prev
                </button>

                {/* Page numbers */}
                <div className="flex gap-2">
                    {Array.from({ length: totalPages }, (_, i) => i + 1).map((pg) => (
                        <button
                            key={pg}
                            onClick={() => handlePageClick(pg)}
                            className={`px-3 py-1 rounded 
                                ${pg === currentPage
                                    ? "bg-blue-600 text-white"
                                    : "bg-gray-200 hover:bg-gray-300"}
                            `}
                        >
                            {pg}
                        </button>
                    ))}
                </div>

                {/* Next */}
                <button
                    onClick={handleNext}
                    disabled={currentPage === totalPages}
                    className={`px-3 py-1 rounded 
                        ${currentPage === totalPages ? "bg-gray-300" : "bg-gray-800 text-white"}
                    `}
                >
                    Next
                </button>
            </div>
        </div>
    );
}