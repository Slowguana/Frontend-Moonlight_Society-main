import axios from 'axios';
import { QueryFunctionContext } from '@tanstack/react-query';
import { UserReviewParams } from '../../all/Types/typesUser';

export const points = async ({
  queryKey,
}: QueryFunctionContext) => {

  const [_key, { id_user }] = queryKey as [
    string,
    { id_user: string }
  ];
  let params = { id_user }
  let url = '.......'; // default endpoint

  /*const { data } = await axios.get(url, {
    params,
  });*/
  const data = { numberOfPoints: 20 };
  return data;
};

export const SendReview = async (review: UserReviewParams) => {
  console.log("Sending review");
  const { data } = await axios.post('...', { review });

  return data;
}

export const events_by_userid = async ({
  queryKey,
}: QueryFunctionContext) => {

  const [_key, { userId, type }] = queryKey as [
    string,
    { userId: string; type: "upcoming" | "past" }
  ];
  let params = { userId, type };
  let url = '.......'; // default endpoint

  /*const { data } = await axios.get(url, {
    params,
  });*/
  let data = [] as any[];
  if (params.type === "upcoming") {
     data = [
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
      },];
  }
  else if (params.type === "past") {
    data = [
      {
        id: "5",
        name: "Jazz Night",
        date: "2024-12-15",
        locatie: "Blue Note, București",
        descriere: "Noapte de jazz live cu muzicieni locali.",
        banner: "/images/events/jazz-night-banner.jpg",
        reguli: "/docs/jazz-night-reguli.pdf"
      },
      {
        id: "6",
        name: "Festivalul Muzical Internațional",
        date: "2024-07-20",
        locatie: "Parcul Cismigiu, București",
        descriere: "Festival anual de muzică internațională cu artisti din toate coloanele.",
        banner: "/images/events/international-music-festival-banner.jpg",
        reguli: "/docs/international-music-festival-reguli.pdf"
      },
    ];
  }
  return data;
};

