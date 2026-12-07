import axios from "axios";
import { QueryFunctionContext } from '@tanstack/react-query';
import { Client, Volunteer } from "../Types/User_Types";



export const get_volunteer = async ({
  queryKey,
}: QueryFunctionContext) => {

  const [_key, { Type }] = queryKey as [
    string,
    { Type: string }
  ];
  let url = '...';

  let data: Volunteer[]
  data = [
    {
      id: "1",
      name: 'Ion',
      email: 'abc@ex.com',
      phone: '07.........',
      avatarUrl: 'none',
      createdAt: '10.10.2025',
      type: 'volunteer',
      status: 'active',
      role: 'volunteer',
      hours: 120,
      docs: []
    },
    {
      id: "2",
      name: 'Nom',
      email: 'ajbc@ex.com',
      phone: '07.........',
      avatarUrl: 'none',
      createdAt: '10.10.2025',
      type: 'volunteer',
      status: 'active',
      role: 'volunteer',
      hours: 120,
      docs: [],
    },
    {
      id: "3",
      name: 'Jon',
      email: 'cabc@ex.com',
      phone: '07.........',
      avatarUrl: 'none',
      createdAt: '10.10.2025',
      type: 'volunteer',
      status: 'active',
      role: 'volunteer',
      hours: 120,
      docs: []
    },
    {
      id: "4",
      name: 'Ionel',
      email: 'abs@ex.com',
      phone: '075........',
      avatarUrl: 'none',
      createdAt: '10.10.2025',
      type: 'volunteer',
      status: 'active',
      role: 'volunteer',
      hours: 120,
      docs: []
    },
  ]



return data;
  /* if (Type === 'Voluntari') {
     //url = '...';
   }*/
  //const { data } = await axios.get(url);


  
};
export const get_client = async ({
  queryKey,
}: QueryFunctionContext) => {

  const [_key, { Type }] = queryKey as [
    string,
    { Type: string }
  ];

  let url = '...';


  let data: Client[]
  data = [
    {
      id: "1",
      name: 'Ion',
      email: 'abc@ex.com',
      phone: '07.........',
      avatarUrl: 'none',
      createdAt: '10.10.2025',
      type: 'client',
      status: 'active',
      orders: []
    },
    {
      id: "2",
      name: 'Nom',
      email: 'ajbc@ex.com',
      phone: '07.........',
      avatarUrl: 'none',
      createdAt: '10.10.2025',
      type: 'client',
      status: 'active',
      orders: [
        {
          id: '1',
          date: '10.11.2025',
          total: 200,
          status: 'paid'
        },
        {
          id: '2',
          date: '10.11.2025',
          total: 230,
          status: 'pending'
        },
      ]
    },
    {
      id: "3",
      name: 'Jon',
      email: 'cabc@ex.com',
      phone: '07.........',
      avatarUrl: 'none',
      createdAt: '10.10.2025',
      type: 'client',
      status: 'active',
      orders: []
    },
    {
      id: "4",
      name: 'Ionel',
      email: 'abs@ex.com',
      phone: '075........',
      avatarUrl: 'none',
      createdAt: '10.10.2025',
      type: 'client',
      status: 'active',
      orders: []
    },
  ]


return data;
/* if (Type === 'Voluntari') {
   //url = '...';
 }*/
//const { data } = await axios.get(url);

};


export const get_user_by_id = async ({
  queryKey,
}: QueryFunctionContext) => {

  const [_key, { userId, Type }] = queryKey as [
    string,
    {
      userId: string,
      Type: string
    }
  ];
  let url = '...';
  /*if (Type === 'Voluntari') {
    url = '...';
  } // default endpoint
  const params = { userId: userId };
  const { data } = await axios.get(url, { params });*/
  let data: Client
  data =
  {
    id: "4",
    name: 'Ionel',
    email: 'abs@ex.com',
    phone: '075........',
    avatarUrl: 'none',
    createdAt: '10.10.2025',
    type: 'client',
    status: 'active',
    orders: []
  }


  return data;
};