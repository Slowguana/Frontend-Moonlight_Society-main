'use client'
import { useQuery } from '@tanstack/react-query';
import { PartyImage } from '../../all/Types/typesHome';
import { poze_party } from '../APIs/home_page';
//import "slick-carousel/slick/slick.css";
//import "slick-carousel/slick/slick-theme.css";

type GridPozeProps = {
    carouselSize: number;
}

export default function Grid_Poze_Party({ carouselSize }: GridPozeProps) {
    const { data, isLoading, isError } = useQuery<PartyImage[]>({
        queryKey: ['poze_party', { carouselSize }],
        queryFn: poze_party,
    });
    if (isLoading) return <p>Loading...</p>;
    if (isError) return <p>Error loading Poze</p>;
    return (
        <div>
            {data?.map((event) => (
                <div className="cursor-pointer border p-2 rounded hover:bg-gray-100">
                    <img src={event.imageUrl} alt={event.altText} className="w-full h-auto" />
                </div>
            ))}
        </div>
    );
}