import { describe, expect, it, vi } from "vitest";

import DealsList from "@/components/deal/deal-list";
import { Deal } from "@/types/types";

vi.mock("@/actions/deals", () => ({
  getDealLikeInfo: async (id: string) => ({ numLikes: id === "older" ? 4 : 1 }),
}));
vi.mock("./deals-list-layout", () => ({ DealsListLayout: () => null }));
vi.mock("@/components/branding/logo", () => ({ default: () => null }));

describe("feed ordering", () => {
  it("sorts by likes unless the page requested date order", async () => {
    const deals = [{ id: "newer" }, { id: "older" }] as Deal[];
    const first = async (preserveOrder: boolean) => {
      const list = await DealsList({ deals, preserveOrder });
      return list.props.children.props.sortedDeals[0].id;
    };
    expect(await first(false)).toBe("older");
    expect(await first(true)).toBe("newer");
  });
});
