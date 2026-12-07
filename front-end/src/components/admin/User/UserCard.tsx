import React from 'react';

import * as Avatar from '@radix-ui/react-avatar';
import { UserBase } from '../Types/User_Types';


export default function UserCard({ user, onClick }: { user: UserBase; onClick?: () => void }) {
return (
<div className="border rounded p-3 hover:shadow cursor-pointer" onClick={onClick}>
<div className="flex items-center gap-3">
<Avatar.Root className="w-12 h-12 bg-gray-200 rounded-full flex items-center justify-center">
<Avatar.Fallback>{user.name[0]}</Avatar.Fallback>
</Avatar.Root>
<div>
<div className="font-medium">{user.name}</div>
<div className="text-sm text-gray-500">{user.email}</div>
</div>
</div>
<div className="mt-2 text-xs">{user.type} • {user.status}</div>
</div>
);
}