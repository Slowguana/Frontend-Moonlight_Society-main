import { useMutation, useQueryClient } from "@tanstack/react-query";
import { sendReviews } from "../Posts";

export function useSendReview () {
  console.log('Am primit review-urile')
const queryClient = useQueryClient();
  const mutation=  useMutation({
    mutationFn: (UniqueIds: string[]) => sendReviews(UniqueIds),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["reviews"] });
      
    },
    onError: (error) => {
      console.error("Failed to archive event:", error);
    },
  });
    return mutation;
};