'use client';
import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { MyEvent } from '../all/Types/typesEvenimente';
import { fetchEvents } from './APIs/Events';
export interface SearchFilters {
    eventId?: string;
    eventName?: string;
    eventDate?: string;
    eventLocation?: string;
    eventArtist?: string;
}
type SearchEvent = MyEvent & {
    artistNames: string[];
};




export default function EventSearchBar() {
    const [filters, setFilters] = useState<SearchFilters>({
        eventId: '',
        eventName: '',
        eventDate: '',
        eventLocation: '',
        eventArtist: '',
    });
    const [activeFilters, setActiveFilters] = useState<SearchFilters>({});

    // TanStack Query
    const { data: events, isLoading, isError, error } = useQuery<SearchEvent[]>({
        queryKey: ['events', activeFilters],
        queryFn: ({ queryKey }) => {
            const [, filters] = queryKey; // Extract filters from queryKey
            return fetchEvents(filters as SearchFilters);
        },
        enabled: Object.keys(activeFilters).length > 0,
    });

    const handleSearch = () => {
        // Only include non-empty filters
        const nonEmptyFilters: SearchFilters = {};

        if (filters.eventId?.trim()) nonEmptyFilters.eventId = filters.eventId.trim();
        if (filters.eventName?.trim()) nonEmptyFilters.eventName = filters.eventName.trim();
        if (filters.eventDate?.trim()) nonEmptyFilters.eventDate = filters.eventDate.trim();
        if (filters.eventLocation?.trim()) nonEmptyFilters.eventLocation = filters.eventLocation.trim();
        if (filters.eventArtist?.trim()) nonEmptyFilters.eventArtist = filters.eventArtist.trim();

        setActiveFilters(nonEmptyFilters);
    };

    const handleClear = () => {
        setFilters({
            eventId: '',
            eventName: '',
            eventDate: '',
            eventLocation: '',
            eventArtist: '',
        });
        setActiveFilters({});
    };

    return (
        <div className="max-w-6xl mx-auto p-6 space-y-6">
            <h1 className="text-3xl font-bold text-gray-800">Event Search</h1>

            {/* Search Form */}
            <div className="bg-white rounded-lg shadow-md p-6 space-y-4">
                <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                    <div>
                        <label className="block text-sm font-medium text-gray-700 mb-1">
                            Event ID
                        </label>
                        <input
                            type="text"
                            placeholder="Enter event ID"
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            value={filters.eventId}
                            onChange={(e) => setFilters({ ...filters, eventId: e.target.value })}
                        />
                    </div>

                    <div>
                        <label className="block text-sm font-medium text-gray-700 mb-1">
                            Event Name
                        </label>
                        <input
                            type="text"
                            placeholder="Enter event name"
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            value={filters.eventName}
                            onChange={(e) => setFilters({ ...filters, eventName: e.target.value })}
                        />
                    </div>

                    <div>
                        <label className="block text-sm font-medium text-gray-700 mb-1">
                            Event Date
                        </label>
                        <input
                            type="date"
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            value={filters.eventDate}
                            onChange={(e) => setFilters({ ...filters, eventDate: e.target.value })}
                        />
                    </div>

                    <div>
                        <label className="block text-sm font-medium text-gray-700 mb-1">
                            Location
                        </label>
                        <input
                            type="text"
                            placeholder="Enter location"
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            value={filters.eventLocation}
                            onChange={(e) => setFilters({ ...filters, eventLocation: e.target.value })}
                        />
                    </div>

                    <div>
                        <label className="block text-sm font-medium text-gray-700 mb-1">
                            Artist
                        </label>
                        <input
                            type="text"
                            placeholder="Enter artist name"
                            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                            value={filters.eventArtist}
                            onChange={(e) => setFilters({ ...filters, eventArtist: e.target.value })}
                        />
                    </div>
                </div>

                <div className="flex gap-3">
                    <button
                        onClick={handleSearch}
                        className="px-6 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors font-medium"
                    >
                        Search
                    </button>
                    <button
                        onClick={handleClear}
                        className="px-6 py-2 bg-gray-200 text-gray-700 rounded-md hover:bg-gray-300 transition-colors font-medium"
                    >
                        Clear
                    </button>
                </div>
            </div>

            {/* Results */}
            <div className="bg-white rounded-lg shadow-md p-6">
                {Object.keys(activeFilters).length === 0 ? (
                    <p className="text-gray-500 text-center py-8">
                        Enter search criteria and click Search to find events
                    </p>
                ) : isLoading ? (
                    <p className="text-gray-500 text-center py-8">Loading events...</p>
                ) : isError ? (
                    <p className="text-red-500 text-center py-8">
                        Error: {error instanceof Error ? error.message : 'Failed to load events'}
                    </p>
                ) : events && events.length > 0 ? (
                    <div className="space-y-3">
                        <h2 className="text-xl font-semibold text-gray-800 mb-4">
                            Found {events.length} event(s)
                        </h2>
                        {events.map((event) => (
                            <div
                                key={event.id}
                                className="p-4 border border-gray-200 rounded-lg hover:border-blue-400 transition-colors"
                            >
                                <div className="flex justify-between items-start">
                                    <div>
                                        <h3 className="font-semibold text-lg text-gray-800">
                                            {event.name}
                                        </h3>
                                        <p className="text-sm text-gray-600 mt-1">
                                            <span className="font-medium">Artist:</span> {event.artistNames.join(', ')}
                                        </p>
                                        <p className="text-sm text-gray-600">
                                            <span className="font-medium">Date:</span> {event.date}
                                        </p>
                                        <p className="text-sm text-gray-600">
                                            <span className="font-medium">Location:</span> {event.locatie}
                                        </p>
                                    </div>
                                    <span className="text-xs text-gray-400">ID: {event.id}</span>
                                </div>
                            </div>
                        ))}
                    </div>
                ) : (
                    <p className="text-gray-500 text-center py-8">No events found</p>
                )}
            </div>
        </div>
    );
}