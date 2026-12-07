//Vede ce userii exista, care e rolul acestora si ii poate modificaimport React, { useState } from 'react';
'use client'
import { UserPagination } from '@/components/admin/User/UserPagination';



export default function ClientPage() {
const type="Users";




return (
<div className="p-6">
<div className="flex justify-between items-center mb-4">
<h1 className="text-2xl font-bold">Users</h1>
</div>
<div>
    <UserPagination Type={type}/>
</div>
</div>
);
}