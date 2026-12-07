import { useQuery, QueryFunctionContext } from '@tanstack/react-query';
import axios from 'axios';


export const event_ticket = async ({
  queryKey,
}: QueryFunctionContext) => {
  const [_key, { idEveniment }] = queryKey as [string, { idEveniment: string }];

  const url = `...`;
  
  /*const { data } = await axios.get(url, {
    params: { idEveniment } 
  });*/
const data=[
  {
    id: "t1",
    type: "Normal",
    price: 50,
    eventID: "1",
  },
  {
    id: "t2",
    type: "VIP",
    price: 150,
    eventID: "1",
  },
];
  return data;
};
