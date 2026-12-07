import { useMutation, useQueryClient } from "@tanstack/react-query";
import { SendDespreNoi } from "../Fist_Page_API";
import { Despre_Noi } from "@/components/all/Types/typesHome";
import { dataDespreNoi } from "@/components/public/APIs/home_page";
 
export function useSendDespreNoi () {
  const queryClient = useQueryClient();
  
  const mutation=  useMutation({
    mutationFn: (newText: Despre_Noi) => SendDespreNoi(newText),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["DespreNoi"] });
       
    },
    onError: (error) => {
      console.error("Failed to archive event:", error);
    },
  });
    return mutation;
};