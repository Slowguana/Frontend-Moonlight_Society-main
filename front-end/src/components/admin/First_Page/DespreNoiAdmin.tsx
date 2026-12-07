'use client'
import { useQuery } from '@tanstack/react-query';
import { despre_noi } from '../../public/APIs/home_page';
import { Despre_Noi } from '../../all/Types/typesHome';

type DespreNoiProps = {}
export default function DespreNoiAdmin({  }: DespreNoiProps) {
    const { data, isLoading, isError } = useQuery<Despre_Noi>({
        queryKey: ['despre_noi', { }],
        queryFn: despre_noi,
    });
    if (isLoading) return <p>Loading...</p>;
    if (isError) return <p>Error loading Despre Noi</p>;
    return (
        <div>
          <p>{data?.text}</p>  
        </div>
    );
}