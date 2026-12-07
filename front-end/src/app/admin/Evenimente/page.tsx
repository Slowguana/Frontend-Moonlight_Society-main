import UpComing_Events from '@/components/admin/NewEventsPagination';
import EventSearchBar from '../../../components/admin/EventSearchBar';


export default function Page() {
    return (
        <div>
            <div>
                <UpComing_Events />
            </div>
            <div>
                <EventSearchBar />
            </div>
        </div>
    );
}