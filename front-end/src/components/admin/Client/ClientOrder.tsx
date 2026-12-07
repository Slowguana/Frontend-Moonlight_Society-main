import React from 'react';
import { Client } from '../Types/User_Types';


export default function ClientOrders({ client }: { client: Client }) {
  return (
    <div>
      <h3 className="font-semibold mb-2">Comenzi</h3>
      {client.orders?.length ? (
        <ul className="space-y-2">
          {client.orders.map(o => (
            <li key={o.id} className="p-2 border rounded">{o.id} — {o.total} RON — {o.status}</li>
          ))}
        </ul>
      ) : <div>Nicio comanda</div>}
    </div>
  );
}