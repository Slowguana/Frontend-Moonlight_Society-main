'use client'
import { useQuery } from '@tanstack/react-query';
import { Points } from '../../all/Types/typesUser';
import { points } from '../APIs/UserDashboard';

type PointsProps={
    userId: string | undefined | null;
}
export default function PointsAquisition({userId}: PointsProps) {
    const { data, isLoading, isError } = useQuery<Points>({
            queryKey: ['points', { userId }],
            queryFn: points,
        });
        if (isLoading) return <p>Loading...</p>;
        if (isError) return <p>Error loading Points</p>;
        return (
            <div>
              <p>Number of Points: {data?.numberOfPoints}</p>  
            </div>
        );
}