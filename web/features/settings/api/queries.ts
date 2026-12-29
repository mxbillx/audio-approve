import { useQuery } from "@tanstack/react-query";
import { getMySubscription } from "./requests";

export const subscriptionKeys = {
    all: ["subscriptions"] as const,
    me: () => [...subscriptionKeys.all, "me"] as const,
};

export function useMySubscriptionQuery(enabled = true) {
    return useQuery({
        queryKey: subscriptionKeys.me(),
        queryFn: getMySubscription,
        enabled,
        staleTime: 60_000, // Лимиты не меняются каждую секунду
    });
}
