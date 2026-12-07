export type UserBase = {
id: string;
name: string;
email: string;
phone?: string;
avatarUrl?: string;
createdAt: string;
type: 'client' | 'volunteer';
status: 'active' | 'pending' | 'suspended';
}


export type Client = UserBase & {
type: 'client';
orders?: Order[];
}


export type Volunteer = UserBase & {
type: 'volunteer';
role?: 'volunteer' | 'coordinator' | 'admin';
docs?: VolunteerDoc[];
hours?: number;
}


export type Order = {
id: string;
date: string;
total: number;
status: 'paid' | 'pending' | 'cancelled';
}


export type VolunteerDoc = {
id: string;
filename: string;
url: string;
uploadedAt: string;
}