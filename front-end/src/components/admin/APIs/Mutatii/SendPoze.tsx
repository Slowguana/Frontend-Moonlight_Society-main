import { useMutation, useQueryClient } from "@tanstack/react-query";
import { sendPoze } from "../Posts";




export function UseSendPoze () {
const queryClient = useQueryClient();
  const mutation= useMutation({
    mutationFn: (uniqueIds: string[]) => sendPoze(uniqueIds),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["poze"] });
    },
    onError: (error) => {
      console.error("Failed to archive event:", error);
    },
  });
  return mutation;
};