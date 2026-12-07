import axios from "axios";
import { SearchFilters } from "../EventSearchBar";

export const fetchEvents = async (filters: SearchFilters) => {
    const params = new URLSearchParams(); // Fixed: was []
    
    if (filters.eventId) params.append('eventId', filters.eventId);
    if (filters.eventName) params.append('eventName', filters.eventName);
    if (filters.eventDate) params.append('eventDate', filters.eventDate);
    if (filters.eventLocation) params.append('eventLocation', filters.eventLocation);
    if (filters.eventArtist) params.append('eventArtist', filters.eventArtist);
    
    const response = await axios.get(`...`);
    
  
    
    return response.data;
};

export const new_events_list_admin = async () => {
    const response = await axios.get(`...`);   
    return response.data;
}
