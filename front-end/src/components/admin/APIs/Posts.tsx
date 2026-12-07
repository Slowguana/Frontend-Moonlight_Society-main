import axios from 'axios';
export const sendReviews = async (uniqueIds: string[]) => {
    const { data } = await axios.post('...', { uniqueIds });
    return data;
} 
export const sendPoze = async (uniqueIds: string[]) => {
    //const { data } = await axios.post('...', { uniqueIds });
    const daa=200;
    return daa;
}