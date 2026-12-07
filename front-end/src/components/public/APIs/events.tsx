import axios from 'axios';
import { QueryFunctionContext } from '@tanstack/react-query';

export const arhiva_events_list = async ({
  queryKey,
}: QueryFunctionContext) => {
  const [_key, params] = queryKey as [string, { pageSize: number; page: number }];

  const { data } = await axios.get('http://localhost:8080/api/evenimente/arhiva', {
    params,
  });

  return data;
};

export const new_events_list = async ({
  queryKey,
}: QueryFunctionContext) => {

  const [_key, { pageSize, pageNumber, paginaTip }] = queryKey as [
    string,
    { pageSize: number; pageNumber: number; paginaTip: string }
  ];
  let params = { pageSize, pageNumber }
  let url = 'http://localhost:8080/api/evenimente'; // default endpoint
  if (paginaTip === 'Arhivate') {
    url = 'http://localhost:8080/api/evenimente/arhiva';
  }
  /*const { data } = await axios.get(url, {
    params,
  });*/
  const data= [
  {
    id: "1",
    name: "Neon Party",
    date: "2025-01-15",
    locatie: "Club Pulse, București",
    descriere: "Petrecere cu tematică neon, lumini UV și body painting.",
    banner: "/images/events/neon-party-banner.jpg",
    reguli: "/docs/neon-party-reguli.pdf"
  },
  {
    id: "2",
    name: "Silent Disco",
    date: "2025-02-10",
    locatie: "Sky Lounge, Brașov",
    descriere: "Fiecare participant primește căști wireless și poate selecta canalul muzical dorit.",
    banner: "/images/events/silent-disco-banner.jpg",
    reguli: "/docs/silent-disco-reguli.pdf"
  },
  {
    id: "3",
    name: "Masquerade Gala",
    date: "2025-03-05",
    locatie: "Palatul Bragadiru, București",
    descriere: "Bal elegant cu costume și măști tematice.",
    banner: "/images/events/masquerade-banner.jpg",
    reguli: "/docs/masquerade-reguli.pdf"
  },
  {
    id: "4",
    name: "80's Retro Night",
    date: "2025-03-22",
    locatie: "Vintage Pub, Cluj",
    descriere: "Petrecere inspirată din cultura anilor 80: rock, disco și muzică synthwave.",
    banner: "/images/events/retro-night-banner.jpg",
    reguli: "/docs/retro-night-reguli.pdf"
  },
  {
    id: "5",
    name: "Beach Festival",
    date: "2025-06-01",
    locatie: "Mamaia Beach",
    descriere: "Festival open-air, DJ internaționali și foc de artificii.",
    banner: "/images/events/beach-festival-banner.jpg",
    reguli: "/docs/beach-festival-reguli.pdf"
  },
  {
    id: "6",
    name: "Halloween Rave",
    date: "2025-10-30",
    locatie: "Subsol Industrial, București",
    descriere: "Petrecere intensă, decoruri horror și costume obligatorii.",
    banner: "/images/events/halloween-rave-banner.jpg",
    reguli: "/docs/halloween-rave-reguli.pdf"
  },
  {
    id: "7",
    name: "Snow Party",
    date: "2025-12-20",
    locatie: "Poiana Brașov",
    descriere: "DJ, lumini și băuturi fierbinți pe pârtie.",
    banner: "/images/events/snow-party-banner.jpg",
    reguli: "/docs/snow-party-reguli.pdf"
  },
  {
    id: "8",
    name: "Open Mic & Stand-up",
    date: "2025-04-12",
    locatie: "The Stage Cafe, Timișoara",
    descriere: "Seară de stand-up storytelling și improvizație.",
    banner: "/images/events/open-mic-banner.jpg",
    reguli: "/docs/open-mic-reguli.pdf"
  },
  {
    id: "9",
    name: "Rooftop Chill Session",
    date: "2025-05-26",
    locatie: "Rooftop Garden, Iași",
    descriere: "Live DJ chill house, cocktailuri și apus panoramic.",
    banner: "/images/events/rooftop-session-banner.jpg",
    reguli: "/docs/rooftop-session-reguli.pdf"
  },
];

  return data;
};
export const event_by_id=async({
  queryKey,
}: QueryFunctionContext) =>{const [_key, params] = queryKey as [string, {idevent:string }];;

  //const { data } = await axios.get(`http://localhost:8080/api/evenimente/${params.idevent}`);
const data= 
  {
    id: "1",
    name: "Neon Party",
    date: "2025-01-15",
    locatie: "Club Pulse, București",
    descriere: "Petrecere cu tematică neon, lumini UV și body painting.",
    banner: "/images/events/neon-party-banner.jpg",
    reguli: "/docs/neon-party-reguli.pdf"
  };
  return data;
};



export const arhivare_event = async (id: string) => {
  const { data } = await axios.post(`http://localhost:8080/api/evenimente/${id}`);
  return data;
}