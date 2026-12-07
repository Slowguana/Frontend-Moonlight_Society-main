import axios from 'axios';
import { QueryFunctionContext } from '@tanstack/react-query';

export const review = async ({
  queryKey,
}: QueryFunctionContext) => {

  const [_key, { reviews_number }] = queryKey as [
    string,
    { reviews_number: number }
  ];
  let params = { reviews_number }
  let url = 'http://localhost:8080/api/...'; // default endpoint

  /*const { data } = await axios.get(url, {
    params,
  });*/
  const data= [
  {
    id: "r1",
    title: "Amazing experience!",
    body: "Everything was organized perfectly. I loved the energy and the atmosphere!",
    rating: 5,
  },
  {
    id: "r2",
    title: "Really fun",
    body: "Great music and friendly staff. I would definitely come again.",
    rating: 4,
  },
  {
    id: "r3",
    title: "Could be better",
    body: "The event was okay, but there was a bit too much waiting time.",
    rating: 3,
  },
];

  return data;
};

export const poze_party = async ({
  queryKey,
}: QueryFunctionContext) => {

  const [_key, { poze_number }] = queryKey as [
    string,
    { poze_number: number }
  ];
  let params = { poze_number }
  let url = 'http://localhost:8080/api/.....'; // default endpoint

  /*const { data } = await axios.get(url, {
    params,
  });*/
 const data = [
  {
    id: "1",
    imageUrl: "/Image1.jpg",
    altText: "People dancing at a party with colorful lights"
  },
  {
    id: "2",
    imageUrl: "/Image2.jpg",
    altText: "Close-up of confetti falling during celebration"
  },
  {
    id: "3",
    imageUrl: "/Image3.jpg",
    altText: "DJ mixing music at a club"
  }
];

  return data;
};
export const dataDespreNoi = {
  id: "1",
  text:"Nimic",
}
export const despre_noi = async ({
  queryKey,
}: QueryFunctionContext) => {

  const [_key, { }] = queryKey as [
    string,
    {}
  ];
  let params = {}
  let url = 'http://localhost:8080/api/settings/description'; // default endpoint

 /* const { data } = await axios.get(url, {
    params,
  });*/
  
  return dataDespreNoi;
};