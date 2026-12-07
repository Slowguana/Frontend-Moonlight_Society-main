import axios from 'axios';
import { QueryFunctionContext } from '@tanstack/react-query';
import { AuthContextType } from '../AuthContext';

export const SendUser = async (user: AuthContextType) => {
    const { data } = await axios.post('...',{user});
    return data;
} 