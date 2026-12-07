'use client'
import { useQuery } from '@tanstack/react-query';
import {  despre_noi } from "../APIs/home_page";
import { Despre_Noi } from '../../all/Types/typesHome';

type DespreNoiProps = {}
export default function DespreNoi({  }: DespreNoiProps) {
    const { data, isLoading, isError } = useQuery<Despre_Noi>({
        queryKey: ['despre_noi', { }],
        queryFn: despre_noi,
    });
    if (isLoading) return <p>Loading...</p>;
    if (isError) return <p>Error loading Despre Noi</p>;
    if (!data) return <p>Despre Noi nu Exista</p>;
    return (
       <div>
  <p className="max-w-3xl leading-relaxed text-indigo-100/80">{data.text}</p>
</div>
    );
}