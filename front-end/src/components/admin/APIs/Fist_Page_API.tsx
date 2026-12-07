import { Despre_Noi } from '@/components/all/Types/typesHome';
import { dataDespreNoi } from '@/components/public/APIs/home_page';
import { useQuery, QueryFunctionContext } from '@tanstack/react-query';
import axios from 'axios';


export const reviews = async ({
  queryKey,
}: QueryFunctionContext) => {
  const [_key] = queryKey as [string];

  const url = `http://localhost:8080/api/...`;
  
  //const { data } = await axios.get(url);
  const data= [{
    id:"abc",
    title: "Fain",
    body: "test",
    rating:5,
},
{
    id:"abd",
    title: "Fain foarte",
    body: "test 1",
    rating:2,
},
{
    id:"abe",
    title: "Fain placut",
    body: "test 2",
    rating:3,
},
{
    id:"abf",
    title: "Fain placut",
    body: "test 2",
    rating:1,
},
{
    id:"abg",
    title: "Fain placut",
    body: "ceva ceva ceva ceva ceva ceva ceva cevaceva ceva ceva ceva ceva ceva ceva ceva ceva ceva ceva ceva",
    rating:4,
},
]
  return data;
};

export const poze = async ({
  queryKey,
}: QueryFunctionContext) => {
  const [_key] = queryKey as [string];

  const url = `http://localhost:8080/api/...`;

  const { data } = await axios.get(url);

  return data;
};

export const SendDespreNoi = async (text:Despre_Noi) => {
  /*const { data } = await axios.post(`http://localhost:8080/...`, {
    text
  });*/
  
  const data=200;
  return data;
}