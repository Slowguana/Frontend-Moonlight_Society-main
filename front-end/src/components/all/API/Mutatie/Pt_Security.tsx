import { useMutation, useQueryClient } from "@tanstack/react-query";
import { AuthContextType } from "../../AuthContext";
import { SendUser } from "../Post_Tokens";

export const useRemoveTickets = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: (userparams: AuthContextType) => SendUser(userparams),
    onSuccess: () => {
      // Optionally, invalidate events list so UI updates automatically
      queryClient.invalidateQueries({ queryKey: ["events"] });
    },
    onError: (error) => {
      console.error("Failed to archive event:", error);
    },
  });
};