import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { getAllDeals } from "@/actions/deals";
import Home from "@/app/page";

vi.mock("@/actions/deals", () => ({ getAllDeals: vi.fn() }));
vi.mock("@/components/deal/deal-list", () => ({
  default: ({ deals }: { deals: unknown[] }) => (
    <p>{deals.length} results</p>
  ),
}));

afterEach(cleanup);

describe("Deal feed", () => {
  it("passes search text through and renders an empty feed", async () => {
    vi.mocked(getAllDeals).mockResolvedValueOnce([]);
    const searchParams = Promise.resolve({ search: "tea & coffee", sortBy: "Date posted" });
    render(await Home({ searchParams }));
    expect(getAllDeals).toHaveBeenCalledWith("tea & coffee");
    expect(screen.getByText("0 results")).toBeDefined();
  });

  it("requests all deals with no search", async () => {
    vi.mocked(getAllDeals).mockResolvedValueOnce([]);
    render(await Home({ searchParams: Promise.resolve({}) }));
    expect(getAllDeals).toHaveBeenLastCalledWith(undefined);
    expect(screen.getByText("0 results")).toBeDefined();
  });
});
