import { api } from "@/shared/api/client";
import type { SubscriptionMeResponse } from "./contracts";

export function getMySubscription(): Promise<SubscriptionMeResponse> {
    return api.get<SubscriptionMeResponse>("/subscriptions/me");
}