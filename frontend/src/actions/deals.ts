"use server";

// import { fetchExternalImage } from "next/dist/server/image-optimizer";
import { cookies } from "next/headers";
import { z } from "zod";

import { appEnv } from "@/lib/env";
import { DealInsert, dealSchema, likeSchema } from "@/types/types";

export const getAllDeals = async (search?: string) => {

  // Call API route to get all deals
  const response = await fetch(
    `${appEnv.BASE_API_URL}/api/deal${search ? `?search=${encodeURIComponent(search)}` : ""}`
  );
  if (!response.ok) throw new Error("Unable to load deals. Check the API and search term.");
  const dealsData = await response.json();

  // Validate response data as an array of deals
  const parsed = dealSchema.array().safeParse(dealsData);

  if (!parsed.success) {
    console.error("Invalid response for deals:", parsed.error);
    return [];
  }

  // Response data is valid, return it
  return parsed.data;
};

export const getDealById = async (id: string) => {

  // Call API route to get deal by ID
  const response = await fetch(`${appEnv.BASE_API_URL}/api/deal/${id}`);
  const dealData = await response.json();

  // Validate response data as a deal
  const parsed = dealSchema.safeParse(dealData);

  if (!parsed.success) {
    console.error("Invalid response for deal:", parsed.error);
    return null;
  }

  // Response data is valid, return it
  return parsed.data;
};

export const getDealsByUser = async (userId: string) => {

  // Call API route to get deal by ID
  const response = await fetch(
    `${appEnv.BASE_API_URL}/api/deal/user/${userId}`
  );
  const dealsData = await response.json();

  if (dealsData["error"] != null) {
    // No deals
    return [];
  }

  // Validate response data as an array of deals
  const parsed = dealSchema.array().safeParse(dealsData);

  if (!parsed.success) {
    console.error("Invalid response for deals:", parsed.error);
    return [];
  }

  // Response data is valid, return it
  return parsed.data;
};

export const createDeal = async (
  deal: DealInsert & { businessName?: string }
) => {
  const cookie = (await cookies()).get("session")?.value;

  let businessId = deal.businessId;

  // temporary id for new business
  if (
    businessId === "000-0000-0000-0000-0000-0000-0000-0000" &&
    deal.businessName
  ) {

    const newBusiness = {
      name: deal.businessName,
    };

    // make new business
    const createBusinessResponse = await fetch(
      `${appEnv.BASE_API_URL}/api/business`,
      {
        method: "POST",
        headers: {
          Cookie: `session=${cookie}`,
          "Content-Type": "application/json",
        },
        body: JSON.stringify(newBusiness),
      }
    );

    if (!createBusinessResponse.ok) {
      console.error(
        "Failed to create business:",
        createBusinessResponse.statusText
      );
      return null;
    }

    const business = await createBusinessResponse.json();
    businessId = business.id;
  }

  // Create a new deal object with the businessId (either provided or newly created)
  const dealWithBusinessId = {
    ...deal,
    businessId: businessId,
  };

  // Remove any extra fields not in the DealInsert type
  delete dealWithBusinessId.businessName;

  // Now create the deal with the businessId
  const response = await fetch(`${appEnv.BASE_API_URL}/api/deal`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Cookie: `session=${cookie}`,
    },
    body: JSON.stringify(dealWithBusinessId),
    credentials: "include", // Try adding this to ensure cookies are sent
  });

  if (!response.ok) {
    console.error("Failed to create deal:", response.status);
    return null;
  }

  const dealData = await response.json();

  // Validate response data as a deal
  const parsed = dealSchema.safeParse(dealData);

  if (!parsed.success) {
    console.error("Invalid response for deal:", parsed.error);
    return null;
  }

  // Response data is valid, return it
  return parsed.data;
};

export const getDealLikeInfo = async (dealId: string) => {
  const cookie = (await cookies()).get("session")?.value;
  const response = await fetch(
    `${appEnv.BASE_API_URL}/api/deal/like/${dealId}`,
    {
      method: "GET",
      headers: {
        Cookie: `session=${cookie}`,
      },
    }
  );
  const likeData = await response.json();

  // Validate response data as a like
  const parsed = z
    .object({
      numLikes: z.number(),
      liked: z.boolean(),
    })
    .safeParse(likeData);

  if (!parsed.success) {
    console.error("Invalid response for like:", parsed.error);
    return null;
  }

  // Response data is valid, return it
  return parsed.data;
};

export const likeDeal = async (dealId: string) => {
  const cookie = (await cookies()).get("session")?.value;
  const response = await fetch(
    `${appEnv.BASE_API_URL}/api/deal/like/${dealId}`,
    {
      method: "POST",
      headers: {
        Cookie: `session=${cookie}`,
      },
    }
  );
  const likeData = await response.json();

  // Validate response data as a like
  const parsed = likeSchema.safeParse(likeData);

  if (!parsed.success) {
    console.error("Invalid response for like:", parsed.error);
    return null;
  }

  // Response data is valid, return it
  return parsed.data;
};

export const unlikeDeal = async (dealId: string) => {
  const cookie = (await cookies()).get("session")?.value;
  const response = await fetch(
    `${appEnv.BASE_API_URL}/api/deal/like/${dealId}`,
    {
      method: "DELETE",
      headers: {
        Cookie: `session=${cookie}`,
      },
    }
  );

  if (!response.ok) {
    console.error("Failed to unlike deal:", response.statusText);
    return;
  }

  // Response data is valid, return it
  return;
};

export const updateDeal = async (dealId: string, updatedDeal: DealInsert) => {
  const cookie = (await cookies()).get("session")?.value;

  // Call API route to update a deal
  const response = await fetch(`${appEnv.BASE_API_URL}/api/deal/${dealId}`, {
    method: "PUT",
    headers: {
      "Content-Type": "application/json",
      Cookie: `session=${cookie}`,
    },
    body: JSON.stringify(updatedDeal),
  });

  if (!response.ok) {
    console.error("Failed to update deal:", response.statusText);
    return;
  }

  const dealData = await response.json();

  // Validate response data as a deal
  const parsed = dealSchema.safeParse(dealData);
  if (!parsed.success) {
    console.error("Invalid response for deal:", parsed.error);
    return null;
  }

  // Response data is valid, return it
  return parsed.data;
};

export const deleteDeal = async (dealId: string) => {
  const cookie = (await cookies()).get("session")?.value;

  // Call API route to delete a deal
  const response = await fetch(`${appEnv.BASE_API_URL}/api/deal/${dealId}`, {
    method: "DELETE",
    headers: {
      Cookie: `session=${cookie}`,
    },
  });

  if (!response.ok) {
    console.error("Failed to delete deal:", response.statusText);
    return;
  }

  // Response data is valid, return it
  return;
};
