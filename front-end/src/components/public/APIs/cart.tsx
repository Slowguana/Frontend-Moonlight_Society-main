import axios from 'axios';
import { Ticket, TicketParams } from '../../all/Types/typesEvenimente';

export const addToBackCart = async (bilet: TicketParams[], iduser: string) => {
    const { data}=await axios.post('...',{bilet,iduser});
    return data;
} 
export const addToBackCartOne = async (bilet: Ticket, iduser: string) => {
    const { data}=await axios.post('...',{bilet,iduser});
    return data;
} 

export const RemoveFromBackCart=async (bilet:Ticket, iduser:string)=>{
    const { data } = await axios.delete("...", {
    data: { bilet, iduser },
  });
  return data;
}

export const RemoveAllFromCart=async(iduser:string)=>{
    const{data}=await axios.post('...');
    return data;
}