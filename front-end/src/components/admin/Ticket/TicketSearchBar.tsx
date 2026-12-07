// components/EventSearchBar.tsx
"use client";
import { useState, useEffect } from "react";
import axios from "axios";

interface Event {
  id: string;
  name: string;
}

interface Props {
  onEventSelected: (eventId: string) => void;
}

export default function TicketSearchBar({ onEventSelected }: Props) {
  const [query, setQuery] = useState("");
  const [suggestions, setSuggestions] = useState<Event[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!query) return setSuggestions([]);
    const handler = setTimeout(async () => {
      setLoading(true);
      try {
        const { data } = await axios.get(`/api/events/search?query=${query}`);
        setSuggestions(data);
      } catch (err) {
        console.error(err);
      } finally {
        setLoading(false);
      }
    }, 300);

    return () => clearTimeout(handler);
  }, [query]);

  return (
    <div className="relative w-full max-w-md">
      {/* Native input */}
      <input
        type="text"
        placeholder="Search event by name or ID..."
        value={query}
        onChange={(e) => setQuery(e.target.value)}
        className="w-full border border-gray-300 rounded px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-400"
      />

      {/* Suggestions dropdown */}
      {suggestions.length > 0 && (
        <ul className="absolute z-10 w-full bg-white border rounded shadow mt-1 max-h-60 overflow-y-auto">
          {suggestions.map((event) => (
            <li
              key={event.id}
              className="cursor-pointer p-2 hover:bg-gray-100"
              onClick={() => {
                onEventSelected(event.id);
                setQuery(event.name);
                setSuggestions([]);
              }}
            >
              {event.name} (ID: {event.id})
            </li>
          ))}
        </ul>
      )}

      {loading && (
        <div className="absolute top-full mt-1 text-sm text-gray-500">
          Loading...
        </div>
      )}
    </div>
  );
}
