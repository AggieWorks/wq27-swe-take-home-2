import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { getAllDeals } from "@/actions/deals";
import Home from "@/app/page";

vi.mock("@/actions/deals", () => ({ getAllDeals: vi.fn() }));
vi.mock("@/components/deal/deal-list", () => ({
  default: ({ deals, preserveOrder }: { deals: unknown[]; preserveOrder?: boolean }) => (
    <p>{deals.length} results by {preserveOrder ? "date" : "likes"}</p>
  ),
}));

afterEach(cleanup);

describe("Deal feed", () => {
  it("passes the search text through and keeps date ordering", async () => {
    vi.mocked(getAllDeals).mockResolvedValueOnce([]);
    const searchParams = Promise.resolve({ search: "tea & coffee", sortBy: "Date posted" });
    render(await Home({ searchParams }));
    expect(getAllDeals).toHaveBeenCalledWith("tea & coffee");
    expect(screen.getByText("0 results by date")).toBeDefined();
  });

  it("defaults to popularity", async () => {
    vi.mocked(getAllDeals).mockResolvedValueOnce([]);
    render(await Home({ searchParams: Promise.resolve({}) }));
    expect(screen.getByText("0 results by likes")).toBeDefined();
  });
});
